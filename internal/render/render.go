package render

import (
	"image"
	"image/color"
	"log"
	"math"
	"os"
	"path/filepath"

	"github.com/fogleman/gg"
	"github.com/swastik2828/socialcanvas/internal/asset"
	"github.com/swastik2828/socialcanvas/internal/export"
	"github.com/swastik2828/socialcanvas/internal/models"
	"github.com/swastik2828/socialcanvas/internal/typography"
)

type RenderOptions struct {
	ConfigPath string
	Title      string
	Subtitle   string
	Author     string
	Template   models.Template
	Theme      models.Theme
	Logo       string
	Background string
	Output     string
}

func GenerateImage(opts RenderOptions) error {
	config, err := buildConfig(opts)
	if err != nil {
		return err
	}

	assetManager := asset.NewManager()
	dc := gg.NewContext(config.Canvas.Width, config.Canvas.Height)

	// 1. Render Background Image
	bgImg, err := assetManager.LoadImage(config.Theme.BackgroundImage)
	if err == nil {
		drawImageCover(dc, bgImg, float64(config.Canvas.Width), float64(config.Canvas.Height))
	} else {
		log.Printf("Warning: Background image not found, using solid color")
		dc.SetHexColor("#0F172A")
		dc.Clear()
	}

	// 2. Create a safe content panel so everything stays inside the background frame
	safeArea := calculateSafeArea(config.Canvas.Width, config.Canvas.Height, config.Layout)
	panelX := float64(safeArea.Min.X)
	panelY := float64(safeArea.Min.Y)
	panelW := float64(safeArea.Dx())
	panelH := float64(safeArea.Dy())

	dc.Push()
	dc.SetColor(color.RGBA{R: 5, G: 9, B: 20, A: 180})
	dc.DrawRoundedRectangle(panelX, panelY, panelW, panelH, 28)
	dc.Fill()
	dc.SetHexColor(config.Theme.Accent)
	dc.SetLineWidth(2)
	dc.DrawRoundedRectangle(panelX, panelY, panelW, panelH, 28)
	dc.Stroke()
	dc.Pop()

	// 3. Render Logo inside the safe area
	if config.Logo.Path != "" {
		logoX := float64(config.Logo.X)
		if logoX <= 0 {
			logoX = panelX + 48
		}
		logoY := float64(config.Logo.Y)
		if logoY <= 0 {
			logoY = panelY + 48
		}
		logoW := float64(config.Logo.Width)
		if logoW <= 0 {
			logoW = 180
		}
		logoH := float64(config.Logo.Height)
		if logoH <= 0 {
			logoH = 180
		}
		logoPath := resolveAssetPath(config.Logo.Path)
		logoImg, err := assetManager.LoadImage(logoPath)
		if err == nil {
			drawImageScaled(dc, logoImg, logoX, logoY, logoW, logoH)
		} else {
			log.Printf("Warning: logo image not found: %v", err)
		}
	}

	// 4. Setup Layout Variables
	titleX := float64(config.Title.X)
	if titleX <= 0 {
		titleX = panelX + 260
	}
	titleY := float64(config.Title.Y)
	if titleY <= 0 {
		titleY = panelY + 140
	}

	// 5. Render Main Title first so it does not cover the lower text
	dc.SetColor(color.White)
	titleEngine := typography.Engine{Context: dc}
	titleFont := resolveAssetPath(config.Title.Font)
	titleOpts := typography.Options{
		FontFace:    titleFont,
		FontSize:    float64(config.Title.Size),
		MaxWidth:    760,
		LineSpacing: 1.2,
	}
	if config.Title.MaxWidth > 0 {
		titleOpts.MaxWidth = float64(config.Title.MaxWidth)
	}
	if config.Title.LineSpacing > 0 {
		titleOpts.LineSpacing = config.Title.LineSpacing
	}
	if err := titleEngine.RenderText(config.Title.Text, titleX, titleY, titleOpts); err != nil {
		log.Printf("Warning: failed to render title: %v", err)
	}

	// 6. Render Subtitle and supporting details
	dc.SetColor(color.RGBA{R: 167, G: 139, B: 250, A: 255})
	subtitleEngine := typography.Engine{Context: dc}
	subtitleFont := resolveAssetPath(config.Subtitle.Font)
	subtitleOpts := typography.Options{
		FontFace:    subtitleFont,
		FontSize:    float64(config.Subtitle.Size),
		MaxWidth:    760,
		LineSpacing: 1.2,
	}
	if config.Subtitle.MaxWidth > 0 {
		subtitleOpts.MaxWidth = float64(config.Subtitle.MaxWidth)
	}
	if config.Subtitle.LineSpacing > 0 {
		subtitleOpts.LineSpacing = config.Subtitle.LineSpacing
	}
	subtitleX := titleX
	if config.Subtitle.X > 0 {
		subtitleX = float64(config.Subtitle.X)
	}
	subtitleY := titleY + 92
	if config.Subtitle.Y > 0 {
		subtitleY = float64(config.Subtitle.Y)
	}
	if err := subtitleEngine.RenderText(config.Subtitle.Text, subtitleX, subtitleY, subtitleOpts); err != nil {
		log.Printf("Warning: failed to render subtitle: %v", err)
	}

	if config.Summary.Text != "" {
		dc.SetColor(color.RGBA{R: 230, G: 240, B: 255, A: 240})
		summaryEngine := typography.Engine{Context: dc}
		summaryFont := resolveAssetPath(config.Summary.Font)
		summaryOpts := typography.Options{
			FontFace:    summaryFont,
			FontSize:    float64(config.Summary.Size),
			MaxWidth:    680,
			LineSpacing: 1.3,
		}
		if config.Summary.MaxWidth > 0 {
			summaryOpts.MaxWidth = float64(config.Summary.MaxWidth)
		}
		if config.Summary.LineSpacing > 0 {
			summaryOpts.LineSpacing = config.Summary.LineSpacing
		}
		summaryX := subtitleX
		if config.Summary.X > 0 {
			summaryX = float64(config.Summary.X)
		}
		summaryY := subtitleY + 46
		if config.Summary.Y > 0 {
			summaryY = float64(config.Summary.Y)
		}
		if err := summaryEngine.RenderText(config.Summary.Text, summaryX, summaryY, summaryOpts); err != nil {
			log.Printf("Warning: failed to render summary: %v", err)
		}
	}

	// 6. Export
	outputPath := config.Output.File
	if outputPath == "" {
		outputPath = "output.png"
	}

	return export.SavePNG(dc, outputPath)
}

func buildConfig(opts RenderOptions) (*TemplateConfig, error) {
	if opts.ConfigPath != "" {
		config, err := LoadConfig(opts.ConfigPath)
		if err != nil {
			return nil, err
		}
		applyRenderOptions(config, opts)
		return config, nil
	}

	config := &TemplateConfig{
		Canvas: CanvasConfig{Width: 1200, Height: 630},
		Output: OutputConfig{File: "output.png"},
		Theme: ThemeConfig{
			BackgroundImage: "",
			Accent:          "#00E5FF",
			PrimaryText:     "#FFFFFF",
			SecondaryText:   "#A78BFA",
		},
		Layout:   LayoutConfig{Padding: 72},
		Title:    TextConfig{Text: "", Font: "bold.ttf", Size: 80, MaxWidth: 760, LineSpacing: 1.1},
		Subtitle: TextConfig{Text: "", Font: "regular.ttf", Size: 32, MaxWidth: 760, LineSpacing: 1.2},
		Logo:     LogoConfig{X: 92, Y: 92, Width: 180, Height: 180},
	}
	applyRenderOptions(config, opts)
	return config, nil
}

func calculateSafeArea(width, height int, layout LayoutConfig) image.Rectangle {
	padding := layout.Padding
	if padding <= 0 {
		padding = 72
	}

	x := layout.SafeArea.X
	if x <= 0 {
		x = padding
	}
	y := layout.SafeArea.Y
	if y <= 0 {
		y = padding
	}

	safeWidth := layout.SafeArea.Width
	if safeWidth <= 0 {
		safeWidth = width - (x * 2)
	}
	safeHeight := layout.SafeArea.Height
	if safeHeight <= 0 {
		safeHeight = height - (y * 2)
	}

	if x+safeWidth > width {
		safeWidth = width - x
	}
	if y+safeHeight > height {
		safeHeight = height - y
	}
	if safeWidth < 1 {
		safeWidth = width - x
	}
	if safeHeight < 1 {
		safeHeight = height - y
	}

	return image.Rect(x, y, x+safeWidth, y+safeHeight)
}

func drawImageCover(dc *gg.Context, img image.Image, targetW, targetH float64) {
	srcW := float64(img.Bounds().Dx())
	srcH := float64(img.Bounds().Dy())
	if srcW <= 0 || srcH <= 0 {
		return
	}

	scale := math.Max(targetW/srcW, targetH/srcH)
	scaledW := srcW * scale
	scaledH := srcH * scale
	shiftX := (targetW - scaledW) / 2
	shiftY := (targetH - scaledH) / 2

	dc.Push()
	dc.Translate(shiftX, shiftY)
	dc.Scale(scale, scale)
	dc.DrawImage(img, 0, 0)
	dc.Pop()
}

func drawImageScaled(dc *gg.Context, img image.Image, x, y, targetW, targetH float64) {
	srcW := float64(img.Bounds().Dx())
	srcH := float64(img.Bounds().Dy())
	if srcW <= 0 || srcH <= 0 {
		return
	}

	dc.Push()
	dc.Translate(x, y)
	dc.Scale(targetW/srcW, targetH/srcH)
	dc.DrawImage(img, 0, 0)
	dc.Pop()
}

func resolveAssetPath(path string) string {
	if path == "" {
		return ""
	}
	if filepath.IsAbs(path) {
		return path
	}
	if _, err := os.Stat(path); err == nil {
		return path
	}
	candidates := []string{
		path,
		filepath.Join("assets", "fonts", path),
		filepath.Join("assets", path),
		filepath.Join(".", path),
	}
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	return path
}

func applyRenderOptions(config *TemplateConfig, opts RenderOptions) {
	if opts.Template.Width > 0 {
		config.Canvas.Width = opts.Template.Width
	}
	if opts.Template.Height > 0 {
		config.Canvas.Height = opts.Template.Height
	}
	if opts.Output != "" {
		config.Output.File = opts.Output
	}
	if opts.Title != "" {
		config.Title.Text = opts.Title
	}
	if opts.Subtitle != "" {
		config.Subtitle.Text = opts.Subtitle
	}
	if opts.Logo != "" {
		config.Logo.Path = opts.Logo
	}
	if opts.Background != "" {
		config.Theme.BackgroundImage = opts.Background
	}
	if opts.Theme.Foreground != "" {
		config.Theme.PrimaryText = opts.Theme.Foreground
	}
	if opts.Theme.Accent != "" {
		config.Theme.Accent = opts.Theme.Accent
		config.Theme.SecondaryText = opts.Theme.Accent
	}
}
