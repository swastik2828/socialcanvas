package components

import (
	"github.com/fogleman/gg"
	"github.com/swastik2828/socialcanvas/internal/typography" // Fixed import path
)

type Title struct {
	Text    string
	X, Y    float64
	Options typography.Options
}

func (t *Title) Render(dc *gg.Context) error {
	engine := typography.Engine{Context: dc}
	dc.SetHexColor("#FFFFFF")
	return engine.RenderText(t.Text, t.X, t.Y, t.Options)
}