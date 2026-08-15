package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Input          InputConfig          `yaml:"input"`
	Output         OutputConfig         `yaml:"output"`
	Augment        AugmentConfig        `yaml:"augment"`
	Validation     ValidationConfig     `yaml:"validation"`
	Deduplication  DeduplicationConfig  `yaml:"deduplication"`
	Parallel       ParallelConfig       `yaml:"parallel"`
	Models         ModelsConfig         `yaml:"models"`
	Checkpoint     CheckpointConfig     `yaml:"checkpoint"`
}

type InputConfig struct {
	Path      string `yaml:"path"`
	Format    string `yaml:"format"`
	TextCol   string `yaml:"text_col"`
	LabelCol  string `yaml:"label_col"`
	HasHeader bool   `yaml:"has_header"`
}

type OutputConfig struct {
	Path   string `yaml:"path"`
	Format string `yaml:"format"`
}

type AugmentConfig struct {
	NumAugments     int                    `yaml:"num_augments"`
	TargetAugments  int                    `yaml:"target_augments"`
	EnableExactCount  bool                   `yaml:"enable_exact_count"`
	MaxAttempts      int                    `yaml:"max_attempts"`
	StrategyMode    string                 `yaml:"strategy_mode"`
	StrategyChain   []StrategyConfig       `yaml:"strategy_chain"`
	Strategies     []StrategyConfig       `yaml:"strategies"`
	Language       string                 `yaml:"language"`
}

type DeduplicationConfig struct {
	Enable             bool `yaml:"enable"`
	RemoveExact      bool `yaml:"remove_exact"`
	RemovePunctSpace bool `yaml:"remove_punct_space"`
	MinDifference  float64 `yaml:"min_difference"`
}

type StrategyConfig struct {
	Name       string                 `yaml:"name"`
	Weight     float64                `yaml:"weight"`
	Parameters map[string]interface{} `yaml:"parameters"`
}

type ValidationConfig struct {
	EnableSimilarity bool    `yaml:"enable_similarity"`
	SimilarityThreshold float64 `yaml:"similarity_threshold"`
	EnablePerplexity bool    `yaml:"enable_perplexity"`
	MaxPerplexity    float64 `yaml:"max_perplexity"`
	EnableLengthCheck bool   `yaml:"enable_length_check"`
	MaxLengthRatio   float64 `yaml:"max_length_ratio"`
}

type ParallelConfig struct {
	NumWorkers int `yaml:"num_workers"`
}

type ModelsConfig struct {
	SimilarityModel string `yaml:"similarity_model"`
	PerplexityModel string `yaml:"perplexity_model"`
	MLMModel        string `yaml:"mlm_model"`
	Translation     TranslationConfig `yaml:"translation"`
	GPT             GPTConfig         `yaml:"gpt"`
}

type TranslationConfig struct {
	Mode       string `yaml:"mode"`
	APIKey     string `yaml:"api_key"`
	APIURL     string `yaml:"api_url"`
	SourceLang string `yaml:"source_lang"`
	TargetLang string `yaml:"target_lang"`
	LocalModel string `yaml:"local_model"`
}

type GPTConfig struct {
	APIKey     string  `yaml:"api_key"`
	APIURL     string  `yaml:"api_url"`
	Model      string  `yaml:"model"`
	Level      string  `yaml:"level"`
	Temperature float64 `yaml:"temperature"`
}

type CheckpointConfig struct {
	Enable   bool   `yaml:"enable"`
	Path     string `yaml:"path"`
	Interval int    `yaml:"interval"`
}

func DefaultConfig() *Config {
	return &Config{
		Input: InputConfig{
			Path:      "input.txt",
			Format:    "txt",
			TextCol:   "text",
			LabelCol:  "label",
			HasHeader: true,
		},
		Output: OutputConfig{
			Path:   "output.json",
			Format: "json",
		},
		Augment: AugmentConfig{
			NumAugments:     2,
			TargetAugments:  2,
			EnableExactCount: false,
			MaxAttempts:      10,
			StrategyMode:    "random",
			StrategyChain:   []StrategyConfig{},
			Strategies: []StrategyConfig{
				{
					Name:   "synonym_replace",
					Weight: 1.0,
					Parameters: map[string]interface{}{
						"replace_ratio": 0.2,
					},
				},
				{
					Name:   "random_delete",
					Weight: 0.8,
					Parameters: map[string]interface{}{
						"delete_prob": 0.1,
					},
				},
			},
			Language: "auto",
		},
		Validation: ValidationConfig{
			EnableSimilarity:    true,
			SimilarityThreshold: 0.7,
			EnablePerplexity:    false,
			MaxPerplexity:       100.0,
			EnableLengthCheck:   true,
			MaxLengthRatio:      0.3,
		},
		Deduplication: DeduplicationConfig{
			Enable:             true,
			RemoveExact:        true,
			RemovePunctSpace:   true,
			MinDifference:      0.05,
		},
		Parallel: ParallelConfig{
			NumWorkers: 4,
		},
		Models: ModelsConfig{
			SimilarityModel: "paraphrase-multilingual-MiniLM-L12-v2",
			PerplexityModel: "gpt2",
			MLMModel:        "bert-base-multilingual-cased",
			Translation: TranslationConfig{
				Mode:       "api",
				SourceLang: "zh",
				TargetLang: "en",
			},
			GPT: GPTConfig{
				Level:       "medium",
				Temperature: 0.7,
			},
		},
		Checkpoint: CheckpointConfig{
			Enable:   true,
			Path:     "checkpoint.json",
			Interval: 100,
		},
	}
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	cfg := DefaultConfig()
	err = yaml.Unmarshal(data, cfg)
	if err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) Save(path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}
