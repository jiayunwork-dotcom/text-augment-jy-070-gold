package utils

import "testing"

func TestDetectLanguage_TieDefaultsToEnglish(t *testing.T) {
	if got := DetectLanguage("a中"); got != "en" {
		t.Fatalf("DetectLanguage(a中)=%q, want en", got)
	}
}
