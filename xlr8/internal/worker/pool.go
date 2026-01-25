package worker

import (
	"context"
	"sync"

	"xlr8/internal/core"

	"golang.org/x/time/rate"
)

// Worker is a stateless executor that processes jobs from a channel.
type Worker struct {
	ID       int
	Limiter  *rate.Limiter
	Embedder core.Embedder
}

// New creates a worker instance.
func New(id int, limiter *rate.Limiter, embedder core.Embedder) *Worker {
	return &Worker{
		ID:       id,
		Limiter:  limiter,
		Embedder: embedder,
	}
}

// Start runs the worker loop. It consumes from jobsCh and produces to resultsCh.
// It handles the Rate Limiter and Context cancellation.
func (w *Worker) Start(ctx context.Context, wg *sync.WaitGroup, jobsCh <-chan core.Document, resultsCh chan<- core.Document) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			return // Graceful shutdown

		case doc, ok := <-jobsCh:
			if !ok {
				return // Channel drained
			}

			// Wait for Rate Limiter Token
			if err := w.Limiter.Wait(ctx); err != nil {
				return
			}

			// Execute Business Logic (Embed)
			vec, err := w.Embedder.Embed(ctx, doc.Content)
			if err != nil {
				doc.Error = err
			} else {
				doc.Vector = vec
			}

			// Send Result
			select {
			case resultsCh <- doc:
			case <-ctx.Done():
				return
			}
		}
	}
}
