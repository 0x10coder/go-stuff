package retriever

import (
	"context"
	"fmt"

	"github.com/0x1coder/go-stuff/rag-demo/storage"
	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	ollamaPlugin "github.com/firebase/genkit/go/plugins/ollama"
)

type Setter func(r *Retriever) error

func WithStorage(storage *storage.Storage) Setter {
	return func(r *Retriever) error {
		r.storage = storage
		return nil
	}
}

func WithContext(ctx context.Context) Setter {
	return func(r *Retriever) error {
		r.ctx = ctx
		return nil
	}
}

func WithOllamaAddr(addr string) Setter {
	return func(r *Retriever) error {
		r.OllamaAddr = addr
		return nil
	}
}

func WithEmbeddingName(embeddingModelName string) Setter {
	return func(r *Retriever) error {
		r.embeddingModelName = embeddingModelName
		return nil
	}
}

func WithGenkit(g *genkit.Genkit) Setter {
	return func(r *Retriever) error {
		r.genkit = g
		return nil
	}
}

func WithOllama(ollama *ollamaPlugin.Ollama) Setter {
	return func(r *Retriever) error {
		r.ollama = ollama
		return nil
	}
}

type Retriever struct {
	ctx                context.Context
	OllamaAddr         string
	storage            *storage.Storage
	embeddingModelName string
	embedModel         ai.Model
	embedder           ai.Embedder
	genkit             *genkit.Genkit
	ollama             *ollamaPlugin.Ollama
}

func New(ss ...Setter) *Retriever {
	var re Retriever
	for _, s := range ss {
		if err := s(&re); err != nil {
			panic(fmt.Sprintf("failed to apply setter: %v", err))
		}
	}
	re.embedModel = re.ollama.DefineModel(re.genkit, ollamaPlugin.ModelDefinition{Name: re.embeddingModelName}, nil)
	re.embedder = re.ollama.DefineEmbedder(re.genkit, re.OllamaAddr, re.embeddingModelName, nil)
	return &re
}

func (r *Retriever) Retrieve(ctx context.Context, query string, limit int) ([]string, error) {
	queryEmbedding, err := r.GenerateEmbedding(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to generate query embedding: %w", err)
	}

	relevantDocs, err := r.storage.SearchDocuments(ctx, queryEmbedding, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to search documents: %w", err)
	}

	var contents []string
	for _, doc := range relevantDocs {
		contents = append(contents, doc.Content)
	}

	return contents, nil
}

func (r *Retriever) GenerateEmbedding(ctx context.Context, text string) ([]float32, error) {
	result, err := genkit.Embed(ctx, r.genkit,
		ai.WithEmbedder(r.embedder),
		ai.WithTextDocs(text),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to generate embedding: %w", err)
	}

	if len(result.Embeddings) != 1 {
		return nil, fmt.Errorf("expected one embedding, got %d", len(result.Embeddings))
	}

	return result.Embeddings[0].Embedding, nil
}
