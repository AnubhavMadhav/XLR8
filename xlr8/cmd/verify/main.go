package main

import (
	"context"
	"fmt"
	"log"

	"github.com/weaviate/weaviate-go-client/v4/weaviate"
	"github.com/weaviate/weaviate-go-client/v4/weaviate/graphql"
)

// Validation/Verification Script

func main() {
	// Connect
	cfg := weaviate.Config{
		Host:   "localhost:8080",
		Scheme: "http",
	}
	client, err := weaviate.NewClient(cfg)
	if err != nil {
		log.Fatal(err)
	}

	// Query: Get Count and 1 Sample Vector
	className := "Document"
	fields := []graphql.Field{
		{Name: "content"},
		{Name: "_additional", Fields: []graphql.Field{
			{Name: "vector"},
		}},
	}

	// Fetch 1 document to inspect
	result, err := client.GraphQL().Get().
		WithClassName(className).
		WithFields(fields...).
		WithLimit(1).
		Do(context.Background())

	if err != nil {
		log.Fatal(err)
	}

	// Parse & Verify
	if result.Errors != nil {
		log.Fatalf("GraphQLErrors: %v", result.Errors)
	}

	data := result.Data["Get"].(map[string]interface{})
	docs := data["Document"].([]interface{})

	if len(docs) == 0 {
		fmt.Println("Verification Failed: No documents found in Weaviate.")
		return
	}

	// Inspect the first document
	firstDoc := docs[0].(map[string]interface{})
	content := firstDoc["content"].(string)
	additional := firstDoc["_additional"].(map[string]interface{})
	vector := additional["vector"].([]interface{})

	fmt.Println("Verification Success!")
	fmt.Printf("--------------------------------------------------\n")
	fmt.Printf("Sample Doc:   %s\n", content)
	fmt.Printf("Vector Len:   %d dimensions\n", len(vector))
	fmt.Printf("Vector Data:  [%f, %f, ...]\n", vector[0], vector[1])
	fmt.Printf("--------------------------------------------------\n")

	// TODO: Check total count (requires Aggregate query)
}
