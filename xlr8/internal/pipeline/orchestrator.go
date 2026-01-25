package pipeline

import (
	"context"
	"sync"

	"xlr8/internal/core"
	"xlr8/internal/worker"

	"golang.org/x/time/rate"
)

type Config struct {
	WorkerCount int
	RateLimit   rate.Limit
	BufferSize  int
}

type Orchestrator struct {
	cfg      Config
	embedder core.Embedder
	store    core.VectorStore

	jobsCh    chan core.Document
	resultsCh chan core.Document

	wg      sync.WaitGroup
	limiter *rate.Limiter
	ctx     context.Context
	cancel  context.CancelFunc
}

func NewOrchestrator(cfg Config, emb core.Embedder, store core.VectorStore) *Orchestrator {
	ctx, cancel := context.WithCancel(context.Background())

	return &Orchestrator{
		cfg:       cfg,
		embedder:  emb,
		store:     store,
		jobsCh:    make(chan core.Document, cfg.BufferSize),
		resultsCh: make(chan core.Document, cfg.BufferSize),
		limiter:   rate.NewLimiter(cfg.RateLimit, 1),
		ctx:       ctx,
		cancel:    cancel,
	}
}

func (o *Orchestrator) Start() <-chan core.Document {
	for i := 0; i < o.cfg.WorkerCount; i++ {
		o.wg.Add(1)

		w := worker.New(i, o.limiter, o.embedder)

		// Run the worker in a goroutine
		go w.Start(o.ctx, &o.wg, o.jobsCh, o.resultsCh)
	}

	// Background routine to close results channel when all workers are done
	go func() {
		o.wg.Wait()
		close(o.resultsCh)
	}()

	return o.resultsCh
}

func (o *Orchestrator) SubmitJob(doc core.Document) {
	select {
	case o.jobsCh <- doc:
	case <-o.ctx.Done():
	}
}
