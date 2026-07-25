package components

import (
	"fmt"

	"github.com/fogleman/gg"
	"github.com/swastik2828/socialcanvas/internal/asset"
)

type Image struct {
	Path string
	X, Y float64
	Width int
	Height int
	Manager *asset.Manager
}

func (i *Image) Render(dc *gg.Context) error {
	if i.Manager == nil {
		return fmt.Errorf("asset manager is required for i,age components")
	}

	img, err := i.Manager.LoadImage(i.Path)
	if err != nil {
		return err
	}

	dc.DrawImage(img, int(i.X), int(i.Y))

	return nil
}