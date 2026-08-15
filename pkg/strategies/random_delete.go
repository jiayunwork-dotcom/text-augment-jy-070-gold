package strategies

import (
	"errors"

	"github.com/text-augment/augment/internal/utils"
)

type RandomDeleteStrategy struct {
	BaseStrategy
	DeleteProb float64
}

func NewRandomDeleteStrategy() *RandomDeleteStrategy {
	return &RandomDeleteStrategy{
		BaseStrategy: *NewBaseStrategy(),
		DeleteProb:   0.1,
	}
}

func (s *RandomDeleteStrategy) Name() string {
	return "random_delete"
}

func (s *RandomDeleteStrategy) Augment(text string, lang string) (string, error) {
	if text == "" {
		return "", errors.New("empty text")
	}

	lang = s.getLang(text, lang)
	tokens := s.tokenizer.Tokenize(text)
	
	if len(tokens) <= 1 {
		return text, nil
	}

	newTokens := make([]string, 0, len(tokens))
	for _, token := range tokens {
		if utils.RandomFloat() > s.DeleteProb {
			newTokens = append(newTokens, token)
		}
	}

	if len(newTokens) == 0 {
		newTokens = tokens[:1]
	}

	return s.tokenizer.Detokenize(newTokens), nil
}

func (s *RandomDeleteStrategy) SetParams(params map[string]interface{}) {
	if v, ok := params["delete_prob"].(float64); ok {
		s.DeleteProb = v
	} else if v, ok := params["delete_prob"].(int); ok {
		s.DeleteProb = float64(v)
	}
}
