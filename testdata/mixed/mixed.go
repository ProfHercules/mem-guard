package mixed

// SelectLoop collects from multiple channels via select in an infinite loop.
func SelectLoop(ch1 <-chan int, ch2 <-chan string, done <-chan struct{}) ([]int, []string) {
	var ints []int
	var strs []string
	for {
		select {
		case v := <-ch1:
			ints = append(ints, v)
		case s := <-ch2:
			strs = append(strs, s)
		case <-done:
			return ints, strs
		}
	}
}

// NestedLoopGrowth has an unbounded outer loop with a bounded inner loop that grows.
func NestedLoopGrowth(ch <-chan []int) []int {
	var all []int
	for batch := range ch {
		// Inner loop is bounded (range over batch), but outer is unbounded.
		for _, v := range batch {
			all = append(all, v)
		}
	}
	return all
}

// ClosureGrowth captures a slice and grows it inside an unbounded loop via closure.
func ClosureGrowth(ch <-chan int) []int {
	var data []int
	adder := func(v int) {
		data = append(data, v)
	}
	for v := range ch {
		adder(v)
	}
	return data
}

// MultipleGrowthSites has multiple growth operations in the same loop.
func MultipleGrowthSites(ch <-chan int) ([]int, map[int]bool) {
	var slice []int
	m := make(map[int]bool)
	for v := range ch {
		slice = append(slice, v)
		m[v] = true
	}
	return slice, m
}

// ConditionalGrowthInLoop only appends sometimes - still unbounded.
func ConditionalGrowthInLoop(ch <-chan int) []int {
	var evens []int
	for v := range ch {
		if v%2 == 0 {
			evens = append(evens, v)
		}
	}
	return evens
}
