package strategies

import (
	"errors"

	"github.com/text-augment/augment/internal/utils"
)

type SynonymReplaceStrategy struct {
	BaseStrategy
	ReplaceRatio float64
}

func NewSynonymReplaceStrategy() *SynonymReplaceStrategy {
	return &SynonymReplaceStrategy{
		BaseStrategy: *NewBaseStrategy(),
		ReplaceRatio: 0.2,
	}
}

func (s *SynonymReplaceStrategy) Name() string {
	return "synonym_replace"
}

func (s *SynonymReplaceStrategy) Augment(text string, lang string) (string, error) {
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

	numReplace := int(float64(len(tokens)) * s.ReplaceRatio)
	if numReplace < 1 {
		numReplace = 1
	}
	if numReplace > len(replaceableIndices) {
		numReplace = len(replaceableIndices)
	}

	utils.ShuffleInts(replaceableIndices)
	selectedIndices := replaceableIndices[:numReplace]

	for _, idx := range selectedIndices {
		synonyms := s.thesaurus.GetSynonyms(tokens[idx], lang)
		if len(synonyms) > 0 {
			tokens[idx] = utils.RandomChoiceString(synonyms)
		}
	}

	return s.tokenizer.Detokenize(tokens), nil
}

func (s *SynonymReplaceStrategy) SetParams(params map[string]interface{}) {
	if v, ok := params["replace_ratio"].(float64); ok {
		s.ReplaceRatio = v
	} else if v, ok := params["replace_ratio"].(int); ok {
		s.ReplaceRatio = float64(v)
	}
}
