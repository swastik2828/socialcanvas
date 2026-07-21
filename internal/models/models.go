package models

import "fmt"

type Template struct {
	Name   string
	Width  int
	Height int
}

type Theme struct {
	Name       string
	Background string // Base dark color
	Background2 string // Secondary color for gradients
	Foreground string // Text color
	Accent     string // Primary glow/accent color
}

func GetTemplate(name string) (Template, error) {
	templates := map[string]Template{
		"instagram": {Name: "instagram", Width: 1080, Height: 1080},
		"linkedin":  {Name: "linkedin", Width: 1200, Height: 627},
		"twitter":   {Name: "twitter", Width: 1200, Height: 675},
		"youtube":   {Name: "youtube", Width: 1280, Height: 720},
	}

	if t, exists := templates[name]; exists {
		return t, nil
	}
	return Template{}, fmt.Errorf("unknown template: %s", name)
}

func GetTheme(name string) (Theme, error) {
	themes := map[string]Theme{
		// A premium dark theme with electric blue and violet gradient tones
		"cyber": {Name: "cyber", Background: "#0A0A12", Background2: "#1A0B2E", Foreground: "#FFFFFF", Accent: "#00E5FF"},
		// A sleek, minimal midnight look with violet accents
		"midnight": {Name: "midnight", Background: "#050505", Background2: "#111111", Foreground: "#F3F4F6", Accent: "#8A2BE2"},
		"dark":  {Name: "dark", Background: "#121212", Background2: "#1E1E1E", Foreground: "#FFFFFF", Accent: "#4A90E2"},
	}

	if t, exists := themes[name]; exists {
		return t, nil
	}
	// Default to cyber if not found
	return themes["cyber"], nil
}