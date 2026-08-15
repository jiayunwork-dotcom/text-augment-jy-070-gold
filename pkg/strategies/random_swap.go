package strategies

import (
	"errors"

	"github.com/text-augment/augment/internal/utils"
)

type RandomSwapStrategy struct {
	BaseStrategy
	SwapCount int
}

func NewRandomSwapStrategy() *RandomSwapStrategy {
	return &RandomSwapStrategy{
		BaseStrategy: *NewBaseStrategy(),
		SwapCount:    1,
	}
}

func (s *RandomSwapStrategy) Name() string {
	return "random_swap"
}

func (s *RandomSwapStrategy) Augment(text string, lang string) (string, error) {
	if text == "" {
		return "", errors.New("empty text")
	}

	lang = s.getLang(text, lang)
	tokens := s.tokenizer.Tokenize(text)
	
	if len(tokens) <= 2 {
		return text, nil
	}

	for i := 0; i < s.SwapCount; i++ {
		idx1 := utils.RandomInt(0, len(tokens)-1)
		idx2 := utils.RandomInt(0, len(tokens)-1)
		if idx1 != idx2 {
			tokens[idx1], tokens[idx2] = tokens[idx2], tokens[idx1]
		}
	}

	return s.tokenizer.Detokenize(tokens), nil
}

func (s *RandomSwapStrategy) SetParams(params map[string]interface{}) {
	if v, ok := params["swap_count"].(int); ok {
		s.SwapCount = v
	} else if v, ok := params["swap_count"].(float64); ok {
		s.SwapCount = int(v)
	}
}
