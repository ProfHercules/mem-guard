package heuristics

import (
	"fmt"

	"golang.org/x/tools/go/ssa"

	"github.com/ProfHercules/mem-guard/analysis"
	"github.com/ProfHercules/mem-guard/finding"
)

// CrossBoundaryGrowth detects loops that call functions which grow passed-in
// collections via pointer or map reference.
type CrossBoundaryGrowth struct{}

func (h *CrossBoundaryGrowth) Name() string { return "CrossBoundaryGrowth" }
func (h *CrossBoundaryGrowth) Description() string {
	return "loop calls function that grows a passed-by-reference collection"
}

func (h *CrossBoundaryGrowth) Check(ctx *analysis.Context) []finding.Finding {
	var findings []finding.Finding

	growers := findGrowers(ctx)

	for _, fn := range analysis.AnalyzedFunctions(ctx) {
		if fn.Blocks == nil {
			continue
		}
		for _, block := range fn.Blocks {
			loops := ctx.LoopInfo.InLoop(fn, block)
			if len(loops) == 0 {
				continue
			}

			for _, instr := range block.Instrs {
				call, ok := instr.(*ssa.Call)
				if !ok {
					continue
				}
				callee := call.Call.StaticCallee()
				if callee == nil {
					continue
				}

				growingParams, found := growers[callee]
				if !found {
					continue
				}

				for _, loop := range loops {
					if !loop.IsUnbounded() {
						continue
					}
					if loop.HasExitFromBlock(block) {
						continue
					}
					for _, paramIdx := range growingParams {
						findings = append(findings, finding.Finding{
							Heuristic: h.Name(),
							Severity:  finding.SeverityWarning,
							Position:  findingPos(ctx.Fset, instr, fn),
							Message:   fmt.Sprintf("call to %s() in unbounded loop grows parameter %d", callee.Name(), paramIdx),
							LoopKind:  loop.Kind,
							FuncName:  targetFuncName(fn),
							Details:   fmt.Sprintf("callee %s grows param %d, loop kind: %s", callee.Name(), paramIdx, loop.Kind),
						})
					}
				}
			}
		}
	}
	return findings
}

// findGrowers scans all functions reachable in the call graph and returns the
// indices of pointer-to-slice or map parameters that each function grows.
func findGrowers(ctx *analysis.Context) map[*ssa.Function][]int {
	result := make(map[*ssa.Function][]int)

	for fn := range ctx.CallGraph.Nodes {
		if fn == nil || fn.Blocks == nil {
			continue
		}
		var growingParams []int
		for i, param := range fn.Params {
			if growsParam(fn, param, i) {
				growingParams = append(growingParams, i)
			}
		}
		if len(growingParams) > 0 {
			result[fn] = growingParams
		}
	}
	return result
}
