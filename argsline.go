// Package argsline registers the argsline linter as a golangci-lint module
// plugin (built into a custom binary via `golangci-lint custom`).
package argsline

import (
	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	"github.com/vovean/argsline/analyzer"
)

func init() {
	register.Plugin(analyzer.Name, New)
}

// Settings mirrors linters.settings.custom.argsline.settings in .golangci.yml.
// Every check defaults to enabled when omitted.
type Settings struct {
	CheckCalls   *bool `json:"check-calls"`
	CheckParams  *bool `json:"check-params"`
	CheckResults *bool `json:"check-results"`
}

type plugin struct {
	cfg analyzer.Config
}

// New is the plugin constructor invoked by golangci-lint.
func New(settings any) (register.LinterPlugin, error) {
	s, err := register.DecodeSettings[Settings](settings)
	if err != nil {
		return nil, err
	}

	return &plugin{cfg: analyzer.Config{
		CheckCalls:   orDefault(s.CheckCalls, true),
		CheckParams:  orDefault(s.CheckParams, true),
		CheckResults: orDefault(s.CheckResults, true),
	}}, nil
}

func (p *plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{analyzer.New(p.cfg)}, nil
}

func (p *plugin) GetLoadMode() string {
	return register.LoadModeSyntax
}

func orDefault(v *bool, def bool) bool {
	if v == nil {
		return def
	}
	return *v
}
