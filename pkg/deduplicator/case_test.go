package deduplicator

import (
	"testing"

	"github.com/text-augment/augment/pkg/config"
)

func TestIsDuplicate_CaseInsensitive(t *testing.T) {
	d := NewDeduplicator(&config.DeduplicationConfig{Enable: true, RemovePunctSpace: true})
	d.SetOriginal("Hello")
	if !d.IsDuplicate("hello") {
		t.Fatal("expected case-insensitive duplicate")
	}
}
