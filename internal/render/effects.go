package render

import (
	"image/color"

	"github.com/fogleman/gg"
)

type EffectsEngine struct {
	Context *gg.Context
}

func (e *EffectsEngine) ApplyShadow(x, y, w, h, blurRadius float64, shadowColor color.Color) {
	e.Context.Push()

	e.Context.SetColor(shadowColor)

	e.Context.DrawRoundedRectangle(x+5, y+5, w, h, 10)
	e.Context.Fill()

	e.Context.Pop()
}

func (e *EffectsEngine) ApplyBorder(x, y, w, h, thickness float64, borderColor color.Color) {
	e.Context.Push()
	e.Context.SetColor(borderColor)
	e.Context.SetLineWidth(thickness)
	e.Context.DrawRectangle(x, y, w, h)
	e.Context.Stroke()
	e.Context.Pop()
}