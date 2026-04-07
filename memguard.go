package memguard

import (
	"github.com/ProfHercules/mem-guard/analysis"
	"github.com/ProfHercules/mem-guard/finding"
	"github.com/ProfHercules/mem-guard/heuristics"
)

// Re-exports so callers can use a single package import.
type (
	Finding   = finding.Finding
	Severity  = finding.Severity
	Heuristic = heuristics.Heuristic
)

const (
	SeverityInfo    = finding.SeverityInfo
	SeverityWarning = finding.SeverityWarning
	SeverityError   = finding.SeverityError
)

// Options controls an Analyze call.
type Options struct {
	// Dir is the working directory for package loading. Empty means cwd.
	Dir string
	// Heuristics overrides the built-in heuristic set. Nil means
	// DefaultHeuristics().
	Heuristics []Heuristic
}

// DefaultHeuristics returns a fresh slice of the built-in heuristics.
func DefaultHeuristics() []Heuristic {
	return heuristics.Default()
}

// Analyze loads the given Go package patterns and runs the configured
// heuristics. Findings are returned sorted (errors first, then file/line).
func Analyze(patterns []string, opts Options) ([]Finding, error) {
	ctx, err := analysis.BuildContext(patterns, opts.Dir)
	if err != nil {
		return nil, err
	}
	hs := opts.Heuristics
	if hs == nil {
		hs = DefaultHeuristics()
	}
	var all []Finding
	for _, h := range hs {
		all = append(all, h.Check(ctx)...)
	}
	finding.Sort(all)
	return all, nil
}
