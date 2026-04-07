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
