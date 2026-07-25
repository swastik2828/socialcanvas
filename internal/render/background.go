package render

import (
	"fmt"
	"image/color"

	"github.com/fogleman/gg"
	"github.com/swastik2828/socialcanvas/internal/theme"
)

// parseHexColor converts a hex string (e.g., "#RRGGBB" or "#RGB") to color.RGBA
func parseHexColor(s string) color.RGBA {
	var r, g, b uint8
	if len(s) > 0 && s[0] == '#' {
		s = s[1:]
	}
	if len(s) == 6 {
		fmt.Sscanf(s, "%02x%02x%02x", &r, &g, &b)
	} else if len(s) == 3 {
		fmt.Sscanf(s, "%1x%1x%1x", &r, &g, &b)
		r *= 17
		g *= 17
		b *= 17
	}
	return color.RGBA{R: r, G: g, B: b, A: 255}
}

func RenderBackground(dc *gg.Context, width, height int, bg theme.Background) {
	if len(bg.Gradient) == 0 {
		dc.SetHexColor("#0F172A")
		dc.Clear()
		return
	}

	if len(bg.Gradient) == 1 {
		dc.SetHexColor(bg.Gradient[0])
		dc.Clear()
		return
	}

	grad := gg.NewLinearGradient(0, 0, 0, float64(height))
	
	// Fixed: Use our custom parser instead of gg.ParseHexColor
	c1 := parseHexColor(bg.Gradient[0])
	c2 := parseHexColor(bg.Gradient[len(bg.Gradient)-1])

	grad.AddColorStop(0, c1)
	grad.AddColorStop(1, c2)

	dc.SetFillStyle(grad)
	dc.DrawRectangle(0, 0, float64(width), float64(height))
	dc.Fill()
}