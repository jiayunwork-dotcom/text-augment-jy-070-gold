package strategies

import (
	"errors"

	"github.com/text-augment/augment/internal/utils"
)

type RandomInsertStrategy struct {
	BaseStrategy
	InsertCount int
}

func NewRandomInsertStrategy() *RandomInsertStrategy {
	return &RandomInsertStrategy{
		BaseStrategy: *NewBaseStrategy(),
		InsertCount:  1,
	}
}

func (s *RandomInsertStrategy) Name() string {
	return "random_insert"
}

func (s *RandomInsertStrategy) Augment(text string, lang string) (string, error) {
	if text == "" {
		return "", errors.New("empty text")
	}

	lang = s.getLang(text, lang)
	tokens := s.tokenizer.Tokenize(text)
	
	if len(tokens) == 0 {
		return text, nil
	}

	replaceableIndices := make([]int, 0)
	for i, token := range tokens {
		if !s.thesaurus.IsStopWord(token, lang) && s.thesaurus.HasSynonym(token, lang) {
			replaceableIndices = append(replaceableIndices, i)
		}
	}

	if len(replaceableIndices) == 0 {
		return text, nil
	}

	for i := 0; i < s.InsertCount && len(replaceableIndices) > 0; i++ {
		wordIdx := utils.RandomChoiceInt(replaceableIndices)
		synonyms := s.thesaurus.GetSynonyms(tokens[wordIdx], lang)
		if len(synonyms) > 0 {
			insertPos := utils.RandomInt(0, len(tokens))
			synonym := utils.RandomChoiceString(synonyms)
			tokens = append(tokens[:insertPos], append([]string{synonym}, tokens[insertPos:]...)...)
		}
	}

	return s.tokenizer.Detokenize(tokens), nil
}

func (s *RandomInsertStrategy) SetParams(params map[string]interface{}) {
	if v, ok := params["insert_count"].(int); ok {
		s.InsertCount = v
	} else if v, ok := params["insert_count"].(float64); ok {
		s.InsertCount = int(v)
	}
}
