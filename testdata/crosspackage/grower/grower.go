package grower

// AddToSlice appends a value to a caller-owned slice via pointer.
func AddToSlice(s *[]int, v int) {
	*s = append(*s, v)
}

// AddToMap inserts a key-value pair into a caller-owned map.
func AddToMap(m map[string]int, key string, val int) {
	m[key] = val
}

// SafeHelper reads from the slice but does not grow it.
func SafeHelper(s []int) int {
	sum := 0
	for _, v := range s {
		sum += v
	}
	return sum
}
