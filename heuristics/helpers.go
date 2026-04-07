package heuristics

import (
	"fmt"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/ssa"

	"github.com/ProfHercules/mem-guard/analysis"
	"github.com/ProfHercules/mem-guard/finding"
)

// isAppendCall returns true if the call instruction is a call to the builtin append.
func isAppendCall(call *ssa.Call) bool {
	if builtin, ok := call.Call.Value.(*ssa.Builtin); ok {
		return builtin.Name() == "append"
	}
	return false
}

// severityForLoop returns Error for provably unbounded loops, Warning for unknown.
func severityForLoop(loop *analysis.LoopDesc) finding.Severity {
	if loop.Bounded == analysis.BoundUnbounded {
		return finding.SeverityError
	}
	return finding.SeverityWarning
}

// funcPosition returns the position of a function, preferring the function's
// own position but falling back to the first block instruction.
func funcPosition(fset *token.FileSet, fn *ssa.Function) token.Position {
	if fn.Pos().IsValid() {
		return fset.Position(fn.Pos())
	}
	if len(fn.Blocks) > 0 && len(fn.Blocks[0].Instrs) > 0 {
		return fset.Position(fn.Blocks[0].Instrs[0].Pos())
	}
	return token.Position{Filename: "<unknown>"}
}

// findingPos resolves the position for an instruction, falling back to the
// enclosing function's position if the instruction has no source location.
func findingPos(fset *token.FileSet, instr ssa.Instruction, fn *ssa.Function) token.Position {
	pos := fset.Position(instr.Pos())
	if !pos.IsValid() {
		pos = funcPosition(fset, fn)
	}
	return pos
}

// targetFuncName returns a display name for the function, including parent
// for closures.
func targetFuncName(fn *ssa.Function) string {
	if fn.Parent() != nil {
		return fmt.Sprintf("%s$%s", fn.Parent().Name(), fn.Name())
	}
	return fn.Name()
}

// growsParam checks if a function body grows (appends to / assigns into)
// the given parameter.
func growsParam(fn *ssa.Function, param *ssa.Parameter, _ int) bool {
	ptrToSlice := isPointerToSlice(param.Type())
	isMap := isMapType(param.Type())

	if !ptrToSlice && !isMap {
		return false
	}

	for _, block := range fn.Blocks {
		for _, instr := range block.Instrs {
			if ptrToSlice {
				// Look for: *param = append(*param, ...)
				if store, ok := instr.(*ssa.Store); ok {
					if referencesValue(store.Addr, param) && isAppendResult(store.Val) {
						return true
					}
				}
			}
			if isMap {
				// Look for: param[k] = v -> MapUpdate referencing param.
				if update, ok := instr.(*ssa.MapUpdate); ok {
					if referencesValue(update.Map, param) {
						return true
					}
				}
			}
		}
	}
	return false
}

// isPointerToSlice checks if t is *[]T.
func isPointerToSlice(t types.Type) bool {
	ptr, ok := t.Underlying().(*types.Pointer)
	if !ok {
		return false
	}
	_, ok = ptr.Elem().Underlying().(*types.Slice)
	return ok
}

// isMapType checks if t is a map type.
func isMapType(t types.Type) bool {
	_, ok := t.Underlying().(*types.Map)
	return ok
}

// referencesValue checks if v is derived from target (through UnOps,
// FieldAddrs, etc).
func referencesValue(v ssa.Value, target ssa.Value) bool {
	return referencesValueDepth(v, target, 0)
}

func referencesValueDepth(v ssa.Value, target ssa.Value, depth int) bool {
	if depth > 10 {
		return false
	}
	if v == target {
		return true
	}
	switch val := v.(type) {
	case *ssa.UnOp:
		return referencesValueDepth(val.X, target, depth+1)
	case *ssa.FieldAddr:
		return referencesValueDepth(val.X, target, depth+1)
	case *ssa.IndexAddr:
		return referencesValueDepth(val.X, target, depth+1)
	case *ssa.Phi:
		for _, edge := range val.Edges {
			if referencesValueDepth(edge, target, depth+1) {
				return true
			}
		}
	case *ssa.Convert:
		return referencesValueDepth(val.X, target, depth+1)
	case *ssa.TypeAssert:
		return referencesValueDepth(val.X, target, depth+1)
	}
	return false
}

// isAppendResult checks if v is the result of a call to append.
func isAppendResult(v ssa.Value) bool {
	call, ok := v.(*ssa.Call)
	if !ok {
		return false
	}
	return isAppendCall(call)
}
