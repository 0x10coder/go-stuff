package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/0x1coder/go-stuff/rag-demo/app"
	"github.com/0x1coder/go-stuff/rag-demo/config"
	"github.com/0x1coder/go-stuff/rag-demo/logger"
	"github.com/0x1coder/go-stuff/rag-demo/rag/generator"
	"github.com/0x1coder/go-stuff/rag-demo/rag/retriever"
	"github.com/0x1coder/go-stuff/rag-demo/storage"
	"github.com/firebase/genkit/go/genkit"
	ollamaPlugin "github.com/firebase/genkit/go/plugins/ollama"
	"github.com/spf13/cobra"
)

var (
	cfgFile string
)

var rootCmd = &cobra.Command{
	Use:   "rag-demo",
	Short: "RAG演示应用程序",
	Long:  `RAG演示应用程序。`,
	Run: func(cmd *cobra.Command, args []string) {
		startServer()
	},
}

func init() {
	cobra.OnInitialize(initPrerequisites)
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "配置文件 (默认是 ./config.yaml)")
	rootCmd.AddCommand(serveCmd)
}

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "启动RAG服务器",
	Long:  "启动RAG服务器",
	Run: func(cmd *cobra.Command, args []string) {
		startServer()
	},
}

func initPrerequisites() {
	if cfgFile != "" {
		err := config.InitConfig(cfgFile)
		if err != nil {
			panic(fmt.Sprintf("cant load config: %v", err))
		}
	}
	rl := logger.SetUpRotatingLogger(config.Get().LogFile, config.Get().LogLevel)
	slog.SetDefault(rl)
}

func startServer() {
	ctx := context.Background()

	store, err := storage.New(config.Get())
	if err != nil {
		slog.Error("init storage failed", slog.String("error", err.Error()))
		return
	}

	err = store.CreateSchema(ctx)
	if err != nil {
		slog.Error("create schema failed", slog.String("error", err.Error()))
	}

	ollama := &ollamaPlugin.Ollama{ServerAddress: config.Get().OllamaAddr}
	g := genkit.Init(ctx, genkit.WithPlugins(ollama))

	re := retriever.New(
		retriever.WithContext(ctx),
		retriever.WithStorage(store),
		retriever.WithOllamaAddr(config.Get().OllamaAddr),
		retriever.WithEmbeddingName(config.Get().EmbeddingModel),
		retriever.WithGenkit(g),
		retriever.WithOllama(ollama),
	)
	gen := generator.New(
		generator.WithOllamaAddr(config.Get().OllamaAddr),
		generator.WithContext(ctx),
		generator.WithGenerationModelName(config.Get().GenerationModel),
		generator.WithGenkit(g),
		generator.WithOllama(ollama),
	)

	appInst := app.New(
		app.WithBind(config.Get().Bind),
		app.WithRetriever(re),
		app.WithGenerator(gen),
		app.WithStorage(store))

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		slog.Info("launching server", "addr", config.Get().Bind)
		err := appInst.Start()
		if err != nil && errors.Is(err, http.ErrServerClosed) {
			slog.Info("fail to launch", "error", err.Error())
		}
	}()

	<-stop

	slog.Info("shutting down server")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := appInst.Shutdown(shutdownCtx); err != nil {
		slog.Error("server shutdown failed", slog.String("error", err.Error()))
		return
	}

	slog.Info("server exited properly")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Failed to exec cmd: %v\n", err)
		os.Exit(1)
	}
}
