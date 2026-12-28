// Command lint defines Testy's lint policy without adding dependencies to the library module.
package main

import (
	"log"
	"slices"
	"strings"

	errname "github.com/Antonboom/errname/pkg/analyzer"
	"github.com/kunwardeep/paralleltest/pkg/paralleltest"
	"github.com/lukasschwab/glint"
	"github.com/lukasschwab/glint/pkg/diagnostics"
	"github.com/lukasschwab/glint/pkg/golangci"
	"github.com/lukasschwab/glint/pkg/golangci/gocritic"
	"github.com/lukasschwab/glint/pkg/golangci/unparam"
	"github.com/lukasschwab/glint/pkg/nolint"
	"github.com/nishanths/exhaustive"
	"github.com/polyfloyd/go-errorlint/errorlint"
	"github.com/tdakkota/asciicheck"
	"github.com/ultraware/whitespace"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/atomicalign"
	"golang.org/x/tools/go/analysis/passes/deepequalerrors"
	"golang.org/x/tools/go/analysis/passes/findcall"
	"golang.org/x/tools/go/analysis/passes/nilness"
	"golang.org/x/tools/go/analysis/passes/shadow"
	"golang.org/x/tools/go/analysis/passes/unusedwrite"
	"golang.org/x/tools/go/analysis/suite/vet"
)

func main() {
	checks := golangci.DefaultAnalyzers()
	// The old configuration enabled staticcheck and gosimple, not stylecheck or quickfix,
	// and enabled all govet checks except fieldalignment. Use the current vet suite.
	checks = slices.DeleteFunc(checks, func(a *analysis.Analyzer) bool {
		return strings.HasPrefix(a.Name, "ST") || strings.HasPrefix(a.Name, "QF") || slices.Contains(golangci.DefaultVetAnalyzers, a)
	})
	for _, a := range append(slices.Clone(vet.Suite), atomicalign.Analyzer, deepequalerrors.Analyzer, findcall.Analyzer, nilness.Analyzer, shadow.Analyzer, unusedwrite.Analyzer) {
		if a.Name != "fieldalignment" && !slices.ContainsFunc(checks, func(b *analysis.Analyzer) bool { return b.Name == a.Name }) {
			checks = append(checks, a)
		}
	}
	diagnostics.Filter(shadow.Analyzer, func(_ *analysis.Pass, d analysis.Diagnostic) bool {
		return !strings.Contains(d.Message, `declaration of "err" shadows declaration at`)
	})
	golangci.ExcludeStdErrorHandling(checks)
	critic, err := gocritic.New(gocritic.Config{Disable: []string{"ifElseChain"}, GoVersion: "1.21"})
	if err != nil {
		log.Fatal(err)
	}
	if err := exhaustive.Analyzer.Flags.Set("default-signifies-exhaustive", "true"); err != nil {
		log.Fatal(err)
	}
	errorCheck := errorlint.NewAnalyzer()
	for _, flag := range []string{"errorf", "errorf-multi", "asserts", "comparison"} {
		if err := errorCheck.Flags.Set(flag, "true"); err != nil {
			log.Fatal(err)
		}
	}
	revive, err := reviveAnalyzer()
	if err != nil {
		log.Fatal(err)
	}
	checks = append(checks, asciicheck.NewAnalyzer(), critic, exhaustive.Analyzer, errname.New(), errorCheck,
		paralleltest.NewAnalyzer(), whitespace.NewAnalyzer(&whitespace.Settings{}), unparam.New(false), revive, formattingAnalyzer())
	glint.MainWithOptions(glint.Options{ValidateDirectives: &nolint.Validation{
		RequireSpecific: true, RequireExplanation: true, AllowNoExplanation: []string{"gochecknoglobals", "gochecknoinits", "unparam"},
	}}, checks...)
}
