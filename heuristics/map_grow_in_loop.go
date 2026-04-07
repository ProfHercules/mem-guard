package heuristics

import (
	"fmt"

	"golang.org/x/tools/go/ssa"

	"github.com/ProfHercules/mem-guard/analysis"
	"github.com/ProfHercules/mem-guard/finding"
)

// MapGrowInLoop detects map key assignments inside unbounded loop bodies.
type MapGrowInLoop struct{}

func (h *MapGrowInLoop) Name() string        { return "MapGrowInLoop" }
func (h *MapGrowInLoop) Description() string { return "map assignment inside unbounded loop" }

func (h *MapGrowInLoop) Check(ctx *analysis.Context) []finding.Finding {
	var findings []finding.Finding

	for _, fn := range analysis.AnalyzedFunctions(ctx) {
		if fn.Blocks == nil {
			continue
		}
		for _, block := range fn.Blocks {
			for _, instr := range block.Instrs {
				if _, ok := instr.(*ssa.MapUpdate); !ok {
					continue
				}
				loops := ctx.LoopInfo.InLoop(fn, block)
				for _, loop := range loops {
					if !loop.IsUnbounded() {
						continue
					}
					if loop.HasExitFromBlock(block) {
						continue
					}
					findings = append(findings, finding.Finding{
						Heuristic: h.Name(),
						Severity:  severityForLoop(loop),
						Position:  findingPos(ctx.Fset, instr, fn),
						Message:   "map assignment in unbounded loop may cause unlimited memory growth",
						LoopKind:  loop.Kind,
						FuncName:  targetFuncName(fn),
						Details:   fmt.Sprintf("loop kind: %s", loop.Kind),
					})
				}
			}
		}
	}
	return findings
}
