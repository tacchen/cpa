package worker

import (
	"context"
	"log"
	"sync"
	"time"
)

// TaskHandler is a function type for processing tasks
type TaskHandler func(ctx context.Context, newsID uint) error

// AnalysisTaskQueue is a buffered channel for news IDs to be analyzed
var AnalysisTaskQueue chan uint
var wg sync.WaitGroup

// InitWorkerPool initializes the task queue and starts worker goroutines
func InitWorkerPool(bufferSize int, numWorkers int, handler TaskHandler) {
	AnalysisTaskQueue = make(chan uint, bufferSize)

	log.Printf("Initializing worker pool with %d workers and buffer size %d", numWorkers, bufferSize)

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go worker(i, handler)
	}
}

// worker is the consumer function that processes tasks from the queue
func worker(id int, handler TaskHandler) {
	defer wg.Done()
	log.Printf("Worker %d started", id)

	for newsID := range AnalysisTaskQueue {
		log.Printf("Worker %d processing news ID: %d", id, newsID)

		// Create a context with timeout for each analysis task
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)

		err := handler(ctx, newsID)
		if err != nil {
			log.Printf("Worker %d failed to analyze news %d: %v", id, newsID, err)
		} else {
			log.Printf("Worker %d successfully analyzed news %d", id, newsID)
		}

		cancel()
	}

	log.Printf("Worker %d stopped", id)
}

// SubmitAnalysisTask submits a news ID to the analysis queue
// Returns true if submitted, false if queue is full
func SubmitAnalysisTask(newsID uint) bool {
	select {
	case AnalysisTaskQueue <- newsID:
		return true
	default:
		log.Printf("Analysis queue is full. Dropping task for news ID: %d", newsID)
		return false
	}
}

// ShutdownWorkerPool closes the queue and waits for workers to finish
func ShutdownWorkerPool() {
	if AnalysisTaskQueue != nil {
		close(AnalysisTaskQueue)
	}
	wg.Wait()
	log.Println("Worker pool shutdown complete")
}
