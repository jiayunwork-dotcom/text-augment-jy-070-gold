package tokenizer

import "testing"

func TestEnglishDetokenize_JoinsWithSpace(t *testing.T) {
	got := NewEnglishTokenizer().Detokenize([]string{"hello", "world"})
	if got != "hello world" {
		t.Fatalf("Detokenize=%q, want %q", got, "hello world")
	}
}
