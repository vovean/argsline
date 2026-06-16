# argsline

A [golangci-lint **v2**](https://golangci-lint.run/) module plugin that enforces a single rule:

> Argument, parameter, and result lists must be **either all on one line, or one element per line**.

Mixed layouts (some elements sharing a line, some not) are reported, and `--fix`
rewrites them to one element per line.

```go
// OK — all on one line
foo(a, b, c)

// OK — one element per line (open paren ends its line, close paren on its own line)
foo(
    a,
    b,
    c,
)

// BAD — mixed
foo(a,
    b,
    c)

// BAD — mixed
foo(a, b,
    c)
```

The rule treats a shared-type name group (`a, b int`) as a single element, and a
trailing variadic `xs...` is preserved by the autofix.

## What it checks

Configurable via settings (all default to `true`):

| Setting         | Checks                                                            |
|-----------------|------------------------------------------------------------------|
| `check-calls`   | arguments at call sites — `foo(a, b, c)`                          |
| `check-params`  | parameter lists of funcs, methods, func literals and func types  |
| `check-results` | parenthesized result lists — `func f() (int, error)`             |

Unparenthesized single results (`func f() error`) and empty lists are never reported.

---

## Why a "module plugin" (and not a binary plugin)

golangci-lint v2 supports two plugin systems. **Module plugins** are the recommended
one: your linter is compiled *into* a custom golangci-lint binary via
`golangci-lint custom`. No `.so` files, no Go-version-matching headaches — just a
normal static binary.

The trade-off: everyone who wants the linter must build (or download) that custom
binary. The setup below is arranged so that **colleagues who don't have the custom
binary are never blocked** — see [Graceful fallback](#graceful-fallback-for-colleagues).

---

## Standalone — no custom binary, just a module URL

golangci-lint itself **cannot** load a linter from a URL at runtime (it's a static Go
binary; module plugins must be compiled in via `golangci-lint custom`). But since
argsline is a standard [`go/analysis`](https://pkg.go.dev/golang.org/x/tools/go/analysis)
linter, it ships a standalone runner you can invoke with a single command — no build
step, no custom golangci-lint:

```bash
# report
go run github.com/vovean/argsline/cmd/argsline@latest ./...

# autofix
go run github.com/vovean/argsline/cmd/argsline@latest -fix ./...

# toggle checks (all default true)
go run github.com/vovean/argsline/cmd/argsline@latest -calls=false -results=false ./...
```

`go run <url>@latest` fetches, compiles, and caches the tool on first use. Or install
it once: `go install github.com/vovean/argsline/cmd/argsline@latest`, then run `argsline ./...`.

> **The `@latest` form needs the module pushed to a reachable git remote first**
> (GitHub, or your company GitLab — adjust the module path in `go.mod` to match).
> While the module is local-only, run it from a checkout instead:
> `go run ./cmd/argsline ./...`

**Trade-offs vs. the golangci-lint plugin** — the standalone tool is *not* golangci-lint:

- It does **not** read `.golangci.yml` (configure via the `-calls`/`-params`/`-results` flags instead).
- It does **not** honor `//nolint` directives (those are a golangci-lint feature).
- Its output isn't merged into golangci-lint's report, exclude rules, or severity config.

Use standalone for a zero-setup local/CI check; use the [plugin](#local-usage-with-golangci-lint-v2)
when you want it integrated into your golangci-lint run. (Exit code is non-zero when issues are found, so it works in CI as-is.)

---

## Local usage with golangci-lint v2

Prerequisites: Go ≥ 1.24 and `golangci-lint` v2 installed (`brew install golangci-lint`
or see the [install docs](https://golangci-lint.run/welcome/install/)).

### 1. Build the custom binary

The [`example/`](./example) directory is a ready-to-copy template. In **your own repo**,
add two files.

**`.custom-gcl.yml`** — the build recipe:

```yaml
version: v2.11.3            # must match your installed golangci-lint version
name: custom-gcl
destination: ./bin
plugins:
  - module: github.com/vovean/argsline
    path: /absolute/or/relative/path/to/argsline   # local checkout
    # When published, swap `path` for a version instead:
    # version: v0.1.0
```

> `path` and `version` are mutually exclusive. Use `path` for a local checkout now;
> switch to `version` once the module is pushed to a Go-proxy-reachable repo.

Then build:

```bash
golangci-lint custom
# produces ./bin/custom-gcl  (a golangci-lint with argsline baked in)
```

### 2. Configure the linter

Because a *plain* golangci-lint errors on a config that references an unknown plugin,
keep **two** config files:

**`.golangci.yml`** — base config, works with any golangci-lint, no argsline:

```yaml
version: "2"
linters:
  default: standard
```

**`.golangci.custom.yml`** — base + argsline, only for the custom binary:

```yaml
version: "2"
linters:
  default: standard
  enable:
    - argsline
  settings:
    custom:
      argsline:
        type: module
        description: arguments/parameters/results either all on one line or one per line
        original-url: github.com/vovean/argsline
        settings:
          check-calls: true
          check-params: true
          check-results: true
```

### 3. Run it

```bash
./bin/custom-gcl run --config=.golangci.custom.yml          # report
./bin/custom-gcl run --config=.golangci.custom.yml --fix    # autofix
```

---

## Graceful fallback for colleagues

The requirement: if the linter isn't built on someone's machine, **don't crash — skip it.**

This is handled by the [`Makefile`](./example/Makefile), which checks for the custom
binary and falls back to plain `golangci-lint` (which uses the base `.golangci.yml`
that never mentions argsline):

```makefile
lint:
	@if [ -x ./bin/custom-gcl ]; then \
		./bin/custom-gcl run --config=.golangci.custom.yml; \
	else \
		echo ">> ./bin/custom-gcl not found, running plain golangci-lint (argsline skipped; build it with 'make lint-bin')"; \
		golangci-lint run; \
	fi

lint-fix:
	@if [ -x ./bin/custom-gcl ]; then \
		./bin/custom-gcl run --config=.golangci.custom.yml --fix; \
	else \
		golangci-lint run --fix; \
	fi

lint-bin:
	golangci-lint custom
```

Everyone runs `make lint`:

- **With** the custom binary → argsline runs.
- **Without** it → plain golangci-lint runs the standard linters; argsline is silently
  skipped with a one-line hint. No crash, no blocked colleague.

The key invariant: **the base `.golangci.yml` must never reference `argsline`.** Only the
custom binary ever sees `.golangci.custom.yml`.

> CI tip: in CI, run `make lint-bin && make lint` so the pipeline always enforces
> argsline, while local dev stays optional.

---

## `//nolint`

Standard golangci-lint suppression works:

```go
foo(a,    //nolint:argsline // intentional layout
    b)
```

---

## Project layout

```
argsline/
├── argsline.go              # plugin registration (register.Plugin)
├── cmd/argsline/main.go     # standalone go/analysis runner (go run ...@latest)
├── analyzer/
│   ├── analyzer.go          # the analysis.Analyzer + autofix logic
│   ├── analyzer_test.go     # analysistest-based tests
│   └── testdata/src/...     # test fixtures + .golden files
└── example/                 # copy-paste template for consumers
    ├── .custom-gcl.yml      # build recipe
    ├── .golangci.yml        # base config (no argsline)
    ├── .golangci.custom.yml # base + argsline
    ├── Makefile             # graceful-fallback runner
    └── main.go              # sample code with violations
```

## Development

```bash
go test ./...     # run analyzer + autofix golden tests
go vet ./...
```
