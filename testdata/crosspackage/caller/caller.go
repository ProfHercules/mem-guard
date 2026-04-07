package caller

import "github.com/ProfHercules/mem-guard/testdata/crosspackage/grower"

// ProcessChannel calls grower.AddToSlice inside a channel-driven loop.
// This is cross-boundary unbounded growth.
func ProcessChannel(ch <-chan int) []int {
	var results []int
	for v := range ch {
		grower.AddToSlice(&results, v)
	}
	return results
}

// ProcessChannelMap calls grower.AddToMap inside a channel-driven loop.
func ProcessChannelMap(ch <-chan string) map[string]int {
	m := make(map[string]int)
	i := 0
	for k := range ch {
		grower.AddToMap(m, k, i)
		i++
	}
	return m
}

// SafeProcessing calls grower.SafeHelper in a loop - should NOT trigger.
func SafeProcessing(ch <-chan int) int {
	total := 0
	fixed := []int{1, 2, 3}
	for range ch {
		total += grower.SafeHelper(fixed)
	}
	return total
}
