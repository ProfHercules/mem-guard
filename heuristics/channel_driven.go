package heuristics

import (
	"fmt"
	"go/types"

	"golang.org/x/tools/go/ssa"

	"github.com/ProfHercules/mem-guard/analysis"
	"github.com/ProfHercules/mem-guard/finding"
)

// ChannelDrivenGrowth detects collecting from channels into growing data
// structures.
type ChannelDrivenGrowth struct{}

func (h *ChannelDrivenGrowth) Name() string { return "ChannelDrivenGrowth" }
func (h *ChannelDrivenGrowth) Description() string {
	return "collecting from channel into growing data structure"
}

func (h *ChannelDrivenGrowth) Check(ctx *analysis.Context) []finding.Finding {
	var findings []finding.Finding

	for _, fn := range analysis.AnalyzedFunctions(ctx) {
		if fn.Blocks == nil {
			continue
		}
		for _, block := range fn.Blocks {
			loops := ctx.LoopInfo.InLoop(fn, block)
			if len(loops) == 0 {
				continue
			}

			for _, loop := range loops {
				if !loop.IsUnbounded() {
					continue
				}
				if !loopHasChannelRecv(loop) {
					continue
				}
				if !loopHasGrowth(loop) {
					continue
				}
				pos := ctx.Fset.Position(loop.Header.Instrs[0].Pos())
				if !pos.IsValid() {
					pos = funcPosition(ctx.Fset, fn)
				}
				findings = append(findings, finding.Finding{
					Heuristic: h.Name(),
					Severity:  finding.SeverityWarning,
					Position:  pos,
					Message:   "channel values collected into growing data structure - unbounded if channel is unbounded",
					LoopKind:  loop.Kind,
					FuncName:  targetFuncName(fn),
					Details:   fmt.Sprintf("loop kind: %s", loop.Kind),
				})
				break // one finding per loop
			}
		}
	}
	return deduplicateFindings(findings)
}

// loopHasChannelRecv checks if any block in the loop body contains a channel
// receive or select.
func loopHasChannelRecv(loop *analysis.LoopDesc) bool {
	for block := range loop.Body {
		for _, instr := range block.Instrs {
			if recv, ok := instr.(*ssa.UnOp); ok {
				if _, isChan := recv.X.Type().Underlying().(*types.Chan); isChan {
					return true
				}
			}
			if _, ok := instr.(*ssa.Select); ok {
				return true
			}
		}
	}
	return false
}

// loopHasGrowth checks if any block in the loop body contains an unbounded
// append or map update. Appends with a corresponding reset (batch/flush
// pattern) are not considered growth.
func loopHasGrowth(loop *analysis.LoopDesc) bool {
	for block := range loop.Body {
		for _, instr := range block.Instrs {
			if call, ok := instr.(*ssa.Call); ok && isAppendCall(call) {
				if !sliceResetInLoop(call, loop) {
					return true
				}
				continue
			}
			if _, ok := instr.(*ssa.MapUpdate); ok {
				return true
			}
		}
	}
	return false
}

// deduplicateFindings removes duplicate findings at the same position.
func deduplicateFindings(findings []finding.Finding) []finding.Finding {
	type key struct {
		file      string
		line      int
		heuristic string
	}
	seen := make(map[key]struct{})
	var result []finding.Finding
	for _, f := range findings {
		k := key{file: f.Position.Filename, line: f.Position.Line, heuristic: f.Heuristic}
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		result = append(result, f)
	}
	return result
}
