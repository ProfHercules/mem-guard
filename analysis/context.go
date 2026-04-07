package analysis

import (
	"go/token"

	"golang.org/x/tools/go/callgraph"
	"golang.org/x/tools/go/callgraph/cha"
	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"
)

// Context bundles everything a heuristic needs to inspect a program.
type Context struct {
	Prog      *ssa.Program
	Packages  []*ssa.Package
	CallGraph *callgraph.Graph
	LoopInfo  *LoopAnalysis
	Fset      *token.FileSet
}

// BuildContext loads packages, builds SSA, constructs the call graph, and
// pre-computes loop information.
func BuildContext(patterns []string, dir string) (*Context, error) {
	cfg := &packages.Config{
		Mode: packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo |
			packages.NeedDeps | packages.NeedName | packages.NeedFiles |
			packages.NeedImports | packages.NeedCompiledGoFiles,
		Dir: dir,
	}

	pkgs, err := packages.Load(cfg, patterns...)
	if err != nil {
		return nil, err
	}

	for _, pkg := range pkgs {
		for _, e := range pkg.Errors {
			return nil, e
		}
	}

	prog, ssaPkgs := ssautil.AllPackages(pkgs, ssa.InstantiateGenerics)
	prog.Build()

	cg := cha.CallGraph(prog)

	loopInfo := AnalyzeLoops(prog, ssaPkgs)

	return &Context{
		Prog:      prog,
		Packages:  ssaPkgs,
		CallGraph: cg,
		LoopInfo:  loopInfo,
		Fset:      prog.Fset,
	}, nil
}
