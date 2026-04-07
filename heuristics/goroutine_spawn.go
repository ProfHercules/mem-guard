package heuristics

import (
	"fmt"

	"golang.org/x/tools/go/ssa"

	"github.com/ProfHercules/mem-guard/analysis"
	"github.com/ProfHercules/mem-guard/finding"
)

// GoroutineSpawnInLoop detects go statements inside unbounded loops.
type GoroutineSpawnInLoop struct{}

func (h *GoroutineSpawnInLoop) Name() string { return "GoroutineSpawnInLoop" }
func (h *GoroutineSpawnInLoop) Description() string {
	return "goroutine creation in unbounded loop"
}

func (h *GoroutineSpawnInLoop) Check(ctx *analysis.Context) []finding.Finding {
	var findings []finding.Finding

	for _, fn := range analysis.AnalyzedFunctions(ctx) {
		if fn.Blocks == nil {
			continue
		}
		for _, block := range fn.Blocks {
			for _, instr := range block.Instrs {
				goInstr, ok := instr.(*ssa.Go)
				if !ok {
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
						Position:  findingPos(ctx.Fset, goInstr, fn),
						Message:   "goroutine spawned in unbounded loop - each goroutine allocates stack memory",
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
