package main

import (
	"context"
	"fmt"
	"os"

	"github.com/mickamy/ctxlens/analysis/cancelleak"
	"github.com/mickamy/ctxlens/analysis/ctxtree"
	"github.com/mickamy/ctxlens/analysis/detached"
	"github.com/mickamy/ctxlens/graph"
	"github.com/mickamy/ctxlens/internal/runner"
	"github.com/mickamy/ctxlens/report"

	"golang.org/x/tools/go/analysis"
)

var version = "dev"

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		usage()
		os.Exit(2)
	}

	var cmd string
	var patterns []string

	switch args[0] {
	case "check", "tree", "version", "help":
		cmd = args[0]
		patterns = args[1:]
	default:
		patterns = args
	}

	switch cmd {
	case "check":
		if err := runCheck(patterns); err != nil {
			fmt.Fprintf(os.Stderr, "ctxlens: %v\n", err)
			os.Exit(1)
		}
	case "tree":
		if err := runTree(patterns); err != nil {
			fmt.Fprintf(os.Stderr, "ctxlens: %v\n", err)
			os.Exit(1)
		}
	case "version":
		fmt.Printf("ctxlens %s\n", version)
	case "help":
		usage()
	default:
		if err := runDefault(patterns); err != nil {
			fmt.Fprintf(os.Stderr, "ctxlens: %v\n", err)
			os.Exit(1)
		}
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `ctxlens - Context lifecycle analyzer for Go

Usage:
  ctxlens [command] <packages>

Commands:
  check    Run diagnostics and exit with non-zero status if issues found
  tree     Display the context derivation tree
  version  Print version
  help     Show this help

If no command is given, both diagnostics and tree are shown.

Examples:
  ctxlens ./...
  ctxlens check ./cmd/api
  ctxlens tree ./...
`)
}

var checkAnalyzers = []*analysis.Analyzer{
	cancelleak.Analyzer,
	detached.Analyzer,
}

func runCheck(patterns []string) error {
	results, err := runner.Run(context.Background(), "", patterns, checkAnalyzers...)
	if err != nil {
		return fmt.Errorf("running check: %w", err)
	}

	var count int
	for _, r := range results {
		for _, d := range r.Diagnostics {
			fmt.Fprintf(os.Stdout, "%s: %s\n", d.Pos, d.Message) //nolint:errcheck // stdout
			count++
		}
	}

	if count > 0 {
		return fmt.Errorf("found %d issue(s)", count)
	}
	return nil
}

func runTree(patterns []string) error {
	results, err := runner.Run(context.Background(), "", patterns, ctxtree.Analyzer)
	if err != nil {
		return fmt.Errorf("running tree: %w", err)
	}

	tree := mergeTree(results)
	if tree.Len() == 0 {
		fmt.Println("No context usage found.")
		return nil
	}

	r := &report.TextReporter{}
	if err := r.Report(os.Stdout, tree); err != nil {
		return fmt.Errorf("writing tree: %w", err)
	}
	return nil
}

func runDefault(patterns []string) error {
	allAnalyzers := make([]*analysis.Analyzer, 0, len(checkAnalyzers)+1)
	allAnalyzers = append(allAnalyzers, checkAnalyzers...)
	allAnalyzers = append(allAnalyzers, ctxtree.Analyzer)

	results, err := runner.Run(context.Background(), "", patterns, allAnalyzers...)
	if err != nil {
		return fmt.Errorf("running default: %w", err)
	}

	// Print diagnostics
	var count int
	for _, r := range results {
		for _, d := range r.Diagnostics {
			fmt.Fprintf(os.Stdout, "%s: %s\n", d.Pos, d.Message) //nolint:errcheck // stdout
			count++
		}
	}

	if count > 0 {
		fmt.Println()
	}

	// Print tree
	tree := mergeTree(results)
	if tree.Len() > 0 {
		fmt.Println("Context Tree:")
		fmt.Println()
		r := &report.TextReporter{}
		if err := r.Report(os.Stdout, tree); err != nil {
			return fmt.Errorf("writing tree: %w", err)
		}
	}

	if count > 0 {
		return fmt.Errorf("found %d issue(s)", count)
	}
	return nil
}

func mergeTree(results []*runner.PackageResult) *graph.ContextTree {
	merged := graph.NewTree()
	for _, r := range results {
		if tree, ok := r.Results[ctxtree.Analyzer].(*graph.ContextTree); ok {
			merged.Roots = append(merged.Roots, tree.Roots...)
		}
	}
	return merged
}
