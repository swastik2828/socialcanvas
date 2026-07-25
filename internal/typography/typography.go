package typography

import "github.com/fogleman/gg"

type Options struct {
	FontFace      string
	FontSize      float64
	Alignment     string
	LetterSpacing float64
	LineSpacing   float64
	Overflow      string
	MaxWidth      float64
}

type Engine struct {
	Context *gg.Context
}

func (te *Engine) RenderText(text string, x, y float64, opts Options) error {
	currentSize := opts.FontSize
	if err := te.Context.LoadFontFace(opts.FontFace, currentSize); err != nil {
		return err
	}

	w, _ := te.Context.MeasureString(text)
	if opts.Overflow == "scale_down" && w > opts.MaxWidth {
		for w > opts.MaxWidth && currentSize > 10 {
			currentSize -= 1
			if err := te.Context.LoadFontFace(opts.FontFace, currentSize); err != nil {
				return err
			}
			w, _ = te.Context.MeasureString(text)
		}
	}

	te.Context.DrawStringWrapped(text, x, y, 0, 0, opts.MaxWidth, opts.LineSpacing, gg.AlignLeft)
	return nil
}