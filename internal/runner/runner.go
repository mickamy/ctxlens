package runner

import (
	"context"
	"fmt"
	"go/token"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/packages"
)

// Diagnostic is a reported finding with a resolved source position.
type Diagnostic struct {
	Pos     token.Position
	Message string
}

// PackageResult holds the analysis results for a single package.
type PackageResult struct {
	PkgPath     string
	Diagnostics []Diagnostic
	Results     map[*analysis.Analyzer]interface{}
}

// Run loads the packages matching patterns and runs the given analyzers.
// dir is the working directory for package resolution (empty means current directory).
func Run(ctx context.Context, dir string, patterns []string, analyzers ...*analysis.Analyzer) ([]*PackageResult, error) {
	cfg := &packages.Config{
		Context: ctx,
		Dir:     dir,
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedSyntax |
			packages.NeedTypes | packages.NeedTypesInfo | packages.NeedTypesSizes,
	}

	pkgs, err := packages.Load(cfg, patterns...)
	if err != nil {
		return nil, fmt.Errorf("loading packages: %w", err)
	}

	sorted := topoSort(analyzers)

	var results []*PackageResult
	for _, pkg := range pkgs {
		if len(pkg.Errors) > 0 {
			return nil, fmt.Errorf("package %s: %s", pkg.PkgPath, pkg.Errors[0])
		}

		r, err := runOnPackage(pkg, sorted)
		if err != nil {
			return nil, err
		}
		results = append(results, r)
	}

	return results, nil
}

func runOnPackage(pkg *packages.Package, analyzers []*analysis.Analyzer) (*PackageResult, error) {
	analyzerResults := map[*analysis.Analyzer]interface{}{}
	var diagnostics []Diagnostic

	for _, a := range analyzers {
		resultOf := make(map[*analysis.Analyzer]interface{}, len(a.Requires))
		for _, dep := range a.Requires {
			resultOf[dep] = analyzerResults[dep]
		}

		pass := &analysis.Pass{
			Analyzer:   a,
			Fset:       pkg.Fset,
			Files:      pkg.Syntax,
			Pkg:        pkg.Types,
			TypesInfo:  pkg.TypesInfo,
			TypesSizes: pkg.TypesSizes,
			ResultOf:   resultOf,
			Report: func(d analysis.Diagnostic) {
				diagnostics = append(diagnostics, Diagnostic{
					Pos:     pkg.Fset.Position(d.Pos),
					Message: d.Message,
				})
			},
		}

		result, err := a.Run(pass)
		if err != nil {
			return nil, fmt.Errorf("analyzer %s on %s: %w", a.Name, pkg.PkgPath, err)
		}
		analyzerResults[a] = result
	}

	return &PackageResult{
		PkgPath:     pkg.PkgPath,
		Diagnostics: diagnostics,
		Results:     analyzerResults,
	}, nil
}

func topoSort(analyzers []*analysis.Analyzer) []*analysis.Analyzer {
	seen := map[*analysis.Analyzer]bool{}
	var sorted []*analysis.Analyzer

	var visit func(a *analysis.Analyzer)
	visit = func(a *analysis.Analyzer) {
		if seen[a] {
			return
		}
		seen[a] = true
		for _, dep := range a.Requires {
			visit(dep)
		}
		sorted = append(sorted, a)
	}

	for _, a := range analyzers {
		visit(a)
	}

	return sorted
}
