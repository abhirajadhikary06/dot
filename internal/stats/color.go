package stats

import (
	"fmt"
	"image/color"
)

// Color records that a colour was used on the canvas. Alpha is ignored so
// different opacities of the same RGB colour count as one palette colour;
// transparent "none" selections do not count.
func Color(c color.NRGBA) {
	if c.A == 0 {
		return
	}
	Count(fmt.Sprintf("color.%02X%02X%02X", c.R, c.G, c.B))
}
