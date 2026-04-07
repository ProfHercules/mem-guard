package heuristics

import (
	"fmt"
	"go/types"

	"golang.org/x/tools/go/ssa"

	"github.com/ProfHercules/mem-guard/analysis"
	"github.com/ProfHercules/mem-guard/finding"
)

// UnboundedConcat detects string concatenation in unbounded loops.
type UnboundedConcat struct{}

func (h *UnboundedConcat) Name() string        { return "UnboundedConcat" }
func (h *UnboundedConcat) Description() string { return "string concatenation in unbounded loop" }

func (h *UnboundedConcat) Check(ctx *analysis.Context) []finding.Finding {
	var findings []finding.Finding

	for _, fn := range analysis.AnalyzedFunctions(ctx) {
		if fn.Blocks == nil {
			continue
		}
		for _, block := range fn.Blocks {
			for _, instr := range block.Instrs {
				binOp, ok := instr.(*ssa.BinOp)
				if !ok {
					continue
				}
				if binOp.Op.String() != "+" {
					continue
				}
				if !types.Identical(binOp.Type(), types.Typ[types.String]) {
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
						Message:   "string concatenation in unbounded loop causes quadratic memory allocation",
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
