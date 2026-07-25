package render

import (
	"image"
	"testing"
)

func TestCalculateSafeAreaClampsToCanvasBounds(t *testing.T) {
	layout := LayoutConfig{SafeArea: RectConfig{X: 80, Y: 60, Width: 1400, Height: 700}}

	got := calculateSafeArea(1200, 630, layout)

	if got.Min != (image.Point{X: 80, Y: 60}) {
		t.Fatalf("expected top-left to remain at configured position, got %+v", got.Min)
	}

	if got.Max.X != 1200 || got.Max.Y != 630 {
		t.Fatalf("expected safe area to clamp to canvas bounds, got %+v", got.Max)
	}
}

func TestCalculateSafeAreaUsesDefaultsWhenValuesAreMissing(t *testing.T) {
	layout := LayoutConfig{}

	got := calculateSafeArea(1200, 630, layout)

	if got.Min != (image.Point{X: 72, Y: 72}) {
		t.Fatalf("expected default top-left margin, got %+v", got.Min)
	}

	if got.Max != (image.Point{X: 1128, Y: 558}) {
		t.Fatalf("expected default safe area size, got %+v", got.Max)
	}
}

func TestResolveAssetPathUsesAssetsFontsDirectory(t *testing.T) {
	got := resolveAssetPath("bold.ttf")

	if got == "" || got[len(got)-len("bold.ttf"):] != "bold.ttf" {
		t.Fatalf("expected a resolved font path ending with bold.ttf, got %q", got)
	}
}
