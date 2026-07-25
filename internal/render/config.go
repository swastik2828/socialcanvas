package render

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type RectConfig struct {
	X      int `yaml:"x"`
	Y      int `yaml:"y"`
	Width  int `yaml:"width"`
	Height int `yaml:"height"`
}

type LayoutConfig struct {
	SafeArea RectConfig `yaml:"safe_area"`
	Padding  int        `yaml:"padding"`
}

type CanvasConfig struct {
	Width  int `yaml:"width"`
	Height int `yaml:"height"`
}

type OutputConfig struct {
	File string `yaml:"file"`
}

type TextConfig struct {
	Text        string  `yaml:"text"`
	Font        string  `yaml:"font"`
	Size        int     `yaml:"size"`
	X           int     `yaml:"x"`
	Y           int     `yaml:"y"`
	MaxWidth    int     `yaml:"max_width"`
	LineSpacing float64 `yaml:"line_spacing"`
}

type LogoConfig struct {
	Path   string `yaml:"path"`
	X      int    `yaml:"x"`
	Y      int    `yaml:"y"`
	Width  int    `yaml:"width"`
	Height int    `yaml:"height"`
}

type ThemeConfig struct {
	BackgroundImage string `yaml:"background_image"`
	Accent          string `yaml:"accent"`
	PrimaryText     string `yaml:"primary_text"`
	SecondaryText   string `yaml:"secondary_text"`
}

type TemplateConfig struct {
	Canvas   CanvasConfig `yaml:"canvas"`
	Output   OutputConfig `yaml:"output"`
	Theme    ThemeConfig  `yaml:"theme"`
	Layout   LayoutConfig `yaml:"layout"`
	Title    TextConfig   `yaml:"title"`
	Subtitle TextConfig   `yaml:"subtitle"`
	Summary  TextConfig   `yaml:"summary"`
	Logo     LogoConfig   `yaml:"logo"`
}

func LoadConfig(path string) (*TemplateConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config TemplateConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse YAML config: %w", err)
	}

	return &config, nil
}
