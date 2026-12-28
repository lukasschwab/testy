package main

import (
	"fmt"
	"go/token"

	version "github.com/hashicorp/go-version"
	reviveconfig "github.com/mgechev/revive/config"
	"github.com/mgechev/revive/lint"
	"golang.org/x/tools/go/analysis"
)

func reviveAnalyzer() (*analysis.Analyzer, error) {
	cfg := lint.Config{Confidence: 0.8, Severity: lint.SeverityWarning, GoVersion: version.Must(version.NewVersion("1.21")), Rules: lint.RulesConfig{}}
	for _, name := range []string{
		"atomic",
		"blank-imports",
		"bare-return",
		"bool-literal-in-expr",
		"call-to-gc",
		"comment-spacings",
		"confusing-results",
		"constant-logical-expr",
		"context-as-argument",
		"context-keys-type",
		"datarace",
		"defer",
		"dot-imports",
		"duplicated-imports",
		"early-return",
		"empty-block",
		"empty-lines",
		"error-naming",
		"error-return",
		"error-strings",
		"errorf",
		"function-result-limit",
		"get-return",
		"identical-branches",
		"if-return",
		"imports-blocklist",
		"import-shadowing",
		"increment-decrement",
		"indent-error-flow",
		"modifies-parameter",
		"modifies-value-receiver",
		"range",
		"range-val-address",
		"range-val-in-closure",
		"receiver-naming",
		"redefines-builtin-id",
		"string-format",
		"string-of-int",
		"struct-tag",
		"superfluous-else",
		"time-equal",
		"time-naming",
		"unconditional-recursion",
		"unexported-naming",
		"unexported-return",
		"unhandled-error",
		"unnecessary-stmt",
		"unreachable-code",
		"unused-parameter",
		"unused-receiver",
		"use-any",
		"useless-break",
		"var-declaration",
		"waitgroup-by-value",
	} {
		cfg.Rules[name] = lint.RuleConfig{}
	}
	for name, args := range map[string]lint.Arguments{
		"comment-spacings":      {"nolint"},
		"context-as-argument":   {map[string]any{"allowTypesBefore": "*testing.T"}},
		"function-result-limit": {int64(3)},
		"imports-blocklist":     {"github.com/stretchr/testify", "github.com/stretchr/testify/require", "github.com/stretchr/testify/assert"},
		"unhandled-error":       {"fmt.*", "strings.Builder.WriteString"},
	} {
		cfg.Rules[name] = lint.RuleConfig{Arguments: args}
	}
	rules, err := reviveconfig.GetLintingRules(&cfg, nil)
	if err != nil {
		return nil, err
	}
	return &analysis.Analyzer{Name: "revive", Doc: "run the configured revive rules", Run: func(pass *analysis.Pass) (any, error) {
		var names []string
		files := map[string]*token.File{}
		for _, f := range pass.Files {
			file := pass.Fset.File(f.Pos())
			names = append(names, file.Name())
			files[file.Name()] = file
		}
		runner := lint.New(pass.ReadFile, 0)
		failures, err := runner.Lint([][]string{names}, rules, cfg)
		if err != nil {
			return nil, err
		}
		var failureErr error
		for failure := range failures {
			if failure.IsInternal() {
				failureErr = fmt.Errorf("revive: %s", failure.Failure)
				continue
			}
			if failure.Confidence < cfg.Confidence {
				continue
			}
			file := files[failure.Position.Start.Filename]
			pos := failure.Position.Start
			if file == nil || pos.Line < 1 || pos.Line > file.LineCount() || pos.Column < 1 {
				// Keep draining the channel even if Revive reports an invalid position.
				failureErr = fmt.Errorf("revive: cannot locate %s: %s", pos, failure.Failure)
				continue
			}
			pass.Report(analysis.Diagnostic{
				Pos:     file.LineStart(pos.Line) + token.Pos(pos.Column-1),
				Message: failure.RuleName + ": " + failure.Failure,
			})
		}
		return nil, failureErr
	}}, nil
}
