package recursive

// Node is a simple tree node.
type Node struct {
	Value int
	Left  *Node
	Right *Node
}

// FlattenTree recursively collects all values into a slice via pointer.
// The slice grows with each recursive call - unbounded by tree depth.
func FlattenTree(node *Node, acc *[]int) {
	if node == nil {
		return
	}
	*acc = append(*acc, node.Value)
	FlattenTree(node.Left, acc)
	FlattenTree(node.Right, acc)
}

// CollectKeys recursively collects keys into a map.
func CollectKeys(node *Node, seen map[int]bool) {
	if node == nil {
		return
	}
	seen[node.Value] = true
	CollectKeys(node.Left, seen)
	CollectKeys(node.Right, seen)
}

// SafeRecursion does NOT grow a collection - just computes a value.
// This should NOT trigger the heuristic.
func SafeRecursion(n int) int {
	if n <= 1 {
		return 1
	}
	return n * SafeRecursion(n-1)
}

// GraphNode is a node in a directed graph.
type GraphNode struct {
	ID       int
	Children []*GraphNode
}

// CollectDepsWithVisited recursively collects IDs but uses a visited map.
// This should NOT trigger Warning (bounded by visited guard).
func CollectDepsWithVisited(node *GraphNode, result *[]int, visited map[int]bool) {
	if visited[node.ID] {
		return
	}
	visited[node.ID] = true
	*result = append(*result, node.ID)
	for _, child := range node.Children {
		CollectDepsWithVisited(child, result, visited)
	}
}

// WalkGraphVisited grows a visited map that guards itself.
// The map's growth is bounded by the number of unique nodes.
// This should NOT trigger Warning.
func WalkGraphVisited(node *GraphNode, visited map[int]bool) {
	if visited[node.ID] {
		return
	}
	visited[node.ID] = true
	for _, child := range node.Children {
		WalkGraphVisited(child, visited)
	}
}

// CollectDepsNoVisited recursively collects IDs WITHOUT a visited map.
// This SHOULD trigger Warning (unbounded).
func CollectDepsNoVisited(node *GraphNode, result *[]int) {
	if node == nil {
		return
	}
	*result = append(*result, node.ID)
	for _, child := range node.Children {
		CollectDepsNoVisited(child, result)
	}
}
