package typography

import (
	"testing"
	"github.com/fogleman/gg"
)

func TestTypographyEngine_Initialization(t *testing.T) {
	dc := gg.NewContext(800, 600)
	engine := Engine{Context: dc}

	if engine.Context == nil {
		t.Fatal("Expected typography engine context to be initialized, got nil")
	}
}

// A full suite would include Golden Image tests here to compare visual output[cite: 2].