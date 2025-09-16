package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

var g Config

type Config struct {
	LogFile         string `yaml:"log_file"`
	LogLevel        string `yaml:"log_level"`
	WeaviateHost    string `yaml:"weaviate_host"`
	WeaviateScheme  string `yaml:"weaviate_scheme"`
	OllamaAddr      string `yaml:"ollama_addr"`
	Bind            string `yaml:"bind"`
	EmbeddingModel  string `yaml:"embedding_model"`
	GenerationModel string `yaml:"generation_model"`
}

func Get() *Config {
	return &g
}

func InitConfig(path string) error {
	bytes, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}
	err = yaml.Unmarshal(bytes, &g)
	if err != nil {
		return fmt.Errorf("failed to parse config file: %w", err)
	}
	return nil
}
