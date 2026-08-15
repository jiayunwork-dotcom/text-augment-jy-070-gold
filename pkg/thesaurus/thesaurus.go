package thesaurus

import (
	"strings"
	"sync"
)

type Thesaurus interface {
	GetSynonyms(word string) []string
	HasSynonym(word string) bool
}

type ChineseThesaurus struct {
	synonyms map[string][]string
	stopWords map[string]bool
}

var (
	zhInstance *ChineseThesaurus
	zhOnce     sync.Once
)

func NewChineseThesaurus() *ChineseThesaurus {
	zhOnce.Do(func() {
		zhInstance = &ChineseThesaurus{
			synonyms:  loadChineseSynonyms(),
			stopWords: loadChineseStopWords(),
		}
	})
	return zhInstance
}

func (t *ChineseThesaurus) GetSynonyms(word string) []string {
	if synonyms, ok := t.synonyms[word]; ok {
		return synonyms
	}
	return []string{}
}

func (t *ChineseThesaurus) HasSynonym(word string) bool {
	_, ok := t.synonyms[word]
	return ok
}

func (t *ChineseThesaurus) IsStopWord(word string) bool {
	return t.stopWords[word]
}

func loadChineseSynonyms() map[string][]string {
	return map[string][]string{
		"很好": {"很棒", "很不错", "非常好", "挺不错", "相当好"},
		"喜欢": {"喜爱", "钟爱", "热爱", "很喜欢", "偏爱"},
		"讨厌": {"厌恶", "不喜欢", "厌烦", "反感"},
		"高兴": {"开心", "快乐", "愉快", "喜悦", "兴奋"},
		"悲伤": {"难过", "伤心", "忧伤", "悲哀", "痛苦"},
		"美丽": {"漂亮", "好看", "秀丽", "靓丽", "迷人"},
		"丑陋": {"难看", "不好看", "貌丑"},
		"巨大": {"庞大", "很大", "宏大", "硕大"},
		"微小": {"细小", "很小", "迷你", "娇小"},
		"快速": {"迅速", "飞快", "飞速", "迅捷"},
		"缓慢": {"慢慢", "迟缓", "慢悠悠"},
		"很多": {"许多", "大量", "众多", "不少"},
		"很少": {"不多", "稀少", "少量", "少许", "稀缺"},
		"非常": {"特别", "极其", "格外", "相当", "十分"},
		"很": {"非常", "特别", "挺", "蛮", "相当"},
		"大家": {"众人", "各位", "大伙儿", "所有人"},
		"重要": {"关键", "主要", "要紧"},
		"会议": {"大会", "集会"},
		"参加": {"参与", "出席", "到场"},
		"产品": {"商品", "货品"},
		"优秀": {"出色", "优异", "卓越"},
		"精彩": {"出色", "很棒"},
		"印象": {"感觉"},
		"深刻": {"深入", "难忘"},
		"餐厅": {"饭馆", "餐馆"},
		"味道": {"口味", "滋味"},
		"不错": {"挺好", "还可以"},
		"手机": {"电话"},
		"性能": {"表现"},
		"强大": {"强劲", "出色"},
		"拍照": {"照相", "摄影"},
		"清晰": {"清楚", "明晰"},
		"酒店": {"宾馆", "旅馆"},
		"环境": {"氛围"},
		"舒服": {"舒适", "惬意"},
		"今天": {"今日"},
		"天气": {"气候"},
		"适合": {"适宜", "合适"},
		"散步": {"溜达", "漫步"},
		"电影": {"影片"},
		"学生": {"学员"},
		"努力": {"用功", "刻苦"},
		"书籍": {"图书", "书"},
		"有趣": {"有意思", "好玩"},
		"容易": {"简单", "不难"},
		"阅读": {"看书", "读"},
	}
}

func loadChineseStopWords() map[string]bool {
	stopWords := map[string]bool{
		"的": true, "了": true, "在": true, "是": true, "我": true,
		"有": true, "和": true, "就": true, "不": true, "人": true,
		"都": true, "一": true, "一个": true, "上": true, "也": true,
		"很": true, "到": true, "说": true, "要": true, "去": true,
		"你": true, "会": true, "着": true, "没有": true, "看": true,
		"好": true, "自己": true, "这": true, "那": true, "他": true,
		"她": true, "它": true, "们": true, "这个": true, "那个": true,
		"什么": true, "怎么": true, "为什么": true, "哪": true, "哪里": true,
		"吗": true, "呢": true, "吧": true, "啊": true, "哦": true,
		"嗯": true, "呗": true, "啦": true, "呀": true, "哇": true,
	}
	return stopWords
}

type EnglishThesaurus struct {
	synonyms  map[string][]string
	stopWords map[string]bool
}

var (
	enInstance *EnglishThesaurus
	enOnce     sync.Once
)

func NewEnglishThesaurus() *EnglishThesaurus {
	enOnce.Do(func() {
		enInstance = &EnglishThesaurus{
			synonyms:  loadEnglishSynonyms(),
			stopWords: loadEnglishStopWords(),
		}
	})
	return enInstance
}

func (t *EnglishThesaurus) GetSynonyms(word string) []string {
	lowerWord := strings.ToLower(word)
	if synonyms, ok := t.synonyms[lowerWord]; ok {
		result := make([]string, len(synonyms))
		for i, s := range synonyms {
			if word != lowerWord && len(word) > 0 {
				if word[0] >= 'A' && word[0] <= 'Z' {
					result[i] = strings.ToUpper(s[:1]) + s[1:]
				} else {
					result[i] = s
				}
			} else {
				result[i] = s
			}
		}
		return result
	}
	return []string{}
}

func (t *EnglishThesaurus) HasSynonym(word string) bool {
	_, ok := t.synonyms[strings.ToLower(word)]
	return ok
}

func (t *EnglishThesaurus) IsStopWord(word string) bool {
	return t.stopWords[strings.ToLower(word)]
}

func loadEnglishSynonyms() map[string][]string {
	return map[string][]string{
		"good":    {"great", "excellent", "fine", "nice", "wonderful"},
		"bad":     {"poor", "terrible", "awful", "horrible", "dreadful"},
		"happy":   {"joyful", "cheerful", "delighted", "pleased", "glad"},
		"sad":     {"unhappy", "sorrowful", "mournful", "gloomy", "depressed"},
		"beautiful": {"pretty", "gorgeous", "stunning", "lovely", "attractive"},
		"ugly":    {"unattractive", "hideous", "unsightly", "grotesque"},
		"big":     {"large", "huge", "enormous", "giant", "massive"},
		"small":   {"little", "tiny", "miniature", "petite", "compact"},
		"fast":    {"quick", "rapid", "swift", "speedy", "hasty"},
		"slow":    {"sluggish", "leisurely", "unhurried", "gradual"},
		"many":    {"numerous", "plenty", "abundant", "countless"},
		"few":     {"scanty", "sparse", "limited", "scarce"},
		"say":     {"speak", "tell", "express", "state", "utter"},
		"see":     {"look", "watch", "observe", "view", "notice"},
		"eat":     {"consume", "devour", "dine", "munch", "chew"},
		"walk":    {"stroll", "stride", "march", "wander", "roam"},
		"run":     {"sprint", "dash", "race", "rush", "hurry"},
		"think":   {"believe", "consider", "ponder", "reflect", "muse"},
		"love":    {"adore", "cherish", "treasure", "worship"},
		"hate":    {"detest", "loathe", "despise", "abhor"},
		"very":    {"extremely", "incredibly", "highly", "remarkably"},
		"really":  {"truly", "actually", "genuinely", "indeed"},
		"can":     {"able", "capable", "could", "may", "might"},
		"should":  {"ought", "must", "need", "shall"},
		"will":    {"shall", "would", "going", "intend"},
		"but":     {"however", "nevertheless", "yet", "still"},
		"and":     {"plus", "along", "together", "including"},
		"or":      {"alternatively", "otherwise", "either"},
		"because": {"since", "as", "due", "owing"},
		"so":      {"therefore", "thus", "hence", "consequently"},
		"if":      {"provided", "supposing", "assuming", "in case"},
		"when":    {"while", "as", "whenever", "upon"},
		"make":    {"create", "produce", "build", "construct", "form"},
		"take":    {"grab", "seize", "capture", "accept", "receive"},
		"give":    {"offer", "provide", "present", "grant", "bestow"},
		"get":     {"obtain", "acquire", "gain", "fetch", "attain"},
		"find":    {"discover", "locate", "uncover", "detect"},
		"know":    {"understand", "realize", "recognize", "comprehend"},
	}
}

func loadEnglishStopWords() map[string]bool {
	return map[string]bool{
		"the": true, "be": true, "to": true, "of": true, "and": true,
		"a": true, "in": true, "that": true, "have": true, "i": true,
		"it": true, "for": true, "not": true, "on": true, "with": true,
		"he": true, "as": true, "you": true, "do": true, "at": true,
		"this": true, "but": true, "his": true, "by": true, "from": true,
		"they": true, "we": true, "say": true, "her": true, "she": true,
		"or": true, "an": true, "will": true, "my": true, "one": true,
		"all": true, "would": true, "there": true, "their": true, "what": true,
		"so": true, "up": true, "out": true, "if": true, "about": true,
		"who": true, "get": true, "which": true, "go": true, "me": true,
		"is": true, "are": true, "was": true, "were": true, "am": true,
	}
}

type AutoThesaurus struct {
	zh *ChineseThesaurus
	en *EnglishThesaurus
}

func NewAutoThesaurus() *AutoThesaurus {
	return &AutoThesaurus{
		zh: NewChineseThesaurus(),
		en: NewEnglishThesaurus(),
	}
}

func (t *AutoThesaurus) GetSynonyms(word string, lang string) []string {
	if lang == "zh" {
		return t.zh.GetSynonyms(word)
	}
	return t.en.GetSynonyms(word)
}

func (t *AutoThesaurus) HasSynonym(word string, lang string) bool {
	if lang == "zh" {
		return t.zh.HasSynonym(word)
	}
	return t.en.HasSynonym(word)
}

func (t *AutoThesaurus) IsStopWord(word string, lang string) bool {
	if lang == "zh" {
		return t.zh.IsStopWord(word)
	}
	return t.en.IsStopWord(word)
}

func GetThesaurus(language string) *AutoThesaurus {
	return NewAutoThesaurus()
}
