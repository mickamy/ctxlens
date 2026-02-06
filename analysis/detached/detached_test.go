package detached_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mickamy/ctxlens/analysis/detached"
)

func TestAnalyzer(t *testing.T) {
	t.Parallel()

	testdata := analysistest.TestData()
	analysistest.Run(t, testdata, detached.Analyzer, "detached")
}
