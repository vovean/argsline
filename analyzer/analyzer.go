// Package analyzer implements the argsline check: argument, parameter and
// result lists must either fit entirely on one line, or be written with the
// opening parenthesis ending its line, each element on its own line, and the
// closing parenthesis on its own line.
package analyzer

import (
	"go/ast"
	"go/token"
	"os"

	"golang.org/x/tools/go/analysis"
)

// Name is the linter name used in golangci-lint configuration and //nolint directives.
const Name = "argsline"

// Config toggles which lists the analyzer inspects.
type Config struct {
	CheckCalls   bool // arguments at call sites
	CheckParams  bool // parameter lists of function/method declarations and literals
	CheckResults bool // parenthesized result lists
}

// New builds the argsline analyzer with a fixed configuration. Used by the
// golangci-lint module plugin, which supplies settings from .golangci.yml.
func New(cfg Config) *analysis.Analyzer {
	c := cfg
	return newAnalyzer(&c)
}

// NewWithFlags builds the analyzer with its checks bound to command-line flags
// (-calls, -params, -results), all enabled by default. Used by the standalone
// singlechecker binary, where configuration comes from the command line rather
// than a config file.
func NewWithFlags() *analysis.Analyzer {
	cfg := &Config{CheckCalls: true, CheckParams: true, CheckResults: true}
	a := newAnalyzer(cfg)
	a.Flags.BoolVar(&cfg.CheckCalls, "calls", true, "check call-site arguments")
	a.Flags.BoolVar(&cfg.CheckParams, "params", true, "check function/method/literal parameters")
	a.Flags.BoolVar(&cfg.CheckResults, "results", true, "check parenthesized result lists")
	return a
}

// newAnalyzer reads *cfg at run time, so flag-bound configs are honored after
// the flags are parsed.
func newAnalyzer(cfg *Config) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: Name,
		Doc:  "checks that argument, parameter and result lists are either all on one line or one element per line",
		Run: func(pass *analysis.Pass) (any, error) {
			for _, file := range pass.Files {
				c := &fileChecker{pass: pass, file: file, cfg: *cfg}
				c.check()
			}
			return nil, nil
		},
	}
}

type fileChecker struct {
	pass *analysis.Pass
	file *ast.File
	cfg  Config

	srcLoaded bool
	src       []byte
}

// span is a half-open position range [pos, end).
type span struct {
	pos, end token.Pos
}

func (c *fileChecker) check() {
	ast.Inspect(c.file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			if c.cfg.CheckCalls {
				items := make([]span, 0, len(n.Args))
				for _, arg := range n.Args {
					items = append(items, span{arg.Pos(), arg.End()})
				}
				c.checkList("call arguments", n.Pos(), n.Lparen, n.Rparen, items, n.Ellipsis.IsValid())
			}
		case *ast.FuncType:
			if c.cfg.CheckParams {
				c.checkFieldList("parameters", n.Pos(), n.Params)
			}
			if c.cfg.CheckResults {
				c.checkFieldList("results", n.Pos(), n.Results)
			}
		}
		return true
	})
}

// checkFieldList checks a parameter or result list. Unparenthesized result
// lists (func f() error) have no brackets and are skipped.
func (c *fileChecker) checkFieldList(what string, anchor token.Pos, fl *ast.FieldList) {
	if fl == nil || !fl.Opening.IsValid() || !fl.Closing.IsValid() {
		return
	}
	items := make([]span, 0, len(fl.List))
	for _, f := range fl.List {
		items = append(items, span{f.Pos(), f.End()})
	}
	c.checkList(what, anchor, fl.Opening, fl.Closing, items, false)
}

// checkList enforces the rule on one bracketed list. A group of names with a
// shared type (a, b int) counts as a single element. anchor is the position
// whose line indentation the suggested fix is based on.
func (c *fileChecker) checkList(what string, anchor, lparen, rparen token.Pos, items []span, variadic bool) {
	if len(items) == 0 {
		return
	}
	line := func(p token.Pos) int { return c.pass.Fset.Position(p).Line }

	lparenLine := line(lparen)
	lastEndLine := line(items[len(items)-1].end)

	sameLine := true
	for _, it := range items {
		if line(it.pos) != lparenLine {
			sameLine = false
			break
		}
	}

	var ok bool
	if sameLine {
		// One-line style: the closing paren must follow the last element. A
		// multiline final element (e.g. a function literal) ends on its own
		// last line and the paren belongs there.
		ok = line(rparen) == lastEndLine
	} else {
		// One-per-line style: the first element starts below the opening
		// paren, every element starts below the previous element's end, and
		// the closing paren is below the last element.
		ok = line(items[0].pos) > lparenLine && line(rparen) > lastEndLine
		for i := 1; ok && i < len(items); i++ {
			ok = line(items[i].pos) > line(items[i-1].end)
		}
	}
	if ok {
		return
	}

	diag := analysis.Diagnostic{
		Pos:     lparen,
		End:     rparen + 1,
		Message: what + " should be either all on one line or each on its own line",
	}
	if fix, fixOK := c.buildFix(anchor, lparen, rparen, items, variadic); fixOK {
		diag.SuggestedFixes = []analysis.SuggestedFix{fix}
	}
	c.pass.Report(diag)
}

// buildFix rewrites the list to one element per line. Only the gaps between
// elements are edited, so element interiors (including multiline ones) are
// preserved. Comments found inside a gap are kept as trailing comments of the
// preceding line.
func (c *fileChecker) buildFix(anchor, lparen, rparen token.Pos, items []span, variadic bool) (analysis.SuggestedFix, bool) {
	src := c.source()
	tf := c.pass.Fset.File(lparen)
	if src == nil || tf == nil {
		return analysis.SuggestedFix{}, false
	}

	// gaps[0] is between '(' and the first element, gaps[i] between elements
	// i-1 and i, and the last gap between the final element and ')'.
	gaps := make([]span, 0, len(items)+1)
	gaps = append(gaps, span{lparen + 1, items[0].pos})
	for i := 1; i < len(items); i++ {
		gaps = append(gaps, span{items[i-1].end, items[i].pos})
	}
	gaps = append(gaps, span{items[len(items)-1].end, rparen})

	comments := make([][]string, len(gaps))
	for _, cg := range c.file.Comments {
		if cg.End() <= lparen || cg.Pos() >= rparen {
			continue
		}
		gapIdx := -1
		for i, g := range gaps {
			if cg.Pos() >= g.pos && cg.End() <= g.end {
				gapIdx = i
				break
			}
		}
		if gapIdx == -1 {
			// Comments inside an element are untouched by the edits.
			inItem := false
			for _, it := range items {
				if cg.Pos() >= it.pos && cg.End() <= it.end {
					inItem = true
					break
				}
			}
			if inItem {
				continue
			}
			return analysis.SuggestedFix{}, false
		}
		text, textOK := sliceText(tf, src, cg.Pos(), cg.End())
		if !textOK {
			return analysis.SuggestedFix{}, false
		}
		comments[gapIdx] = append(comments[gapIdx], text)
	}

	indent := lineIndent(tf, src, c.pass.Fset.Position(anchor).Line)
	inner := indent + "\t"

	edits := make([]analysis.TextEdit, 0, len(gaps))
	for i, g := range gaps {
		var sep string
		switch {
		case i == 0:
			sep = ""
		case i == len(gaps)-1 && variadic:
			sep = "...,"
		default:
			sep = ","
		}
		for _, comment := range comments[i] {
			sep += " " + comment
		}
		next := inner
		if i == len(gaps)-1 {
			next = indent
		}
		edits = append(edits, analysis.TextEdit{
			Pos:     g.pos,
			End:     g.end,
			NewText: []byte(sep + "\n" + next),
		})
	}

	return analysis.SuggestedFix{
		Message:   "put each element on its own line",
		TextEdits: edits,
	}, true
}

// source returns the file content the AST was parsed from, or nil if it
// cannot be obtained reliably.
func (c *fileChecker) source() []byte {
	if c.srcLoaded {
		return c.src
	}
	c.srcLoaded = true

	tf := c.pass.Fset.File(c.file.Pos())
	if tf == nil {
		return nil
	}
	read := os.ReadFile
	if c.pass.ReadFile != nil {
		read = c.pass.ReadFile
	}
	src, err := read(tf.Name())
	if err == nil && len(src) == tf.Size() {
		c.src = src
	}
	return c.src
}

func sliceText(tf *token.File, src []byte, pos, end token.Pos) (string, bool) {
	po, eo := tf.Offset(pos), tf.Offset(end)
	if po < 0 || eo > len(src) || po > eo {
		return "", false
	}
	return string(src[po:eo]), true
}

func lineIndent(tf *token.File, src []byte, line int) string {
	start := tf.Offset(tf.LineStart(line))
	end := start
	for end < len(src) && (src[end] == ' ' || src[end] == '\t') {
		end++
	}
	return string(src[start:end])
}
