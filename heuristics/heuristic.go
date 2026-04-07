package heuristics

import (
	"github.com/ProfHercules/mem-guard/analysis"
	"github.com/ProfHercules/mem-guard/finding"
)

// Heuristic defines the interface for a single analysis check.
type Heuristic interface {
	Name() string
	Description() string
	Check(ctx *analysis.Context) []finding.Finding
}

// Default returns a fresh slice of the built-in heuristics.
func Default() []Heuristic {
	return []Heuristic{
		&AppendInLoop{},
		&MapGrowInLoop{},
		&UnboundedConcat{},
		&GoroutineSpawnInLoop{},
		&RecursiveAccumulator{},
		&CrossBoundaryGrowth{},
		&ChannelDrivenGrowth{},
	}
}
