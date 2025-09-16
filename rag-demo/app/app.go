package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/0x1coder/go-stuff/rag-demo/rag/generator"
	"github.com/0x1coder/go-stuff/rag-demo/rag/retriever"
	"github.com/0x1coder/go-stuff/rag-demo/storage"
	"github.com/firebase/genkit/go/genkit"
)

type Setter func(a *App) error

func WithBind(bind string) Setter {
	return func(a *App) error {
		a.Bind = bind
		return nil
	}
}

func WithRetriever(retriever *retriever.Retriever) Setter {
	return func(a *App) error {
		a.retriever = retriever
		return nil
	}
}

func WithGenerator(generator *generator.Generator) Setter {
	return func(a *App) error {
		a.generator = generator
		return nil
	}
}

func WithStorage(storage *storage.Storage) Setter {
	return func(a *App) error {
		a.storage = storage
		return nil
	}
}

type App struct {
	Bind      string
	server    *http.Server
	retriever *retriever.Retriever
	generator *generator.Generator
	storage   *storage.Storage
}

func New(ss ...Setter) *App {
	a := &App{}

	for _, s := range ss {
		if err := s(a); err != nil {
			panic(fmt.Sprintf("failed to apply setter: %v", err))
		}
	}

	ragFlow := genkit.DefineFlow(
		a.generator.Genkit(),
		"ragQueryFlow",
		func(ctx context.Context, query string) (string, error) {
			relevantDocs, err := a.retriever.Retrieve(ctx, query, 3)
			if err != nil {
				return "", err
			}

			answer, err := a.generator.GenerateAnswer(ctx, query, relevantDocs)
			if err != nil {
				return "", err
			}

			return answer, nil
		},
	)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /upload", a.uploadHandler)
	mux.HandleFunc("POST /query", a.queryHandler)
	mux.HandleFunc("POST /ragQueryFlow", genkit.Handler(ragFlow))

	a.server = &http.Server{
		Addr:         a.Bind,
		Handler:      mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return a
}

func (a *App) Start() error {
	return a.server.ListenAndServe()
}

func (a *App) Shutdown(ctx context.Context) error {
	return a.server.Shutdown(ctx)
}

func (a *App) generateEmbedding(ctx context.Context, text string) ([]float32, error) {
	return a.retriever.GenerateEmbedding(ctx, text)
}
