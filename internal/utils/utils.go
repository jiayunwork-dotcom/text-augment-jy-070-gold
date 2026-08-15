package utils

import (
	"math/rand"
	"regexp"
	"strings"
	"time"
	"unicode"
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

func RandomInt(min, max int) int {
	if min >= max {
		return min
	}
	return rand.Intn(max-min+1) + min
}

func RandomFloat() float64 {
	return rand.Float64()
}

func ShuffleStrings(arr []string) {
	for i := len(arr) - 1; i > 0; i-- {
		j := rand.Intn(i + 1)
		arr[i], arr[j] = arr[j], arr[i]
	}
}

func ShuffleInts(arr []int) {
	for i := len(arr) - 1; i > 0; i-- {
		j := rand.Intn(i + 1)
		arr[i], arr[j] = arr[j], arr[i]
	}
}

func RandomChoiceString(arr []string) string {
	if len(arr) == 0 {
		return ""
	}
	return arr[rand.Intn(len(arr))]
}

func RandomChoiceInt(arr []int) int {
	if len(arr) == 0 {
		return 0
	}
	return arr[rand.Intn(len(arr))]
}

func DetectLanguage(text string) string {
	zhCount := 0
	enCount := 0

	for _, r := range text {
		if unicode.Is(unicode.Scripts["Han"], r) {
			zhCount++
		} else if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			enCount++
		}
	}

	if zhCount >= enCount {
		return "zh"
	}
	return "en"
}

func RemovePunctuation(text string) string {
	re := regexp.MustCompile(`[^\p{L}\p{N}\s]`)
	return re.ReplaceAllString(text, " ")
}

func TrimWhitespace(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

func Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func Abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func ContainsString(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func ContainsInt(slice []int, item int) bool {
	for _, i := range slice {
		if i == item {
			return true
		}
	}
	return false
}
