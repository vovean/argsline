package analyzer_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/vovean/argsline/analyzer"
)

func allChecks() analyzer.Config {
	return analyzer.Config{CheckCalls: true, CheckParams: true, CheckResults: true}
}

func TestAnalyzer(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), analyzer.New(allChecks()), "a")
}

func TestSuggestedFixes(t *testing.T) {
	analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), analyzer.New(allChecks()), "fix")
}

func TestCallsOnly(t *testing.T) {
	cfg := analyzer.Config{CheckCalls: true}
	analysistest.Run(t, analysistest.TestData(), analyzer.New(cfg), "callsonly")
}
