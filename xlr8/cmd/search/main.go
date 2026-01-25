package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"xlr8/internal/core"

	"github.com/weaviate/weaviate-go-client/v4/weaviate"
	"github.com/weaviate/weaviate-go-client/v4/weaviate/graphql"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("Usage: go run cmd/search/main.go \"your search query\"")
		os.Exit(1)
	}
	queryText := strings.Join(os.Args[1:], " ")

	fmt.Printf("🔍 Searching for: '%s'\n", queryText)

	emb := core.NewOllamaEmbedder("http://localhost:11434", "nomic-embed-text")

	// Connect Vector DB
	cfg := weaviate.Config{Host: "localhost:8080", Scheme: "http"}
	client, err := weaviate.NewClient(cfg)
	if err != nil {
		log.Fatal("Weaviate connection failed:", err)
	}

	// Generate Vector for the User Query
	fmt.Print("🧠 Generating embedding... ")
	queryVector, err := emb.Embed(context.Background(), queryText)
	if err != nil {
		log.Fatalf("\nEmbedding failed: %v", err)
	}
	fmt.Println("Done.")

	// Execute Vector Search
	className := "Document"
	fields := []graphql.Field{
		{Name: "content"},
		{Name: "_additional", Fields: []graphql.Field{
			{Name: "certainty"},
			{Name: "distance"},
		}},
	}

	nearVector := client.GraphQL().NearVectorArgBuilder().
		WithVector(queryVector)

	ctx := context.Background()
	result, err := client.GraphQL().Get().
		WithClassName(className).
		WithFields(fields...).
		WithNearVector(nearVector).
		WithLimit(3). // Top 3 closest results
		Do(ctx)

	if err != nil {
		log.Fatal("Query failed:", err)
	}

	if result.Errors != nil {
		log.Fatalf("GraphQLErrors: %v", result.Errors)
	}

	data := result.Data["Get"].(map[string]interface{})
	docs, ok := data["Document"].([]interface{})
	if !ok || len(docs) == 0 {
		fmt.Println("No matches found.")
		return
	}

	fmt.Printf("\nTop Results:\n")
	fmt.Println("--------------------------------------------------")
	for i, d := range docs {
		doc := d.(map[string]interface{})
		content := doc["content"].(string)
		additional := doc["_additional"].(map[string]interface{})
		certainty := additional["certainty"].(float64)

		fmt.Printf("#%d (Score: %.4f): %s\n", i+1, certainty, content)
	}
	fmt.Println("--------------------------------------------------")
}
