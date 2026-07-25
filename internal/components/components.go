package components

import "github.com/fogleman/gg"


type Component interface {
	Render(dc **gg.Context) error
}