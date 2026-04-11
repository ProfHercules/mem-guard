package heuristics

import (
	"fmt"

	"golang.org/x/tools/go/ssa"

	"github.com/ProfHercules/mem-guard/analysis"
	"github.com/ProfHercules/mem-guard/finding"
)

// RecursiveAccumulator detects recursive functions that grow a collection
// parameter without a visible depth limit.
type RecursiveAccumulator struct{}

func (h *RecursiveAccumulator) Name() string { return "RecursiveAccumulator" }
func (h *RecursiveAccumulator) Description() string {
	return "recursive function that grows a collection parameter without depth limit"
}

func (h *RecursiveAccumulator) Check(ctx *analysis.Context) []finding.Finding {
	var findings []finding.Finding

	for _, fn := range analysis.AnalyzedFunctions(ctx) {
		if fn.Blocks == nil {
			continue
		}
		if !callsSelf(fn) {
			continue
		}
		for i, param := range fn.Params {
			if !growsParam(fn, param, i) {
				continue
			}
			if isMapType(param.Type()) && isGuardMap(fn, param) {
				break // map guards itself, growth bounded by unique keys
			}
			if hasVisitedGuard(fn, i) {
				break // bounded by visited guard, suppress
			}
			findings = append(findings, finding.Finding{
				Heuristic: h.Name(),
				Severity:  finding.SeverityWarning,
				Position:  funcPosition(ctx.Fset, fn),
				Message:   "recursive function grows a collection parameter without visible depth limit",
				FuncName:  targetFuncName(fn),
				Details:   fmt.Sprintf("parameter %d (%s) is grown recursively", i, param.Name()),
			})
			break // one finding per function
		}
	}
	return findings
}

// callsSelf returns true if fn contains a call to itself (direct recursion).
func callsSelf(fn *ssa.Function) bool {
	for _, block := range fn.Blocks {
		for _, instr := range block.Instrs {
			call, ok := instr.(*ssa.Call)
			if !ok {
				continue
			}
			if callee := call.Call.StaticCallee(); callee == fn {
				return true
			}
		}
	}
	return false
}

// hasVisitedGuard returns true if fn has a map parameter (other than the grown
// one) that acts as a visited-set guard: the map is looked up with an early
// return, and updated before the recursive self-call.
func hasVisitedGuard(fn *ssa.Function, grownParamIdx int) bool {
	for i, param := range fn.Params {
		if i == grownParamIdx {
			continue // the grown collection itself is not a guard
		}
		if !isMapType(param.Type()) {
			continue
		}
		if isGuardMap(fn, param) {
			return true
		}
	}
	return false
}

// isGuardMap returns true if mapParam is used as a visited guard in fn:
// there is a Lookup on mapParam feeding into an If with an early Return,
// and a MapUpdate on mapParam somewhere in fn.
func isGuardMap(fn *ssa.Function, mapParam *ssa.Parameter) bool {
	var hasMapUpdate bool
	for _, block := range fn.Blocks {
		for _, instr := range block.Instrs {
			if update, ok := instr.(*ssa.MapUpdate); ok {
				if referencesValue(update.Map, mapParam) {
					hasMapUpdate = true
				}
			}
		}
	}
	if !hasMapUpdate {
		return false
	}

	for _, block := range fn.Blocks {
		for _, instr := range block.Instrs {
			lookup, ok := instr.(*ssa.Lookup)
			if !ok {
				continue
			}
			if !referencesValue(lookup.X, mapParam) {
				continue
			}
			if feedsIntoEarlyReturn(lookup, fn) {
				return true
			}
		}
	}
	return false
}

// feedsIntoEarlyReturn checks if the result of a Lookup feeds into an If
// instruction where one branch leads to a Return (early exit).
func feedsIntoEarlyReturn(lookup *ssa.Lookup, fn *ssa.Function) bool {
	refs := lookup.Referrers()
	if refs == nil {
		return false
	}

	// Collect the lookup result and any Extract of it (for comma-ok).
	candidates := []ssa.Value{lookup}
	for _, ref := range *refs {
		if ext, ok := ref.(*ssa.Extract); ok {
			candidates = append(candidates, ext)
		}
	}

	for _, cand := range candidates {
		crefs := cand.Referrers()
		if crefs == nil {
			continue
		}
		for _, cref := range *crefs {
			ifInstr, ok := cref.(*ssa.If)
			if !ok {
				continue
			}
			for _, succ := range ifInstr.Block().Succs {
				if blockLeadsToReturn(succ, fn, 0, make(map[*ssa.BasicBlock]bool)) {
					return true
				}
			}
		}
	}
	return false
}

// blockLeadsToReturn checks if a block reaches a Return within a few steps
// without encountering a recursive self-call. Depth-limited to avoid
// traversing the entire CFG.
func blockLeadsToReturn(block *ssa.BasicBlock, fn *ssa.Function, depth int, visited map[*ssa.BasicBlock]bool) bool {
	if depth > 3 || visited[block] {
		return false
	}
	visited[block] = true

	for _, instr := range block.Instrs {
		if call, ok := instr.(*ssa.Call); ok {
			if callee := call.Call.StaticCallee(); callee == fn {
				return false // recursive call on this path, not an early return
			}
		}
		if _, ok := instr.(*ssa.Return); ok {
			return true
		}
	}
	for _, succ := range block.Succs {
		if blockLeadsToReturn(succ, fn, depth+1, visited) {
			return true
		}
	}
	return false
}
