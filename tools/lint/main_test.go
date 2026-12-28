package main

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestReviveConfiguration(t *testing.T) {
	a, err := reviveAnalyzer()
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, analysistest.TestData(), a, "revivefixture")
}

func TestFormatting(t *testing.T) {
	analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), formattingAnalyzer(), "formatfixture")
}
