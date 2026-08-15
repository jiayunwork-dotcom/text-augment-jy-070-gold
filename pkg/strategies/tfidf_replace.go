package strategies

import (
	"errors"
	"math"
	"strings"

	"github.com/text-augment/augment/internal/utils"
	"github.com/text-augment/augment/pkg/tokenizer"
)

type TFIDFCalculator struct {
	tokenizer tokenizer.Tokenizer
	docFreq   map[string]int
	numDocs   int
}

func NewTFIDFCalculator() *TFIDFCalculator {
	return &TFIDFCalculator{
		tokenizer: tokenizer.NewAutoTokenizer(),
		docFreq:   make(map[string]int),
		numDocs:   0,
	}
}

func (t *TFIDFCalculator) AddDocument(doc string) {
	tokens := t.tokenizer.Tokenize(doc)
	seen := make(map[string]bool)
	
	for _, token := range tokens {
		lowerToken := strings.ToLower(token)
		if !seen[lowerToken] {
			t.docFreq[lowerToken]++
			seen[lowerToken] = true
		}
	}
	t.numDocs++
}

func (t *TFIDFCalculator) AddDocuments(docs []string) {
	for _, doc := range docs {
		t.AddDocument(doc)
	}
}

func (t *TFIDFCalculator) CalculateTFIDF(doc string) map[string]float64 {
	tokens := t.tokenizer.Tokenize(doc)
	tf := make(map[string]int)
	
	for _, token := range tokens {
		tf[strings.ToLower(token)]++
	}

	tfidf := make(map[string]float64)
	for term, freq := range tf {
		idf := math.Log(float64(t.numDocs+1) / float64(t.docFreq[term]+1))
		tfidf[term] = float64(freq) * idf
	}

	return tfidf
}

func (t *TFIDFCalculator) GetWordWeights(doc string) map[string]float64 {
	return t.CalculateTFIDF(doc)
}

type TFIDFReplaceStrategy struct {
	BaseStrategy
	ReplaceRatio float64
	TFIDF        *TFIDFCalculator
}

func NewTFIDFReplaceStrategy(tfidf *TFIDFCalculator) *TFIDFReplaceStrategy {
	return &TFIDFReplaceStrategy{
		BaseStrategy: *NewBaseStrategy(),
		ReplaceRatio: 0.2,
		TFIDF:        tfidf,
	}
}

func (s *TFIDFReplaceStrategy) Name() string {
	return "tfidf_replace"
}

func (s *TFIDFReplaceStrategy) Augment(text string, lang string) (string, error) {
	if text == "" {
		return "", errors.New("empty text")
	}

	lang = s.getLang(text, lang)
	tokens := s.tokenizer.Tokenize(text)
	
	if len(tokens) == 0 {
		return text, nil
	}

	var wordWeights map[string]float64
	if s.TFIDF != nil {
		wordWeights = s.TFIDF.GetWordWeights(text)
	} else {
		wordWeights = make(map[string]float64)
		for _, token := range tokens {
			wordWeights[strings.ToLower(token)] = 1.0
		}
	}

	replaceableIndices := make([]int, 0)
	weights := make([]float64, 0)
	for i, token := range tokens {
		if !s.thesaurus.IsStopWord(token, lang) && s.thesaurus.HasSynonym(token, lang) {
			replaceableIndices = append(replaceableIndices, i)
			weights = append(weights, wordWeights[strings.ToLower(token)])
		}
	}

	if len(replaceableIndices) == 0 {
		return text, nil
	}

	for i := 0; i < len(replaceableIndices); i++ {
		for j := i + 1; j < len(replaceableIndices); j++ {
			if weights[j] < weights[i] {
				weights[i], weights[j] = weights[j], weights[i]
				replaceableIndices[i], replaceableIndices[j] = replaceableIndices[j], replaceableIndices[i]
			}
		}
	}

	numReplace := int(float64(len(tokens)) * s.ReplaceRatio)
	if numReplace < 1 {
		numReplace = 1
	}
	if numReplace > len(replaceableIndices) {
		numReplace = len(replaceableIndices)
	}

	selectedIndices := replaceableIndices[:numReplace]

	for _, idx := range selectedIndices {
		synonyms := s.thesaurus.GetSynonyms(tokens[idx], lang)
		if len(synonyms) > 0 {
			tokens[idx] = utils.RandomChoiceString(synonyms)
		}
	}

	return s.tokenizer.Detokenize(tokens), nil
}

func (s *TFIDFReplaceStrategy) SetParams(params map[string]interface{}) {
	if v, ok := params["replace_ratio"].(float64); ok {
		s.ReplaceRatio = v
	} else if v, ok := params["replace_ratio"].(int); ok {
		s.ReplaceRatio = float64(v)
	}
}
