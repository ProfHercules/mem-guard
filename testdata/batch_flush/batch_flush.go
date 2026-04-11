package batch_flush

// BatchFlushAppend accumulates into a batch and flushes when full using re-slice.
// This should NOT trigger AppendInLoop.
func BatchFlushAppend(ch <-chan int, batchSize int) {
	var batch []int
	for item := range ch {
		batch = append(batch, item)
		if len(batch) >= batchSize {
			processBatch(batch)
			batch = batch[:0]
		}
	}
}

// BatchFlushMake is the same pattern but uses make() to reset.
func BatchFlushMake(ch <-chan int, batchSize int) {
	var batch []int
	for item := range ch {
		batch = append(batch, item)
		if len(batch) >= batchSize {
			processBatch(batch)
			batch = make([]int, 0, batchSize)
		}
	}
}

// BatchFlushNil is the same pattern but uses nil to reset.
func BatchFlushNil(ch <-chan int, batchSize int) {
	var batch []int
	for item := range ch {
		batch = append(batch, item)
		if len(batch) >= batchSize {
			processBatch(batch)
			batch = nil
		}
	}
}

func processBatch(batch []int) { _ = batch }
