// Package memguard detects unbounded memory growth patterns in Go programs.
//
// It loads packages with golang.org/x/tools/go/packages, builds the SSA
// representation, and runs heuristics that flag append/map-grow/string-concat/
// goroutine-spawn inside unbounded loops, recursive accumulators, cross-package
// growth via passed-by-reference collections, and channel-driven growth.
//
// The library entry point is Analyze. The CLI lives at cmd/mem-guard.
package memguard
