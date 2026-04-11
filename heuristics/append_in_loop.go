package heuristics

import (
	"fmt"

	"golang.org/x/tools/go/ssa"

	"github.com/ProfHercules/mem-guard/analysis"
	"github.com/ProfHercules/mem-guard/finding"
)

// AppendInLoop detects append() calls inside unbounded loop bodies.
type AppendInLoop struct{}

func (h *AppendInLoop) Name() string        { return "AppendInLoop" }
func (h *AppendInLoop) Description() string { return "append() call inside unbounded loop" }

func (h *AppendInLoop) Check(ctx *analysis.Context) []finding.Finding {
	var findings []finding.Finding

	for _, fn := range analysis.AnalyzedFunctions(ctx) {
		if fn.Blocks == nil {
			continue
		}
		for _, block := range fn.Blocks {
			for _, instr := range block.Instrs {
				call, ok := instr.(*ssa.Call)
				if !ok || !isAppendCall(call) {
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
					if sliceResetInLoop(call, loop) {
						continue
					}
					findings = append(findings, finding.Finding{
						Heuristic: h.Name(),
						Severity:  severityForLoop(loop),
						Position:  findingPos(ctx.Fset, instr, fn),
						Message:   "append() in unbounded loop may cause unlimited memory growth",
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
