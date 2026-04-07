package finding

import (
	"encoding/json"
	"fmt"
	"go/token"
	"io"
	"sort"
	"strings"
)

// Severity indicates confidence that a finding is a real issue.
type Severity int

const (
	SeverityInfo    Severity = iota // pattern detected, may be intentional
	SeverityWarning                 // likely an issue but uncertain
	SeverityError                   // high confidence unbounded growth
)

func (s Severity) String() string {
	switch s {
	case SeverityInfo:
		return "info"
	case SeverityWarning:
		return "warning"
	case SeverityError:
		return "error"
	default:
		return "unknown"
	}
}

func (s Severity) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

// Finding represents a single analysis result.
type Finding struct {
	Heuristic string         `json:"heuristic"`
	Severity  Severity       `json:"severity"`
	Position  token.Position `json:"position"`
	Message   string         `json:"message"`
	LoopKind  string         `json:"loop_kind,omitempty"`
	FuncName  string         `json:"func_name"`
	Details   string         `json:"details,omitempty"`
}

func (f Finding) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s: [%s] %s: %s", f.Position, f.Severity, f.Heuristic, f.Message)
	if f.Details != "" {
		fmt.Fprintf(&b, " (%s)", f.Details)
	}
	return b.String()
}

// Sort orders findings by severity (error first), then file, then line.
func Sort(findings []Finding) {
	sort.Slice(findings, func(i, j int) bool {
		if findings[i].Severity != findings[j].Severity {
			return findings[i].Severity > findings[j].Severity
		}
		if findings[i].Position.Filename != findings[j].Position.Filename {
			return findings[i].Position.Filename < findings[j].Position.Filename
		}
		return findings[i].Position.Line < findings[j].Position.Line
	})
}

// PrintText writes findings as human-readable text.
func PrintText(w io.Writer, findings []Finding) error {
	for _, f := range findings {
		if _, err := fmt.Fprintln(w, f.String()); err != nil {
			return err
		}
	}
	return nil
}

// PrintJSON writes findings as a JSON array.
func PrintJSON(w io.Writer, findings []Finding) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(findings)
}
