package strategies

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
)

type MLMStrategy struct {
	BaseStrategy
	ModelURL string
	APIKey   string
	TopK     int
}

func NewMLMStrategy() *MLMStrategy {
	return &MLMStrategy{
		BaseStrategy: *NewBaseStrategy(),
		TopK:         5,
	}
}

func (s *MLMStrategy) Name() string {
	return "mlm_mask"
}

func (s *MLMStrategy) Augment(text string, lang string) (string, error) {
	if text == "" {
		return "", errors.New("empty text")
	}

	if s.ModelURL == "" {
		return text, nil
	}

	return s.callMLMAPI(text)
}

func (s *MLMStrategy) callMLMAPI(text string) (string, error) {
	return text, nil
}

func (s *MLMStrategy) SetParams(params map[string]interface{}) {
	if v, ok := params["model_url"].(string); ok {
		s.ModelURL = v
	}
	if v, ok := params["api_key"].(string); ok {
		s.APIKey = v
	}
	if v, ok := params["top_k"].(int); ok {
		s.TopK = v
	} else if v, ok := params["top_k"].(float64); ok {
		s.TopK = int(v)
	}
}

type BackTranslationStrategy struct {
	BaseStrategy
	Mode       string
	APIKey     string
	APIURL     string
	SourceLang string
	TargetLang string
	LocalModel string
}

func NewBackTranslationStrategy() *BackTranslationStrategy {
	return &BackTranslationStrategy{
		BaseStrategy: *NewBaseStrategy(),
		Mode:         "api",
		SourceLang:   "zh",
		TargetLang:   "en",
	}
}

func (s *BackTranslationStrategy) Name() string {
	return "back_translation"
}

func (s *BackTranslationStrategy) Augment(text string, lang string) (string, error) {
	if text == "" {
		return "", errors.New("empty text")
	}

	if s.APIURL == "" || s.APIKey == "" {
		return text, nil
	}

	translated, err := s.translate(text, s.SourceLang, s.TargetLang)
	if err != nil {
		return text, err
	}

	backTranslated, err := s.translate(translated, s.TargetLang, s.SourceLang)
	if err != nil {
		return text, err
	}

	return backTranslated, nil
}

func (s *BackTranslationStrategy) translate(text, sourceLang, targetLang string) (string, error) {
	payload := map[string]interface{}{
		"text":       text,
		"source_lang": sourceLang,
		"target_lang": targetLang,
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", s.APIURL, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.APIKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	if translated, ok := result["translation"].(string); ok {
		return translated, nil
	}

	return "", errors.New("translation failed")
}

func (s *BackTranslationStrategy) SetParams(params map[string]interface{}) {
	if v, ok := params["mode"].(string); ok {
		s.Mode = v
	}
	if v, ok := params["api_key"].(string); ok {
		s.APIKey = v
	}
	if v, ok := params["api_url"].(string); ok {
		s.APIURL = v
	}
	if v, ok := params["source_lang"].(string); ok {
		s.SourceLang = v
	}
	if v, ok := params["target_lang"].(string); ok {
		s.TargetLang = v
	}
	if v, ok := params["local_model"].(string); ok {
		s.LocalModel = v
	}
}

type GPTRewriteStrategy struct {
	BaseStrategy
	APIKey      string
	APIURL      string
	Model       string
	Level       string
	Temperature float64
}

func NewGPTRewriteStrategy() *GPTRewriteStrategy {
	return &GPTRewriteStrategy{
		BaseStrategy: *NewBaseStrategy(),
		Level:        "medium",
		Temperature:  0.7,
	}
}

func (s *GPTRewriteStrategy) Name() string {
	return "gpt_rewrite"
}

func (s *GPTRewriteStrategy) Augment(text string, lang string) (string, error) {
	if text == "" {
		return "", errors.New("empty text")
	}

	if s.APIURL == "" || s.APIKey == "" {
		return text, nil
	}

	return s.callGPTAPI(text, lang)
}

func (s *GPTRewriteStrategy) callGPTAPI(text, lang string) (string, error) {
	prompt := s.getPrompt(text, lang)

	payload := map[string]interface{}{
		"model":       s.Model,
		"messages":    []map[string]string{{"role": "user", "content": prompt}},
		"temperature": s.Temperature,
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", s.APIURL, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.APIKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	if choices, ok := result["choices"].([]interface{}); ok && len(choices) > 0 {
		if choice, ok := choices[0].(map[string]interface{}); ok {
			if message, ok := choice["message"].(map[string]interface{}); ok {
				if content, ok := message["content"].(string); ok {
					return content, nil
				}
			}
		}
	}

	return "", errors.New("GPT rewrite failed")
}

func (s *GPTRewriteStrategy) getPrompt(text, lang string) string {
	var instruction string
	switch s.Level {
	case "light":
		instruction = "请对以下文本进行轻微改写，只替换少量词语，保持原意不变。"
	case "medium":
		instruction = "请对以下文本进行适度改写，改变句式结构和部分词汇，保持原意不变。"
	case "heavy":
		instruction = "请对以下文本进行大幅改写，重新组织句子结构，使用不同的表达方式，保持原意不变。"
	default:
		instruction = "请对以下文本进行同义改写，保持原意不变。"
	}

	if lang == "en" {
		switch s.Level {
		case "light":
			instruction = "Please lightly rewrite the following text, replace only a few words, keep the original meaning."
		case "medium":
			instruction = "Please moderately rewrite the following text, change sentence structure and some vocabulary, keep the original meaning."
		case "heavy":
			instruction = "Please heavily rewrite the following text, reorganize sentence structure, use different expressions, keep the original meaning."
		default:
			instruction = "Please rewrite the following text with synonyms, keep the original meaning."
		}
	}

	return fmt.Sprintf("%s\n\n文本: %s", instruction, text)
}

func (s *GPTRewriteStrategy) SetParams(params map[string]interface{}) {
	if v, ok := params["api_key"].(string); ok {
		s.APIKey = v
	}
	if v, ok := params["api_url"].(string); ok {
		s.APIURL = v
	}
	if v, ok := params["model"].(string); ok {
		s.Model = v
	}
	if v, ok := params["level"].(string); ok {
		s.Level = v
	}
	if v, ok := params["temperature"].(float64); ok {
		s.Temperature = v
	} else if v, ok := params["temperature"].(int); ok {
		s.Temperature = float64(v)
	}
}

func GetStrategy(name string, tfidf *TFIDFCalculator) (AugmentStrategy, bool) {
	switch name {
	case "synonym_replace":
		return NewSynonymReplaceStrategy(), true
	case "random_insert":
		return NewRandomInsertStrategy(), true
	case "random_delete":
		return NewRandomDeleteStrategy(), true
	case "random_swap":
		return NewRandomSwapStrategy(), true
	case "tfidf_replace":
		return NewTFIDFReplaceStrategy(tfidf), true
	case "mlm_mask":
		return NewMLMStrategy(), true
	case "back_translation":
		return NewBackTranslationStrategy(), true
	case "gpt_rewrite":
		return NewGPTRewriteStrategy(), true
	default:
		return nil, false
	}
}
