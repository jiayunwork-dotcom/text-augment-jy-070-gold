package augment

import (
	"github.com/text-augment/augment/pkg/config"
	"github.com/text-augment/augment/pkg/pipeline"
	"github.com/text-augment/augment/pkg/strategies"
	"github.com/text-augment/augment/pkg/validator"
)

type TextAugmenter struct {
	config    *config.Config
	validator *validator.Validator
	tfidf     *strategies.TFIDFCalculator
}

func NewTextAugmenter(cfg *config.Config) *TextAugmenter {
	if cfg == nil {
		cfg = config.DefaultConfig()
	}
	
	return &TextAugmenter{
		config:    cfg,
		validator: validator.NewValidator(&cfg.Validation),
		tfidf:     strategies.NewTFIDFCalculator(),
	}
}

func (ta *TextAugmenter) AugmentText(text string) ([]string, error) {
	results := []string{}
	
	for i := 0; i < ta.config.Augment.NumAugments; i++ {
		for _, stratCfg := range ta.config.Augment.Strategies {
			strat, ok := strategies.GetStrategy(stratCfg.Name, ta.tfidf)
			if !ok {
				continue
			}
			strat.SetParams(stratCfg.Parameters)
			
			augmented, err := strat.Augment(text, ta.config.Augment.Language)
			if err != nil {
				continue
			}
			
			validation := ta.validator.Validate(text, augmented)
			if validation.Valid {
				results = append(results, augmented)
			}
		}
	}
	
	return results, nil
}

func (ta *TextAugmenter) AugmentTexts(texts []string) (map[string][]string, error) {
	ta.tfidf.AddDocuments(texts)
	
	results := make(map[string][]string)
	for _, text := range texts {
		augmented, err := ta.AugmentText(text)
		if err != nil {
			continue
		}
		results[text] = augmented
	}
	
	return results, nil
}

func (ta *TextAugmenter) RunPipeline() (*pipeline.Stats, error) {
	p := pipeline.NewAugmentPipeline(ta.config)
	return p.Run()
}
