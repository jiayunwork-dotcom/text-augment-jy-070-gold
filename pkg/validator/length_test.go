package validator

import (
	"testing"

	"github.com/text-augment/augment/pkg/config"
)

func TestValidate_AcceptsLengthAtMaxRatio(t *testing.T) {
	v := NewValidator(&config.ValidationConfig{
		EnableLengthCheck: true,
		MaxLengthRatio:    0.3,
		EnableSimilarity:  false,
	})
	orig := "one two three four five six seven eight nine ten"
	aug := orig + " eleven twelve thirteen"
	if r := v.Validate(orig, aug); !r.Valid {
		t.Fatalf("expected valid at exact ratio boundary, got reasons %v", r.Reasons)
	}
}
