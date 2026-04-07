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
			if growsParam(fn, param, i) {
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
