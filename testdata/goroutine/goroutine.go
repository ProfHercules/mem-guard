package goroutine

import "sync"

// SpawnFromChannel spawns a goroutine for each channel value.
func SpawnFromChannel(ch <-chan func()) {
	for task := range ch {
		go task()
	}
}

// InfiniteSpawn spawns goroutines in an infinite loop.
func InfiniteSpawn(work func()) {
	for {
		go work()
	}
}

// BoundedSpawn spawns goroutines in a counted loop - should NOT trigger.
func BoundedSpawn(n int, work func()) {
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			work()
		}()
	}
	wg.Wait()
}
