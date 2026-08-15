package tokenizer

import (
	"strings"
	"unicode"

	"github.com/text-augment/augment/internal/utils"
)

type Tokenizer interface {
	Tokenize(text string) []string
	Detokenize(tokens []string) string
}

type ChineseTokenizer struct {
	dict map[string]bool
}

func NewChineseTokenizer() *ChineseTokenizer {
	return &ChineseTokenizer{
		dict: loadChineseDict(),
	}
}

func loadChineseDict() map[string]bool {
	dict := make(map[string]bool)
	words := []string{
		"今天", "明天", "昨天", "天气", "很好", "不错", "喜欢", "讨厌", "高兴", "悲伤",
		"美丽", "丑陋", "巨大", "微小", "快速", "缓慢", "很多", "很少", "非常", "大家",
		"重要", "会议", "参加", "产品", "优秀", "精彩", "印象", "深刻", "餐厅", "味道",
		"服务", "手机", "性能", "强大", "拍照", "清晰", "酒店", "环境", "舒服", "适合",
		"散步", "电影", "学生", "努力", "书籍", "有趣", "容易", "阅读", "非常", "特别",
		"可以", "应该", "可能", "但是", "因为", "所以", "如果", "虽然", "出去", "这个",
		"那个", "什么", "怎么", "为什么", "哪里", "我们", "他们", "她们", "它们", "自己",
	}
	for _, w := range words {
		dict[w] = true
	}
	return dict
}

func (t *ChineseTokenizer) Tokenize(text string) []string {
	return t.smartChineseTokenize(text)
}

func (t *ChineseTokenizer) Detokenize(tokens []string) string {
	return strings.Join(tokens, "")
}

func (t *ChineseTokenizer) smartChineseTokenize(text string) []string {
	var tokens []string
	var currentWord strings.Builder
	runes := []rune(text)
	i := 0

	for i < len(runes) {
		r := runes[i]
		
		if unicode.Is(unicode.Scripts["Han"], r) {
			if currentWord.Len() > 0 {
				tokens = append(tokens, currentWord.String())
				currentWord.Reset()
			}

			found := false
			for length := 4; length >= 2; length-- {
				if i+length <= len(runes) {
					word := string(runes[i : i+length])
					isAllChinese := true
					for _, c := range word {
						if !unicode.Is(unicode.Scripts["Han"], c) {
							isAllChinese = false
							break
						}
					}
					if isAllChinese && t.dict[word] {
						tokens = append(tokens, word)
						i += length
						found = true
						break
					}
				}
			}

			if !found {
				tokens = append(tokens, string(r))
				i++
			}
		} else if unicode.IsLetter(r) || unicode.IsNumber(r) {
			currentWord.WriteRune(r)
			i++
		} else if unicode.IsSpace(r) {
			if currentWord.Len() > 0 {
				tokens = append(tokens, currentWord.String())
				currentWord.Reset()
			}
			i++
		} else {
			if currentWord.Len() > 0 {
				tokens = append(tokens, currentWord.String())
				currentWord.Reset()
			}
			tokens = append(tokens, string(r))
			i++
		}
	}

	if currentWord.Len() > 0 {
		tokens = append(tokens, currentWord.String())
	}

	return tokens
}

type EnglishTokenizer struct{}

func NewEnglishTokenizer() *EnglishTokenizer {
	return &EnglishTokenizer{}
}

func (t *EnglishTokenizer) Tokenize(text string) []string {
	return simpleEnglishTokenize(text)
}

func (t *EnglishTokenizer) Detokenize(tokens []string) string {
	return strings.Join(tokens, "")
}

func simpleEnglishTokenize(text string) []string {
	var tokens []string
	var currentWord strings.Builder

	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || r == '\'' {
			currentWord.WriteRune(r)
		} else {
			if currentWord.Len() > 0 {
				tokens = append(tokens, currentWord.String())
				currentWord.Reset()
			}
			if !unicode.IsSpace(r) {
				tokens = append(tokens, string(r))
			}
		}
	}

	if currentWord.Len() > 0 {
		tokens = append(tokens, currentWord.String())
	}

	return tokens
}

type AutoTokenizer struct {
	zhTokenizer *ChineseTokenizer
	enTokenizer *EnglishTokenizer
}

func NewAutoTokenizer() *AutoTokenizer {
	return &AutoTokenizer{
		zhTokenizer: NewChineseTokenizer(),
		enTokenizer: NewEnglishTokenizer(),
	}
}

func (t *AutoTokenizer) Tokenize(text string) []string {
	lang := utils.DetectLanguage(text)
	if lang == "zh" {
		return t.zhTokenizer.Tokenize(text)
	}
	return t.enTokenizer.Tokenize(text)
}

func (t *AutoTokenizer) Detokenize(tokens []string) string {
	if len(tokens) == 0 {
		return ""
	}
	
	lang := utils.DetectLanguage(tokens[0])
	if lang == "zh" {
		return t.zhTokenizer.Detokenize(tokens)
	}
	return t.enTokenizer.Detokenize(tokens)
}

func GetTokenizer(language string) Tokenizer {
	switch language {
	case "zh":
		return NewChineseTokenizer()
	case "en":
		return NewEnglishTokenizer()
	default:
		return NewAutoTokenizer()
	}
}
