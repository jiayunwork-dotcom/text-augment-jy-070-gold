package deduplicator

import (
	"regexp"
	"strings"
	"sync"

	"github.com/text-augment/augment/pkg/config"
	"github.com/text-augment/augment/pkg/tokenizer"
)

type Deduplicator struct {
	config    *config.DeduplicationConfig
	tokenizer tokenizer.Tokenizer
	seen      map[string]struct{}
	original  string
	mu        sync.Mutex
}

func NewDeduplicator(cfg *config.DeduplicationConfig) *Deduplicator {
	return &Deduplicator{
		config:    cfg,
		tokenizer: tokenizer.NewAutoTokenizer(),
		seen:      make(map[string]struct{}),
	}
}

func (d *Deduplicator) SetOriginal(original string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.original = original
	d.seen = make(map[string]struct{})
	origKey := d.normalize(original)
	d.seen[origKey] = struct{}{}
}

func (d *Deduplicator) IsDuplicate(text string) bool {
	if !d.config.Enable {
		return false
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	key := d.normalize(text)
	if _, exists := d.seen[key]; exists {
		return true
	}

	d.seen[key] = struct{}{}
	return false
}

func (d *Deduplicator) normalize(text string) string {
	normalized := text

	if d.config.RemovePunctSpace {
		normalized = d.removePunctuation(normalized)
		normalized = d.collapseWhitespace(normalized)
	}

	return normalized
}

func (d *Deduplicator) removePunctuation(text string) string {
	re := regexp.MustCompile(`[^\p{L}\p{N}\s]`)
	return re.ReplaceAllString(text, "")
}

func (d *Deduplicator) collapseWhitespace(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

func (d *Deduplicator) Reset() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.seen = make(map[string]struct{})
	d.original = ""
}

func (d *Deduplicator) Count() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.seen)
}
