package heuristics

import (
	"fmt"
	"go/constant"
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

// sliceResetInLoop returns true if the slice being appended to by the given
// call is also reset (re-sliced to zero, reallocated, or set to nil) somewhere
// within the same loop body. This detects the batch/flush pattern.
//
// It works by tracing the append's input slice argument through Phi chains
// (SSA register form) and checking for reset values among loop-internal edges.
// It also checks the store-based path for addressable variables.
func sliceResetInLoop(call *ssa.Call, loop *analysis.LoopDesc) bool {
	if len(call.Call.Args) < 1 {
		return false
	}

	// Phi-based path: trace the append's input slice through Phi chains.
	if hasResetInPhiChain(call.Call.Args[0], loop, 0) {
		return true
	}

	// Store-based path: check if the same address gets a reset stored.
	return hasResetStore(call, loop)
}

// hasResetInPhiChain checks if any loop-internal edge of the Phi chain
// rooted at v is a slice reset value. Only edges from blocks within the
// loop body are considered (initial values from outside are skipped).
func hasResetInPhiChain(v ssa.Value, loop *analysis.LoopDesc, depth int) bool {
	if depth > 3 {
		return false
	}
	phi, ok := v.(*ssa.Phi)
	if !ok {
		return false
	}
	for i, edge := range phi.Edges {

		if pred := phi.Block().Preds[i]; !loop.Body.Contains(pred) {
			continue
		}
		if isSliceReset(edge) {
			return true
		}
		if hasResetInPhiChain(edge, loop, depth+1) {
			return true
		}
	}
	return false
}

// hasResetStore checks the store-based path: finds the address where the
// append result is stored, and checks if a reset value is also stored to
// that address within the loop body.
func hasResetStore(call *ssa.Call, loop *analysis.LoopDesc) bool {
	refs := call.Referrers()
	if refs == nil {
		return false
	}
	var addr ssa.Value
	for _, ref := range *refs {
		if store, ok := ref.(*ssa.Store); ok {
			addr = store.Addr
			break
		}
	}
	if addr == nil {
		return false
	}
	for block := range loop.Body {
		for _, instr := range block.Instrs {
			store, ok := instr.(*ssa.Store)
			if !ok || store.Val == call {
				continue
			}
			if referencesValue(store.Addr, addr) && isSliceReset(store.Val) {
				return true
			}
		}
	}
	return false
}

// isSliceReset checks if v is a reset of a slice to empty:
//   - s[:0]           -> *ssa.Slice with High == 0
//   - make([]T, 0...) -> *ssa.MakeSlice with Len == 0
//   - nil             -> *ssa.Const with IsNil()
func isSliceReset(v ssa.Value) bool {
	switch val := v.(type) {
	case *ssa.Slice:
		if val.High != nil {
			if c, ok := val.High.(*ssa.Const); ok && c.Value != nil &&
				c.Value.Kind() == constant.Int {
				if n, exact := constant.Int64Val(c.Value); exact && n == 0 {
					return true
				}
			}
		}
	case *ssa.MakeSlice:
		if c, ok := val.Len.(*ssa.Const); ok && c.Value != nil &&
			c.Value.Kind() == constant.Int {
			if n, exact := constant.Int64Val(c.Value); exact && n == 0 {
				return true
			}
		}
	case *ssa.Const:
		return val.IsNil()
	}
	return false
}
