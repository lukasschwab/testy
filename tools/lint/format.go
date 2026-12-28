package main

import (
	"bytes"
	"go/ast"
	"go/format"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/imports"
	gofumpt "mvdan.cc/gofumpt/format"
)

// One combined fix avoids conflicting whole-file fixes from three formatters.
func formattingAnalyzer() *analysis.Analyzer {
	imports.LocalPrefix = "github.com/peterldowns/testy"
	return &analysis.Analyzer{Name: "formatting", Doc: "check gofmt, goimports and gofumpt formatting", Run: func(pass *analysis.Pass) (any, error) {
		for _, syntax := range pass.Files {
			if ast.IsGenerated(syntax) {
				continue
			}
			file := pass.Fset.File(syntax.Pos())
			src, err := pass.ReadFile(file.Name())
			if err != nil {
				return nil, err
			}
			formatted, err := format.Source(src)
			if err != nil {
				return nil, err
			}
			formatted, err = imports.Process(file.Name(), formatted, &imports.Options{
				Comments: true, TabIndent: true, TabWidth: 8, FormatOnly: true,
			})
			if err != nil {
				return nil, err
			}
			formatted, err = gofumpt.Source(formatted, gofumpt.Options{LangVersion: "go1.21", ModulePath: "github.com/peterldowns/testy"})
			if err != nil {
				return nil, err
			}
			if !bytes.Equal(src, formatted) {
				pass.Report(analysis.Diagnostic{
					Pos:     syntax.Package,
					Message: "file is not formatted (gofmt/goimports/gofumpt)",
					SuggestedFixes: []analysis.SuggestedFix{{
						Message: "format file",
						TextEdits: []analysis.TextEdit{{
							Pos: file.Pos(0), End: file.Pos(file.Size()), NewText: formatted,
						}},
					}},
				})
			}
		}
		return nil, nil
	}}
}
