package storage

import (
	"context"
	"fmt"

	"github.com/0x1coder/go-stuff/rag-demo/config"
	"github.com/weaviate/weaviate-go-client/v5/weaviate"
	"github.com/weaviate/weaviate-go-client/v5/weaviate/graphql"
	"github.com/weaviate/weaviate/entities/models"
)

type Document struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Content string `json:"content"`
}

type Storage struct {
	client *weaviate.Client
	config *config.Config
}

func New(cfg *config.Config) (*Storage, error) {
	clientConfig := weaviate.Config{
		Host:   cfg.WeaviateHost,
		Scheme: cfg.WeaviateScheme,
	}

	client, err := weaviate.NewClient(clientConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create weaviate client: %w", err)
	}

	if _, err := client.Misc().MetaGetter().Do(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to connect to weaviate: %w", err)
	}

	return &Storage{
		client: client,
		config: cfg,
	}, nil
}

func (s *Storage) StoreDocument(ctx context.Context, doc Document, vector []float32) error {
	data := map[string]interface{}{
		"name":    doc.Name,
		"content": doc.Content,
	}

	_, err := s.client.Data().Creator().
		WithClassName("Document").
		WithProperties(data).
		WithID(doc.ID).
		WithVector(vector).
		Do(ctx)

	if err != nil {
		return fmt.Errorf("failed to store document: %w", err)
	}

	return nil
}

func (s *Storage) SearchDocuments(ctx context.Context, queryEmbedding []float32, limit int) ([]Document, error) {
	nearVector := s.client.GraphQL().NearVectorArgBuilder().
		WithVector(queryEmbedding)

	fields := []graphql.Field{
		{Name: "name"},
		{Name: "content"},
		{Name: "_additional { distance }"},
	}

	result, err := s.client.GraphQL().Get().
		WithClassName("Document").
		WithFields(fields...).
		WithNearVector(nearVector).
		WithLimit(limit).
		Do(ctx)

	if err != nil {
		return nil, fmt.Errorf("failed to search documents: %w", err)
	}

	var documents []Document
	if result != nil && result.Data != nil {
		if get, ok := result.Data["Get"].(map[string]interface{}); ok {
			if docs, ok := get["Document"].([]interface{}); ok {
				for _, doc := range docs {
					if docMap, ok := doc.(map[string]interface{}); ok {
						document := Document{
							Name:    docMap["name"].(string),
							Content: docMap["content"].(string),
						}
						documents = append(documents, document)
					}
				}
			}
		}
	}

	return documents, nil
}

func (s *Storage) CreateSchema(ctx context.Context) error {
	class := &models.Class{
		Class:       "Document",
		Description: "A document for RAG applications",
		Properties: []*models.Property{
			{
				Name:        "name",
				DataType:    []string{"string"},
				Description: "Document name",
			},
			{
				Name:        "content",
				DataType:    []string{"text"},
				Description: "Document content",
			},
		},
		Vectorizer: "none", // 使用外部向量化
	}

	err := s.client.Schema().ClassCreator().
		WithClass(class).
		Do(ctx)

	if err != nil {
		return fmt.Errorf("failed to create schema: %w", err)
	}

	return nil
}

func (s *Storage) HealthCheck(ctx context.Context) error {
	_, err := s.client.Misc().MetaGetter().Do(ctx)
	return err
}
