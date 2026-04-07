package analysis

import (
	"go/types"

	"golang.org/x/tools/go/ssa"
)

// AnalyzedFunctions returns all functions in the analyzed packages, including
// methods on named types and anonymous closures defined inside them.
func AnalyzedFunctions(ctx *Context) []*ssa.Function {
	var fns []*ssa.Function
	for _, fn := range allPackageFunctions(ctx.Prog, ctx.Packages) {
		fns = append(fns, fn)
		fns = append(fns, collectAnon(fn)...)
	}
	return fns
}

// allPackageFunctions returns all top-level functions in the given packages,
// including methods on named types (which are NOT in pkg.Members).
func allPackageFunctions(prog *ssa.Program, pkgs []*ssa.Package) []*ssa.Function {
	var fns []*ssa.Function
	for _, pkg := range pkgs {
		if pkg == nil {
			continue
		}
		for _, mem := range pkg.Members {
			switch m := mem.(type) {
			case *ssa.Function:
				fns = append(fns, m)
			case *ssa.Type:
				fns = append(fns, typeMethods(prog, m)...)
			}
		}
	}
	return fns
}

// typeMethods returns all methods for a named type and its pointer receiver.
func typeMethods(prog *ssa.Program, t *ssa.Type) []*ssa.Function {
	var fns []*ssa.Function
	mset := prog.MethodSets.MethodSet(t.Type())
	for method := range mset.Methods() {
		if fn := prog.MethodValue(method); fn != nil {
			fns = append(fns, fn)
		}
	}
	pmset := prog.MethodSets.MethodSet(types.NewPointer(t.Type()))
	for method := range pmset.Methods() {
		if fn := prog.MethodValue(method); fn != nil {
			fns = append(fns, fn)
		}
	}
	return fns
}

// collectAnon recursively collects anonymous functions defined inside fn.
func collectAnon(fn *ssa.Function) []*ssa.Function {
	var result []*ssa.Function
	for _, anon := range fn.AnonFuncs {
		result = append(result, anon)
		result = append(result, collectAnon(anon)...)
	}
	return result
}
