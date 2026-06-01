package config

import (
	"os"
	"gopkg.in/yaml.v3"
)

type Limits struct {
	WallTimeS    int `yaml:"wall_time_s"`
	MemoryKb     int `yaml:"memory_kb"`
	MaxProcesses int `yaml:"max_processes"`
}

type RunConfig struct {
	Cmd    string   `yaml:"cmd"`
	Args   []string `yaml:"args"`
	Limits Limits   `yaml:"limits"`
}

type LanguageConfig struct {
	ID             string    `yaml:"id"`
	Name           string    `yaml:"name"`
	SourceFilename string    `yaml:"source_filename"`
	Run            RunConfig `yaml:"run"`
}

type Config struct {
	Languages []LanguageConfig `yaml:"languages"`
}

func LoadConfig(path string) (*Config, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(file, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}