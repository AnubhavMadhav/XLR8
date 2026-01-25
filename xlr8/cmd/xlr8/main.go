package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"xlr8/internal/core"
	"xlr8/internal/pipeline"
	"xlr8/internal/ui"

	tea "github.com/charmbracelet/bubbletea"
	"golang.org/x/time/rate"
)

// A diverse dataset for semantic separation
var dataset = []string{
	// Tech & Golang
	"Golang is an open source programming language that makes it easy to build simple, reliable, and efficient software.",
	"Concurrency in Go is modeled after CSP (Communicating Sequential Processes).",
	"Rust is a systems programming language that runs blazingly fast, prevents segfaults, and guarantees thread safety.",
	"Kubernetes is an open-source system for automating deployment, scaling, and management of containerized applications.",

	// Nature & Animals
	"The peregrine falcon is the fastest bird in the world, capable of diving at speeds over 240 mph.",
	"Blue whales are the largest animals ever known to have lived on Earth.",
	"Photosynthesis is the process by which green plants and some other organisms use sunlight to synthesize foods.",
	"Honeybees communicate with one another by dancing.",

	// Food
	"Sushi is a traditional Japanese dish of prepared vinegared rice, usually with some sugar and salt.",
	"Pizza is a savory dish of Italian origin consisting of a usually round, flattened base of leavened wheat-based dough.",
	"Dark chocolate is loaded with nutrients that can positively affect your health.",

	// Space
	"The Moon is Earth's only proper natural satellite.",
	"Mars is often called the 'Red Planet' because of the reddish iron oxide prevalent on its surface.",
	"A black hole is a region of spacetime where gravity is so strong that nothing—no particles or even electromagnetic radiation such as light—can escape from it.",

	// History
	"The Great Wall of China is a series of fortifications that were built across the historical northern borders of ancient Chinese states.",
	"The Industrial Revolution was the transition to new manufacturing processes in Great Britain, continental Europe, and the United States.",

	// Random
	"The quick brown fox jumps over the lazy dog.",
	"To be, or not to be, that is the question.",
	"All happy families are alike; each unhappy family is unhappy in its own way.",
	"It was the best of times, it was the worst of times.",
}

func main() {
	// Setup Ollama, Weaviate and Context
	emb := core.NewOllamaEmbedder("http://localhost:11434", "nomic-embed-text")

	store, err := core.NewWeaviateStore("localhost:8080")
	if err != nil {
		log.Fatal("Failed to connect to Weaviate:", err)
	}

	ctx := context.Background()
	if err := store.EnsureSchema(ctx); err != nil {
		log.Fatalf("Schema check failed: %v", err)
	}

	// Configuration
	jobCount := len(dataset)

	workerCfg := pipeline.Config{
		WorkerCount: 5,
		RateLimit:   rate.Limit(10.0),
		BufferSize:  jobCount,
	}

	batchCfg := pipeline.BatchConfig{
		BatchSize:     5,
		FlushInterval: 1 * time.Second,
	}

	// Initialize Pipeline
	orch := pipeline.NewOrchestrator(workerCfg, emb, store)
	processedDocsCh := orch.Start()

	batcher := pipeline.NewBatchProcessor(store, processedDocsCh, batchCfg)
	uiCh := batcher.Start(ctx)

	// Start Producer
	go func() {
		for i, text := range dataset {
			orch.SubmitJob(core.Document{
				ID:      i,
				Content: text,
			})
		}
		// TODO: Signal the Orchestrator here that we are done producing.
	}()

	// Run UI
	model := ui.NewModel(uiCh, jobCount)
	p := tea.NewProgram(model)

	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %v", err)
		os.Exit(1)
	}

	fmt.Println("\n✅ Ingestion Complete. Ready for search!")
}
