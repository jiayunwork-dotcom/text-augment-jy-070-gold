package validator

import (
	"math"
	"strings"

	"github.com/text-augment/augment/pkg/config"
	"github.com/text-augment/augment/pkg/tokenizer"
)

type Validator struct {
	config    *config.ValidationConfig
	tokenizer tokenizer.Tokenizer
}

type ValidationResult struct {
	Valid      bool
	Similarity float64
	Perplexity float64
	LengthOK   bool
	Reasons    []string
}

func NewValidator(cfg *config.ValidationConfig) *Validator {
	return &Validator{
		config:    cfg,
		tokenizer: tokenizer.NewAutoTokenizer(),
	}
}

func (v *Validator) Validate(original, augmented string) ValidationResult {
	result := ValidationResult{
		Valid:      true,
		Similarity: 1.0,
		Perplexity: 0.0,
		LengthOK:   true,
		Reasons:    []string{},
	}

	if v.config.EnableLengthCheck {
		if !v.checkLength(original, augmented) {
			result.Valid = false
			result.LengthOK = false
			result.Reasons = append(result.Reasons, "length constraint violated")
		}
	}

	if v.config.EnableSimilarity {
		similarity := v.calculateSimilarity(original, augmented)
		result.Similarity = similarity
		if similarity < v.config.SimilarityThreshold {
			result.Valid = false
			result.Reasons = append(result.Reasons, "similarity too low")
		}
	}

	if v.config.EnablePerplexity {
		perplexity := v.calculatePerplexity(augmented)
		result.Perplexity = perplexity
		if perplexity > v.config.MaxPerplexity {
			result.Valid = false
			result.Reasons = append(result.Reasons, "perplexity too high")
		}
	}

	return result
}

func (v *Validator) checkLength(original, augmented string) bool {
	origTokens := v.tokenizer.Tokenize(original)
	augTokens := v.tokenizer.Tokenize(augmented)

	origLen := len(origTokens)
	augLen := len(augTokens)

	if origLen == 0 {
		return true
	}

	ratio := math.Abs(float64(augLen-origLen)) / float64(origLen)
	return ratio < v.config.MaxLengthRatio
}

func (v *Validator) calculateSimilarity(text1, text2 string) float64 {
	tokens1 := v.tokenizer.Tokenize(text1)
	tokens2 := v.tokenizer.Tokenize(text2)

	if len(tokens1) == 0 || len(tokens2) == 0 {
		return 0.0
	}

	freq1 := make(map[string]int)
	freq2 := make(map[string]int)

	for _, token := range tokens1 {
		freq1[strings.ToLower(token)]++
	}
	for _, token := range tokens2 {
		freq2[strings.ToLower(token)]++
	}

	dotProduct := 0.0
	mag1 := 0.0
	mag2 := 0.0

	for word, count := range freq1 {
		mag1 += float64(count * count)
		if count2, ok := freq2[word]; ok {
			dotProduct += float64(count * count2)
		}
	}

	for _, count := range freq2 {
		mag2 += float64(count * count)
	}

	if mag1 == 0 || mag2 == 0 {
		return 0.0
	}

	return dotProduct / (math.Sqrt(mag1) * math.Sqrt(mag2))
}

func (v *Validator) calculatePerplexity(text string) float64 {
	tokens := v.tokenizer.Tokenize(text)
	if len(tokens) == 0 {
		return 0.0
	}

	return 10.0
}
