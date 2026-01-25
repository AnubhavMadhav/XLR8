package core

import (
	"context"
	"fmt"

	"github.com/weaviate/weaviate-go-client/v4/weaviate"
	"github.com/weaviate/weaviate/entities/models"
)

type WeaviateStore struct {
	client *weaviate.Client
}

func NewWeaviateStore(host string) (*WeaviateStore, error) {
	cfg := weaviate.Config{
		Host:   host,
		Scheme: "http",
	}
	client, err := weaviate.NewClient(cfg)
	if err != nil {
		return nil, err
	}
	return &WeaviateStore{client: client}, nil
}

// EnsureSchema creates the class if it doesn't exist
func (w *WeaviateStore) EnsureSchema(ctx context.Context) error {
	className := "Document"
	exists, err := w.client.Schema().ClassExistenceChecker().WithClassName(className).Do(ctx)
	if err != nil {
		return err
	}

	if !exists {
		class := &models.Class{
			Class:       className,
			Vectorizer:  "none", // We provide our own vectors!
			Description: "Documents ingested by XLR8",
			Properties: []*models.Property{
				{
					Name:     "content",
					DataType: []string{"text"},
				},
			},
		}
		return w.client.Schema().ClassCreator().WithClass(class).Do(ctx)
	}
	return nil
}

func (w *WeaviateStore) Store(ctx context.Context, docs []Document) error {
	// Convert our domain docs to Weaviate objects
	objects := make([]*models.Object, len(docs))
	for i, doc := range docs {
		objects[i] = &models.Object{
			Class: "Document",
			Properties: map[string]interface{}{
				"content": doc.Content,
				"raw_id":  doc.ID,
			},
			Vector: doc.Vector,
		}
	}

	batcher := w.client.Batch().ObjectsBatcher()
	for _, obj := range objects {
		batcher.WithObjects(obj)
	}

	// Flush to DB
	resp, err := batcher.Do(ctx)
	if err != nil {
		return fmt.Errorf("batch insert failed: %w", err)
	}

	// Check for individual error inside the batch response
	for _, res := range resp {
		if res.Result.Errors != nil {
			return fmt.Errorf("weaviate error for obj: %v", res.Result.Errors)
		}
	}

	return nil
}
