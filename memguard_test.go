package memguard_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	memguard "github.com/ProfHercules/mem-guard"
	"github.com/ProfHercules/mem-guard/analysis"
	"github.com/ProfHercules/mem-guard/heuristics"
)

func loadTestContext(t *testing.T, patterns ...string) *analysis.Context {
	t.Helper()
	ctx, err := analysis.BuildContext(patterns, ".")
	require.NoError(t, err, "failed to load test packages")
	return ctx
}

func runHeuristic(t *testing.T, h memguard.Heuristic, patterns ...string) []memguard.Finding {
	t.Helper()
	ctx := loadTestContext(t, patterns...)
	return h.Check(ctx)
}

func hasFindingForFunc(findings []memguard.Finding, funcName string) bool {
	for _, f := range findings {
		if f.FuncName == funcName {
			return true
		}
	}
	return false
}

func findingsForFunc(findings []memguard.Finding, funcName string) []memguard.Finding {
	var result []memguard.Finding
	for _, f := range findings {
		if f.FuncName == funcName {
			result = append(result, f)
		}
	}
	return result
}

func findingsForHeuristic(findings []memguard.Finding, name string) []memguard.Finding {
	var result []memguard.Finding
	for _, f := range findings {
		if f.Heuristic == name {
			result = append(result, f)
		}
	}
	return result
}

// --- loop detection tests ---

func TestLoopDetection_Unbounded(t *testing.T) {
	ctx := loadTestContext(t, "./testdata/unbounded")

	totalLoops := 0
	unboundedLoops := 0
	for _, loops := range ctx.LoopInfo.FuncLoops {
		for _, loop := range loops {
			totalLoops++
			if loop.IsUnbounded() {
				unboundedLoops++
			}
		}
	}

	assert.Greater(t, totalLoops, 0, "should detect at least one loop")
	assert.Greater(t, unboundedLoops, 0, "should detect unbounded loops in unbounded testdata")
}

func TestLoopDetection_Bounded(t *testing.T) {
	ctx := loadTestContext(t, "./testdata/bounded")

	for fn, loops := range ctx.LoopInfo.FuncLoops {
		for _, loop := range loops {
			assert.Equal(t, analysis.BoundBounded, loop.Bounded,
				"function %s loop should be classified as bounded, got %s (%s)",
				fn.Name(), loop.Bounded, loop.Kind)
		}
	}
}

func TestLoopKindClassification(t *testing.T) {
	ctxUnbounded := loadTestContext(t, "./testdata/unbounded")
	ctxBounded := loadTestContext(t, "./testdata/bounded")

	tests := []struct {
		funcName string
		wantKind string
		ctx      *analysis.Context
	}{
		{"InfiniteAppend", "infinite loop", ctxUnbounded},
		{"ChannelCollect", "range over channel", ctxUnbounded},
		{"IteratorAppend", "external iterator loop", ctxUnbounded},
		{"ScannerLoop", "bounded iterator loop", ctxBounded},
	}

	for _, tt := range tests {
		t.Run(tt.funcName, func(t *testing.T) {
			var found bool
			for fn, loops := range tt.ctx.LoopInfo.FuncLoops {
				if fn.Name() != tt.funcName {
					continue
				}
				for _, loop := range loops {
					if loop.Kind == tt.wantKind {
						found = true
					}
				}
			}
			assert.True(t, found,
				"expected function %s to have a loop with kind %q", tt.funcName, tt.wantKind)
		})
	}
}

func TestBuildContext_InvalidPackage(t *testing.T) {
	_, err := analysis.BuildContext([]string{"./nonexistent/package"}, ".")
	require.Error(t, err, "loading a nonexistent package should fail")
}

func TestLoopDetection_CountedLoop(t *testing.T) {
	ctx := loadTestContext(t, "./testdata/bounded")

	var foundCounted bool
	for fn, loops := range ctx.LoopInfo.FuncLoops {
		if fn.Name() == "ClassicCountedLoop" || fn.Name() == "VariableCountedLoop" {
			for _, loop := range loops {
				if loop.Kind == "counted for loop" && loop.Bounded == analysis.BoundBounded {
					foundCounted = true
				}
			}
		}
	}
	assert.True(t, foundCounted, "should classify counted for loops as bounded")
}

func TestLoopDetection_RangeOverCollection(t *testing.T) {
	ctx := loadTestContext(t, "./testdata/bounded")

	var foundRange bool
	for fn, loops := range ctx.LoopInfo.FuncLoops {
		if fn.Name() == "RangeSlice" || fn.Name() == "RangeMap" {
			for _, loop := range loops {
				if loop.Kind == "range over collection" && loop.Bounded == analysis.BoundBounded {
					foundRange = true
				}
			}
		}
	}
	assert.True(t, foundRange, "should classify range-over-collection loops as bounded")
}

// --- heuristic tests ---

func TestAppendInLoop(t *testing.T) {
	findings := runHeuristic(t, &heuristics.AppendInLoop{},
		"./testdata/unbounded",
		"./testdata/bounded",
		"./testdata/batch_flush",
	)

	tests := []struct {
		name      string
		funcName  string
		wantFound bool
	}{
		{"infinite loop append", "InfiniteAppend", true},
		{"channel range append", "ChannelCollect", true},
		{"external iterator append", "IteratorAppend", true},
		{"conditional loop append", "ConditionalLoopAppend", true},
		{"bounded range slice", "RangeSlice", false},
		{"classic counted loop", "ClassicCountedLoop", false},
		{"variable counted loop", "VariableCountedLoop", false},
		{"range over map", "RangeMap", false},
		{"loop with break on len", "LoopWithBreak", false},
		{"bounded iterator scanner loop", "ScannerLoop", false},
		{"batch flush re-slice", "BatchFlushAppend", false},
		{"batch flush make", "BatchFlushMake", false},
		{"batch flush nil reset", "BatchFlushNil", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			found := hasFindingForFunc(findings, tt.funcName)
			assert.Equal(t, tt.wantFound, found,
				"AppendInLoop(%s) = %v, want %v; findings: %v",
				tt.funcName, found, tt.wantFound, findingsForFunc(findings, tt.funcName))
		})
	}
}

func TestMapGrowInLoop(t *testing.T) {
	findings := runHeuristic(t, &heuristics.MapGrowInLoop{},
		"./testdata/unbounded",
		"./testdata/bounded",
	)

	tests := []struct {
		name      string
		funcName  string
		wantFound bool
	}{
		{"map in infinite loop", "MapInInfiniteLoop", true},
		{"map from channel", "MapFromChannel", true},
		{"map in counted loop", "MapInCountedLoop", false},
		{"map range over slice", "MapRangeOverSlice", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			found := hasFindingForFunc(findings, tt.funcName)
			assert.Equal(t, tt.wantFound, found,
				"MapGrowInLoop(%s) = %v, want %v", tt.funcName, found, tt.wantFound)
		})
	}
}

func TestUnboundedConcat(t *testing.T) {
	findings := runHeuristic(t, &heuristics.UnboundedConcat{},
		"./testdata/unbounded",
		"./testdata/bounded",
	)

	tests := []struct {
		name      string
		funcName  string
		wantFound bool
	}{
		{"string concat in infinite loop", "StringConcatLoop", true},
		{"string concat from channel", "StringConcatFromChannel", true},
		{"bounded string concat", "StringConcatBounded", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			found := hasFindingForFunc(findings, tt.funcName)
			assert.Equal(t, tt.wantFound, found,
				"UnboundedConcat(%s) = %v, want %v", tt.funcName, found, tt.wantFound)
		})
	}
}

func TestGoroutineSpawnInLoop(t *testing.T) {
	findings := runHeuristic(t, &heuristics.GoroutineSpawnInLoop{},
		"./testdata/goroutine",
	)

	tests := []struct {
		name      string
		funcName  string
		wantFound bool
	}{
		{"spawn from channel", "SpawnFromChannel", true},
		{"infinite spawn", "InfiniteSpawn", true},
		{"bounded spawn", "BoundedSpawn", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			found := hasFindingForFunc(findings, tt.funcName)
			assert.Equal(t, tt.wantFound, found,
				"GoroutineSpawnInLoop(%s) = %v, want %v", tt.funcName, found, tt.wantFound)
		})
	}
}

func TestRecursiveAccumulator(t *testing.T) {
	findings := runHeuristic(t, &heuristics.RecursiveAccumulator{},
		"./testdata/recursive",
	)

	tests := []struct {
		name      string
		funcName  string
		wantFound bool
	}{
		{"flatten tree", "FlattenTree", true},
		{"collect keys", "CollectKeys", true},
		{"safe recursion (no collection growth)", "SafeRecursion", false},
		{"visited guard suppresses", "CollectDepsWithVisited", false},
		{"self-guarded map suppresses", "WalkGraphVisited", false},
		{"no guard still triggers", "CollectDepsNoVisited", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			found := hasFindingForFunc(findings, tt.funcName)
			assert.Equal(t, tt.wantFound, found,
				"RecursiveAccumulator(%s) = %v, want %v", tt.funcName, found, tt.wantFound)
		})
	}
}

func TestCrossBoundaryGrowth(t *testing.T) {
	findings := runHeuristic(t, &heuristics.CrossBoundaryGrowth{},
		"./testdata/crosspackage/...",
	)

	tests := []struct {
		name      string
		funcName  string
		wantFound bool
	}{
		{"cross-package slice growth via channel loop", "ProcessChannel", true},
		{"cross-package map growth via channel loop", "ProcessChannelMap", true},
		{"safe cross-package call (no growth)", "SafeProcessing", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			found := hasFindingForFunc(findings, tt.funcName)
			assert.Equal(t, tt.wantFound, found,
				"CrossBoundaryGrowth(%s) = %v, want %v; findings: %v",
				tt.funcName, found, tt.wantFound, findings)
		})
	}
}

func TestChannelDrivenGrowth(t *testing.T) {
	findings := runHeuristic(t, &heuristics.ChannelDrivenGrowth{},
		"./testdata/unbounded",
		"./testdata/bounded",
		"./testdata/batch_flush",
	)

	assert.True(t, len(findings) >= 2,
		"expected at least 2 ChannelDrivenGrowth findings, got %d: %v", len(findings), findings)

	for _, f := range findings {
		assert.NotEqual(t, "RangeSlice", f.FuncName, "should not flag bounded range patterns")
		assert.NotEqual(t, "ClassicCountedLoop", f.FuncName, "should not flag counted loops")
		assert.NotEqual(t, "BatchFlushAppend", f.FuncName, "should not flag batch/flush patterns")
		assert.NotEqual(t, "BatchFlushMake", f.FuncName, "should not flag batch/flush patterns")
		assert.NotEqual(t, "BatchFlushNil", f.FuncName, "should not flag batch/flush patterns")
	}
}

func TestMixedPatterns(t *testing.T) {
	ctx := loadTestContext(t, "./testdata/mixed")

	var allFindings []memguard.Finding
	for _, h := range memguard.DefaultHeuristics() {
		allFindings = append(allFindings, h.Check(ctx)...)
	}

	tests := []struct {
		name      string
		funcName  string
		wantFound bool
	}{
		{"select loop growth", "SelectLoop", true},
		{"nested loop outer unbounded", "NestedLoopGrowth", true},
		{"multiple growth sites", "MultipleGrowthSites", true},
		{"conditional growth in loop", "ConditionalGrowthInLoop", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			found := hasFindingForFunc(allFindings, tt.funcName)
			assert.Equal(t, tt.wantFound, found,
				"MixedPatterns(%s) = %v, want %v; findings for func: %v",
				tt.funcName, found, tt.wantFound, findingsForFunc(allFindings, tt.funcName))
		})
	}
}

func TestSeverityLevels(t *testing.T) {
	ctx := loadTestContext(t, "./testdata/unbounded")

	var allFindings []memguard.Finding
	for _, h := range memguard.DefaultHeuristics() {
		allFindings = append(allFindings, h.Check(ctx)...)
	}

	infiniteFindings := findingsForFunc(allFindings, "InfiniteAppend")
	require.NotEmpty(t, infiniteFindings, "expected findings for InfiniteAppend")
	for _, f := range infiniteFindings {
		assert.Equal(t, memguard.SeverityError, f.Severity,
			"infinite loop findings should be Error severity, got %s", f.Severity)
	}

	channelFindings := findingsForHeuristic(allFindings, "ChannelDrivenGrowth")
	require.NotEmpty(t, channelFindings, "expected ChannelDrivenGrowth findings")
	for _, f := range channelFindings {
		assert.Equal(t, memguard.SeverityWarning, f.Severity,
			"channel-driven findings should be Warning severity, got %s", f.Severity)
	}
}

func TestAllHeuristicsRegistered(t *testing.T) {
	hs := memguard.DefaultHeuristics()
	names := make(map[string]bool)
	for _, h := range hs {
		assert.NotEmpty(t, h.Name(), "heuristic must have a name")
		assert.NotEmpty(t, h.Description(), "heuristic %s must have a description", h.Name())
		assert.False(t, names[h.Name()], "duplicate heuristic name: %s", h.Name())
		names[h.Name()] = true
	}

	expectedNames := []string{
		"AppendInLoop",
		"MapGrowInLoop",
		"UnboundedConcat",
		"GoroutineSpawnInLoop",
		"RecursiveAccumulator",
		"CrossBoundaryGrowth",
		"ChannelDrivenGrowth",
	}
	for _, name := range expectedNames {
		assert.True(t, names[name], "expected heuristic %s to be registered", name)
	}
}

// --- example for godoc ---

func ExampleAnalyze() {
	findings, err := memguard.Analyze([]string{"./testdata/bounded"}, memguard.Options{})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("findings:", len(findings))
	// Output: findings: 0
}
