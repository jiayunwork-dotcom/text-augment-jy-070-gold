package strategies

import (
	"github.com/text-augment/augment/internal/utils"
	"github.com/text-augment/augment/pkg/thesaurus"
	"github.com/text-augment/augment/pkg/tokenizer"
)

type AugmentStrategy interface {
	Name() string
	Augment(text string, lang string) (string, error)
	SetParams(params map[string]interface{})
}

type BaseStrategy struct {
	tokenizer  tokenizer.Tokenizer
	thesaurus  *thesaurus.AutoThesaurus
}

func NewBaseStrategy() *BaseStrategy {
	return &BaseStrategy{
		tokenizer:  tokenizer.NewAutoTokenizer(),
		thesaurus:  thesaurus.NewAutoThesaurus(),
	}
}

func (s *BaseStrategy) getLang(text string, lang string) string {
	if lang == "auto" || lang == "" {
		return utils.DetectLanguage(text)
	}
	return lang
}
