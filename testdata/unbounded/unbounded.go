package unbounded

// InfiniteAppend is the textbook unbounded growth case.
func InfiniteAppend() []int {
	var s []int
	i := 0
	for {
		s = append(s, i)
		i++
	}
	return s
}

// ChannelCollect drains a channel into a slice - unbounded because the
// channel can deliver unlimited values.
func ChannelCollect(ch <-chan int) []int {
	var result []int
	for v := range ch {
		result = append(result, v)
	}
	return result
}

// IteratorAppend simulates a database-style rows.Next() loop.
type Rows struct {
	data []int
	idx  int
}

func (r *Rows) Next() bool {
	r.idx++
	return r.idx <= len(r.data)
}

func (r *Rows) Value() int {
	return r.data[r.idx-1]
}

func IteratorAppend(rows *Rows) []int {
	var results []int
	for rows.Next() {
		results = append(results, rows.Value())
	}
	return results
}

// ConditionalLoopAppend uses a condition that can't be statically proven to terminate.
func ConditionalLoopAppend(done func() bool) []int {
	var items []int
	for !done() {
		items = append(items, 1)
	}
	return items
}

// MapInInfiniteLoop grows a map in a for{} loop.
func MapInInfiniteLoop() map[int]bool {
	m := make(map[int]bool)
	i := 0
	for {
		m[i] = true
		i++
	}
	return m
}

// MapFromChannel grows a map from channel values.
func MapFromChannel(ch <-chan string) map[string]int {
	m := make(map[string]int)
	for k := range ch {
		m[k]++
	}
	return m
}

// StringConcatLoop concatenates strings in an infinite loop.
func StringConcatLoop() string {
	s := ""
	for {
		s = s + "x"
	}
	return s
}

// StringConcatFromChannel concatenates strings from a channel.
func StringConcatFromChannel(ch <-chan string) string {
	var s string
	for part := range ch {
		s += part
	}
	return s
}

// GoroutineInInfiniteLoop spawns goroutines in a for{} loop.
func GoroutineInInfiniteLoop(work func()) {
	for {
		go work()
	}
}

// GoroutineFromChannel spawns goroutines driven by channel values.
func GoroutineFromChannel(ch <-chan func()) {
	for task := range ch {
		go task()
	}
}
