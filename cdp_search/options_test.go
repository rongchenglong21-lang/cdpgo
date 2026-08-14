package cdp_search

import (
	"testing"
	"time"
)

func TestSearchOptionsValidate(t *testing.T) {
	valid := DefaultOptions()
	if err := valid.Validate(); err != nil {
		t.Fatalf("default options invalid: %v", err)
	}

	invalid := valid
	invalid.MaxPages = 0
	if err := invalid.Validate(); err == nil {
		t.Fatal("zero MaxPages must be rejected")
	}

	invalid = valid
	invalid.DelayMin = 2 * time.Second
	invalid.DelayMax = time.Second
	if err := invalid.Validate(); err == nil {
		t.Fatal("reversed delay range must be rejected")
	}
}
