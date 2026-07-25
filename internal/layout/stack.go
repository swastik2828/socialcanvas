package layout

import (
	"github.com/fogleman/gg"
	"github.com/swastik2828/socialcanvas/internal/components"
)


type StackLayout struct {
	Components []components.Component
	Spacing float64
	X, Y float64
}

func NewStack(x, y, spacing float64, comps ...components.Component) *StackLayout {
	return &StackLayout{
		Components: comps,
		Spacing: spacing,
		X: x,
		Y: y,
	}
}

func (s *StackLayout) Render(dc *gg.Context)  error {
	currentY := s.Y
	for _, comp := range s.Components {
		dc.Push()


		err := comp.Render(&dc)
		if err != nil {
			dc.Pop()
			return err
		}

		dc.Pop()
		currentY += s.Spacing
	}
	return nil
}