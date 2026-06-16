// Command argsline is a standalone go/analysis runner for the argsline linter.
//
// It runs without building a custom golangci-lint binary:
//
//	go run github.com/vovean/argsline/cmd/argsline@latest ./...
//	go run github.com/vovean/argsline/cmd/argsline@latest -fix ./...
//
// Flags -calls, -params, -results (all default true) toggle the checks.
// Standard go/analysis flags such as -fix and -json are also supported.
//
// Note: this is NOT golangci-lint. It does not read .golangci.yml and does not
// honor //nolint directives — those are golangci-lint features. For that
// integration, use the module plugin (see the repository README).
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/vovean/argsline/analyzer"
)

func main() {
	singlechecker.Main(analyzer.NewWithFlags())
}
