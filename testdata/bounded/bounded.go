package bounded

// RangeSlice appends inside for-range over a slice - bounded by slice length.
func RangeSlice(items []int) []int {
	result := make([]int, 0, len(items))
	for _, v := range items {
		result = append(result, v*2)
	}
	return result
}

// ClassicCountedLoop appends inside a classic for loop with a constant bound.
func ClassicCountedLoop() []int {
	var s []int
	for i := 0; i < 100; i++ {
		s = append(s, i)
	}
	return s
}

// VariableCountedLoop appends inside a for loop with a variable bound.
func VariableCountedLoop(n int) []int {
	var s []int
	for i := 0; i < n; i++ {
		s = append(s, i)
	}
	return s
}

// RangeMap iterates over a map - bounded by map size.
func RangeMap(m map[string]int) []string {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// LoopWithBreak has an infinite loop but breaks based on len().
func LoopWithBreak() []int {
	var s []int
	for {
		s = append(s, 1)
		if len(s) >= 100 {
			break
		}
	}
	return s
}

// MapInCountedLoop grows a map inside a counted loop.
func MapInCountedLoop(n int) map[int]bool {
	m := make(map[int]bool)
	for i := 0; i < n; i++ {
		m[i] = true
	}
	return m
}

// MapRangeOverSlice iterates over a slice and populates a map.
func MapRangeOverSlice(items []string) map[string]int {
	m := make(map[string]int)
	for _, item := range items {
		m[item]++
	}
	return m
}

// StringConcatBounded concatenates inside a counted loop.
func StringConcatBounded(parts []string) string {
	var s string
	for _, p := range parts {
		s += p
	}
	return s
}

// GoroutineInBoundedLoop spawns goroutines in a bounded range loop.
func GoroutineInBoundedLoop(tasks []func()) {
	for _, task := range tasks {
		go task()
	}
}
