package render

import (
	"fmt"
	"image/color"
	"path/filepath"

	"github.com/fogleman/gg"
	"github.com/swastik2828/socialcanvas/internal/models"
)

type RenderOptions struct {
	Title      string
	Subtitle   string
	Author     string
	Template   models.Template
	Theme      models.Theme
	Logo       string
	Background string
	Output     string
}

// parseHexColor converts a hex string (e.g., "#1A0B2E") into a color.Color object
// parseHexColor securely parses hex to color.Color
func parseHexColor(hex string) color.Color {
	c := color.RGBA{A: 255}
	if len(hex) > 0 && hex[0] == '#' {
		hex = hex[1:]
	}
	if len(hex) == 6 {
		fmt.Sscanf(hex, "%02x%02x%02x", &c.R, &c.G, &c.B)
	} else if len(hex) == 8 {
		fmt.Sscanf(hex, "%02x%02x%02x%02x", &c.R, &c.G, &c.B, &c.A)
	}
	return c
}

func GenerateImage(opts RenderOptions) error {
	w := float64(opts.Template.Width)
	h := float64(opts.Template.Height)
	dc := gg.NewContext(int(w), int(h))

	// --- 1. GRADIENT BACKGROUND ---
	grad := gg.NewLinearGradient(0, 0, w, h)
	grad.AddColorStop(0, parseHexColor(opts.Theme.Background))
	grad.AddColorStop(1, parseHexColor(opts.Theme.Background2))
	dc.SetFillStyle(grad)
	dc.DrawRectangle(0, 0, w, h)
	dc.Fill()

	// Optional Custom Background Image
	if opts.Background != "" {
		bgImg, err := gg.LoadImage(opts.Background)
		if err == nil {
			dc.DrawImageAnchored(bgImg, int(w)/2, int(h)/2, 0.5, 0.5)
			// Heavy dark overlay to ensure the neon/glass effect stands out
			dc.SetRGBA(0, 0, 0, 0.7)
			dc.DrawRectangle(0, 0, w, h)
			dc.Fill()
		}
	}

	// --- 2. GLASSMORPHIC CARD OVERLAY ---
	cardMargin := 60.0
	cardWidth := w - (cardMargin * 2)
	cardHeight := h - (cardMargin * 2)
	
	// Inner semi-transparent fill (The "Glass")
	dc.SetRGBA(1, 1, 1, 0.03) // Very faint white
	dc.DrawRoundedRectangle(cardMargin, cardMargin, cardWidth, cardHeight, 24)
	dc.Fill()

	// Thin glowing border for the card
	dc.SetHexColor(opts.Theme.Accent)
	dc.SetLineWidth(2)
	dc.DrawRoundedRectangle(cardMargin, cardMargin, cardWidth, cardHeight, 24)
	dc.Stroke()

	// --- 3. NEON GLOW ACCENT ---
	
	// SAFE EXTRACT: Get RGB values without type asserting
	accent := parseHexColor(opts.Theme.Accent)
	r, g, b, _ := accent.RGBA()
	
	// Convert from 16-bit color space (which .RGBA() returns) back to 8-bit
	dc.SetRGBA255(int(r>>8), int(g>>8), int(b>>8), 30) 
	
	dc.SetLineWidth(15)
	dc.DrawLine(cardMargin, cardMargin+80, cardMargin, cardMargin+200)
	dc.Stroke()

	// Sharp solid accent line over the glow
	dc.SetHexColor(opts.Theme.Accent)
	dc.SetLineWidth(4)
	dc.DrawLine(cardMargin, cardMargin+80, cardMargin, cardMargin+200)
	dc.Stroke()

	// --- 4. TYPOGRAPHY & TEXT ---
	// --- 4. TYPOGRAPHY & TEXT ---
	textMargin := cardMargin + 60
	maxWidth := cardWidth - 120
	currentY := cardMargin + 100

	fontPathBold := filepath.Join("assets", "fonts", "bold.ttf")
	fontPathRegular := filepath.Join("assets", "fonts", "regular.ttf")

	// Title
	if err := dc.LoadFontFace(fontPathBold, 80); err != nil {
		fmt.Printf("⚠️ WARNING: Could not load bold font: %v\n(Please place bold.ttf in assets/fonts/)\n", err)
	}
	// We draw the text even if the font failed to load (it will just be tiny)
	dc.SetHexColor(opts.Theme.Foreground)
	dc.DrawStringWrapped(opts.Title, textMargin, currentY, 0, 0, maxWidth, 1.15, gg.AlignLeft)
	
	lines := float64((len(opts.Title) * 45) / int(maxWidth))
	if lines < 1 { lines = 1 }
	currentY += (lines * 92) + 50 

	// Subtitle 
	if opts.Subtitle != "" {
		if err := dc.LoadFontFace(fontPathRegular, 40); err != nil {
			fmt.Printf("⚠️ WARNING: Could not load regular font: %v\n", err)
		}
		dc.SetHexColor(opts.Theme.Accent)
		dc.DrawStringWrapped(opts.Subtitle, textMargin, currentY, 0, 0, maxWidth, 1.3, gg.AlignLeft)
	}

	// Author / Branding at the bottom
	if opts.Author != "" {
		if err := dc.LoadFontFace(fontPathRegular, 28); err != nil {
			// Fallback warning
		}
		dc.SetRGBA(1, 1, 1, 0.6) 
		authorText := fmt.Sprintf("%s", opts.Author)
		dc.DrawStringAnchored(authorText, w-(cardMargin+40), h-(cardMargin+40), 1, 1)
	}

	// --- 5. LOGO ---
	if opts.Logo != "" {
		logoImg, err := gg.LoadImage(opts.Logo)
		if err == nil {
			b := logoImg.Bounds()
			logoX := w - (cardMargin + 40) - float64(b.Dx())
			logoY := cardMargin + 40
			dc.DrawImage(logoImg, int(logoX), int(logoY))
		}
	}

	return dc.SavePNG(opts.Output)
}