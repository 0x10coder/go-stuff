package generator

import (
	"context"
	"fmt"
	"strings"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	ollamaPlugin "github.com/firebase/genkit/go/plugins/ollama"
)

type Generator struct {
	ctx                 context.Context
	OllamaAddr          string
	generationModelName string
	model               ai.Model
	genkit              *genkit.Genkit
	ollama              *ollamaPlugin.Ollama
}

type Setter func(g *Generator) error

func WithOllamaAddr(addr string) Setter {
	return func(g *Generator) error {
		g.OllamaAddr = addr
		return nil
	}
}

func WithContext(ctx context.Context) Setter {
	return func(g *Generator) error {
		g.ctx = ctx
		return nil
	}
}

func WithGenerationModelName(name string) Setter {
	return func(g *Generator) error {
		g.generationModelName = name
		return nil
	}
}

func WithGenkit(gen *genkit.Genkit) Setter {
	return func(g *Generator) error {
		g.genkit = gen
		return nil
	}
}

func WithOllama(ollama *ollamaPlugin.Ollama) Setter {
	return func(g *Generator) error {
		g.ollama = ollama
		return nil
	}
}

func New(ss ...Setter) *Generator {
	var gen Generator

	for _, s := range ss {
		if err := s(&gen); err != nil {
			panic(fmt.Sprintf("failed to apply setter: %v", err))
		}
	}

	gen.model = gen.ollama.DefineModel(gen.genkit, ollamaPlugin.ModelDefinition{Name: gen.generationModelName}, nil)

	return &gen
}

func (g *Generator) GenerateAnswer(ctx context.Context, query string, contextDocs []string) (string, error) {
	prompt := g.buildPrompt(query, contextDocs)
	resp, err := genkit.Generate(ctx, g.genkit,
		ai.WithModel(g.model),
		ai.WithConfig(&ai.GenerationCommonConfig{Temperature: 1}),
		ai.WithPrompt(prompt),
	)
	if err != nil {
		return "", fmt.Errorf("failed to generate answer: %w", err)
	}
	return resp.Text(), nil
}

func (g *Generator) buildPrompt(query string, contextDocs []string) string {
	contextText := strings.Join(contextDocs, "\n\n")

	return fmt.Sprintf(`基于以下提供的上下文信息，请回答用户的问题。

上下文信息：
%s

用户问题：%s

请根据上下文信息提供准确、简洁的回答。如果上下文信息中没有足够的信息来回答问题，请直接说"根据提供的信息，我无法回答这个问题。"不要编造信息。

回答：`, contextText, query)
}

func (g *Generator) Genkit() *genkit.Genkit {
	return g.genkit
}
