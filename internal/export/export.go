package export

import (
	"fmt"

	"github.com/fogleman/gg"
)

func SavePNG(dc *gg.Context, path string) error {
	if err := dc.SavePNG(path); err != nil {
		return fmt.Errorf("failed to export PNG to %s: %w", path, err)
	}
	return nil
}