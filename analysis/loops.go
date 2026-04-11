package analysis

import (
	"go/types"
	"slices"

	"golang.org/x/tools/go/ssa"
)

// Boundedness classifies whether a loop is provably bounded.
type Boundedness int

const (
	BoundUnknown   Boundedness = iota // assume unbounded (fail-open)
	BoundBounded                      // provably bounded
	BoundUnbounded                    // provably unbounded
)

func (b Boundedness) String() string {
	switch b {
	case BoundBounded:
		return "bounded"
	case BoundUnbounded:
		return "unbounded"
	default:
		return "unknown"
	}
}

// LoopDesc describes a single natural loop detected in the CFG.
type LoopDesc struct {
	Header    *ssa.BasicBlock
	BackEdges []*ssa.BasicBlock // blocks with back-edges to Header
	Body      blockSet          // all blocks in the loop body
	Bounded   Boundedness
	Kind      string // human-readable classification
}

// blockSet is a set of basic blocks for fast membership testing.
type blockSet map[*ssa.BasicBlock]struct{}

func newBlockSet() blockSet {
	return make(blockSet)
}

func (s blockSet) Add(b *ssa.BasicBlock) {
	s[b] = struct{}{}
}

func (s blockSet) Contains(b *ssa.BasicBlock) bool {
	_, ok := s[b]
	return ok
}

// LoopAnalysis stores pre-computed loop information for all functions.
type LoopAnalysis struct {
	FuncLoops map[*ssa.Function][]*LoopDesc
}

// AnalyzeLoops detects and classifies all natural loops in the given packages.
func AnalyzeLoops(prog *ssa.Program, pkgs []*ssa.Package) *LoopAnalysis {
	la := &LoopAnalysis{
		FuncLoops: make(map[*ssa.Function][]*LoopDesc),
	}
	for _, fn := range allPackageFunctions(prog, pkgs) {
		analyzeFunc(la, fn)
	}
	return la
}

func analyzeFunc(la *LoopAnalysis, fn *ssa.Function) {
	if fn.Blocks == nil {
		return
	}

	if loops := detectLoops(fn); len(loops) > 0 {
		la.FuncLoops[fn] = loops
	}

	// Also analyze anonymous functions (closures) defined within fn.
	for _, anon := range fn.AnonFuncs {
		analyzeFunc(la, anon)
	}
}

// detectLoops finds natural loops via back-edge detection using the dominator tree.
// A back-edge is an edge B -> H where H dominates B.
func detectLoops(fn *ssa.Function) []*LoopDesc {
	if len(fn.Blocks) == 0 {
		return nil
	}

	dominates := buildDominatesMap(fn)

	var backEdges []backEdge

	for _, block := range fn.Blocks {
		for _, succ := range block.Succs {
			if dominatesBlock(dominates, succ, block) {
				backEdges = append(backEdges, backEdge{from: block, to: succ})
			}
		}
	}

	headerEdges := make(map[*ssa.BasicBlock][]backEdge)
	for _, be := range backEdges {
		headerEdges[be.to] = append(headerEdges[be.to], be)
	}

	var loops []*LoopDesc
	for header, edges := range headerEdges {
		body := computeLoopBody(header, edges)

		var backs []*ssa.BasicBlock
		for _, e := range edges {
			backs = append(backs, e.from)
		}

		loop := &LoopDesc{
			Header:    header,
			BackEdges: backs,
			Body:      body,
		}
		classifyLoop(fn, loop)
		loops = append(loops, loop)
	}

	return loops
}

// buildDominatesMap returns a map where dom[A] contains all blocks that A dominates.
func buildDominatesMap(fn *ssa.Function) map[*ssa.BasicBlock]blockSet {
	dom := make(map[*ssa.BasicBlock]blockSet)
	for _, block := range fn.Blocks {
		dom[block] = newBlockSet()
	}
	for _, block := range fn.Blocks {
		for cur := block; cur != nil; {
			dom[cur].Add(block)
			cur = cur.Idom()
		}
	}
	return dom
}

// dominatesBlock returns true if h dominates b.
func dominatesBlock(dom map[*ssa.BasicBlock]blockSet, h, b *ssa.BasicBlock) bool {
	s, ok := dom[h]
	if !ok {
		return false
	}
	return s.Contains(b)
}

// computeLoopBody finds all blocks in the loop defined by the given back-edges to header.
// Uses reverse DFS from each back-edge source, stopping at header.
func computeLoopBody(header *ssa.BasicBlock, edges []backEdge) blockSet {
	body := newBlockSet()
	body.Add(header)

	var stack []*ssa.BasicBlock
	for _, e := range edges {
		if !body.Contains(e.from) {
			body.Add(e.from)
			stack = append(stack, e.from)
		}
	}

	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, pred := range n.Preds {
			if !body.Contains(pred) {
				body.Add(pred)
				stack = append(stack, pred)
			}
		}
	}

	return body
}

type backEdge struct {
	from, to *ssa.BasicBlock
}

// classifyLoop determines the boundedness and kind of a loop.
func classifyLoop(_ *ssa.Function, loop *LoopDesc) {
	header := loop.Header

	if kind, bounded := classifyRangeLoop(header, loop); kind != "" {
		loop.Kind = kind
		loop.Bounded = bounded
		return
	}

	if isCountedLoop(header, loop) {
		loop.Kind = "counted for loop"
		loop.Bounded = BoundBounded
		return
	}

	if hasLenBoundedExit(header, loop) {
		loop.Kind = "length-bounded loop"
		loop.Bounded = BoundBounded
		return
	}

	if isUnconditionalLoop(header, loop) {
		// Even for {} can be bounded if there's a break/return on all growth paths.
		// We check this per-heuristic rather than here.
		loop.Kind = "infinite loop"
		loop.Bounded = BoundUnbounded
		return
	}

	if v := ifCondValue(header); v != nil && isBoundedIteratorCall(v) {
		loop.Kind = "bounded iterator loop"
		loop.Bounded = BoundBounded
		return
	}

	if isExternalIteratorLoop(header) {
		loop.Kind = "external iterator loop"
		loop.Bounded = BoundUnbounded
		return
	}

	loop.Kind = "conditional loop"
	loop.Bounded = BoundUnknown
}

// classifyRangeLoop detects range loops over collections vs channels.
func classifyRangeLoop(header *ssa.BasicBlock, loop *LoopDesc) (string, Boundedness) {
	for _, instr := range header.Instrs {
		if next, ok := instr.(*ssa.Next); ok {
			if _, isRange := next.Iter.(*ssa.Range); isRange {
				return "range over collection", BoundBounded
			}
		}
	}

	for block := range loop.Body {
		if block == header {
			continue
		}
		for _, instr := range block.Instrs {
			if next, ok := instr.(*ssa.Next); ok {
				if _, isRange := next.Iter.(*ssa.Range); isRange {
					return "range over collection", BoundBounded
				}
			}
		}
	}

	for _, instr := range header.Instrs {
		if recv, ok := instr.(*ssa.UnOp); ok && recv.CommaOk {
			if _, isChan := recv.X.Type().Underlying().(*types.Chan); isChan {
				return "range over channel", BoundUnbounded
			}
		}
	}

	return "", 0
}

// isCountedLoop detects `for i := 0; i < N; i++` patterns.
// In SSA this is a Phi node for the counter and a comparison in the header.
func isCountedLoop(header *ssa.BasicBlock, _ *LoopDesc) bool {
	var hasPhi bool
	for _, instr := range header.Instrs {
		if _, ok := instr.(*ssa.Phi); ok {
			hasPhi = true
			break
		}
	}
	if !hasPhi {
		return false
	}

	if len(header.Succs) != 2 {
		return false
	}
	lastInstr := header.Instrs[len(header.Instrs)-1]
	ifInstr, ok := lastInstr.(*ssa.If)
	if !ok {
		return false
	}

	binOp, ok := ifInstr.Cond.(*ssa.BinOp)
	if !ok {
		return false
	}

	switch binOp.Op.String() {
	case "<", "<=", ">", ">=", "!=":
		return true
	}
	return false
}

// hasLenBoundedExit checks if the loop has an exit condition based on len().
func hasLenBoundedExit(_ *ssa.BasicBlock, loop *LoopDesc) bool {
	for block := range loop.Body {
		lastInstr := block.Instrs[len(block.Instrs)-1]
		ifInstr, ok := lastInstr.(*ssa.If)
		if !ok {
			continue
		}
		if referencesLen(ifInstr.Cond) {
			for _, succ := range block.Succs {
				if !loop.Body.Contains(succ) {
					return true
				}
			}
		}
	}
	return false
}

// referencesLen checks if a value transitively references a call to len().
func referencesLen(v ssa.Value) bool {
	return referencesLenDepth(v, 0)
}

func referencesLenDepth(v ssa.Value, depth int) bool {
	if depth > 5 {
		return false
	}
	switch val := v.(type) {
	case *ssa.Call:
		if builtin, ok := val.Call.Value.(*ssa.Builtin); ok && builtin.Name() == "len" {
			return true
		}
	case *ssa.BinOp:
		return referencesLenDepth(val.X, depth+1) || referencesLenDepth(val.Y, depth+1)
	case *ssa.UnOp:
		return referencesLenDepth(val.X, depth+1)
	case *ssa.Phi:
		for _, edge := range val.Edges {
			if referencesLenDepth(edge, depth+1) {
				return true
			}
		}
	}
	return false
}

// isUnconditionalLoop checks if the loop header has only an unconditional jump (no If).
func isUnconditionalLoop(header *ssa.BasicBlock, loop *LoopDesc) bool {
	lastInstr := header.Instrs[len(header.Instrs)-1]
	if _, ok := lastInstr.(*ssa.Jump); ok {
		return true
	}
	if _, ok := lastInstr.(*ssa.If); ok {
		allInLoop := true
		for _, succ := range header.Succs {
			if !loop.Body.Contains(succ) {
				allInLoop = false
				break
			}
		}
		return allInLoop
	}
	return false
}

// isExternalIteratorLoop detects loops driven by method calls like rows.Next().
func isExternalIteratorLoop(header *ssa.BasicBlock) bool {
	lastInstr := header.Instrs[len(header.Instrs)-1]
	ifInstr, ok := lastInstr.(*ssa.If)
	if !ok {
		return false
	}
	return isMethodCall(ifInstr.Cond)
}

// isMethodCall checks if a value is the result of a method or function call.
func isMethodCall(v ssa.Value) bool {
	switch val := v.(type) {
	case *ssa.Call:
		return true
	case *ssa.Extract:
		if _, ok := val.Tuple.(*ssa.Call); ok {
			return true
		}
	case *ssa.UnOp:
		return isMethodCall(val.X)
	case *ssa.Phi:
		if slices.ContainsFunc(val.Edges, isMethodCall) {
			return true
		}
	}
	return false
}

// InLoop returns the loops that contain the given block in the given function.
func (la *LoopAnalysis) InLoop(fn *ssa.Function, block *ssa.BasicBlock) []*LoopDesc {
	var result []*LoopDesc
	for _, loop := range la.FuncLoops[fn] {
		if loop.Body.Contains(block) {
			result = append(result, loop)
		}
	}
	return result
}

// IsUnbounded returns true if the loop is not provably bounded.
func (loop *LoopDesc) IsUnbounded() bool {
	return loop.Bounded != BoundBounded
}

// HasExitFromBlock checks if there's a conditional exit path from the given
// block that leads outside the loop. Used to check if a break/return guards
// a growth site.
func (loop *LoopDesc) HasExitFromBlock(block *ssa.BasicBlock) bool {
	for visited, queue := newBlockSet(), ([]*ssa.BasicBlock{block}); len(queue) > 0; {
		cur := queue[0]
		queue = queue[1:]
		if visited.Contains(cur) {
			continue
		}
		visited.Add(cur)

		// Don't go past the header (avoid re-entering the loop).
		if cur != block && cur == loop.Header {
			continue
		}

		for _, succ := range cur.Succs {
			if !loop.Body.Contains(succ) {
				return true
			}
			queue = append(queue, succ)
		}
	}
	return false
}
