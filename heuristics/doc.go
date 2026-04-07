// Package heuristics implements the built-in mem-guard checks. Each
// Heuristic inspects an analysis.Context and returns finding.Findings for
// patterns that may cause unbounded memory growth.
package heuristics
