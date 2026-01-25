package pipeline

import (
	"context"
	"log"
	"time"

	"xlr8/internal/core"
)

// BatchConfig controls the buffering behavior
type BatchConfig struct {
	BatchSize     int
	FlushInterval time.Duration
}

// BatchProcessor sits between the workers and the UI
type BatchProcessor struct {
	store    core.VectorStore
	inputCh  <-chan core.Document // From Workers
	outputCh chan int             // To UI (Sends only 'int' count of processed docs)
	cfg      BatchConfig
}

func NewBatchProcessor(store core.VectorStore, input <-chan core.Document, cfg BatchConfig) *BatchProcessor {
	return &BatchProcessor{
		store:    store,
		inputCh:  input,
		outputCh: make(chan int, 100),
		cfg:      cfg,
	}
}

// Start runs the batching loop in a background goroutine
func (b *BatchProcessor) Start(ctx context.Context) <-chan int {
	go func() {
		defer close(b.outputCh)

		buffer := make([]core.Document, 0, b.cfg.BatchSize)
		ticker := time.NewTicker(b.cfg.FlushInterval)
		defer ticker.Stop()

		flush := func() {
			if len(buffer) == 0 {
				return
			}
			// Write to Weaviate
			if err := b.store.Store(ctx, buffer); err != nil {
				log.Printf("Batch write error: %v", err)
				// TODO: We can also retry or send to a Dead Letter Queue
			} else {
				// Notify UI of success
				select {
				case b.outputCh <- len(buffer):
				case <-ctx.Done():
				}
			}
			// Reset buffer
			buffer = buffer[:0]
		}

		for {
			select {
			case doc, ok := <-b.inputCh:
				if !ok {
					// Channel closed by Orchestrator -> Flush remaining & Exit
					flush()
					return
				}
				buffer = append(buffer, doc)
				if len(buffer) >= b.cfg.BatchSize {
					flush()
				}

			case <-ticker.C:
				// Flush in every 'n' seconds (FlushInterval in our case is 1 second)
				flush()

			case <-ctx.Done():
				// Context cancelled -> Last flush
				flush()
				return
			}
		}
	}()
	return b.outputCh
}
