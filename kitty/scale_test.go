package kitty

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func TestScale(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 4, 2))
	// Left half red, right half transparent.
	for y := range 2 {
		for x := range 2 {
			src.Set(x, y, color.NRGBA{255, 0, 0, 255})
		}
	}
	got := Scale(src, 2, 1).Pix
	if !bytes.Equal(got, []byte{255, 0, 0, 255, 0, 0, 0, 0}) {
		t.Errorf("down %v", got)
	}
	// The mean: half transparent, the color of the opaque pixel.
	got = Scale(src, 1, 1).Pix
	if !bytes.Equal(got, []byte{255, 0, 0, 127}) {
		t.Errorf("mean %v", got)
	}
	// Up: the nearest.
	if got := Scale(src, 8, 4); got.NRGBAAt(3, 3) != (color.NRGBA{255, 0, 0, 255}) || got.NRGBAAt(4, 0).A != 0 {
		t.Errorf("up %v", got.Pix[:16])
	}
	// A part of an image (bounds not at 0, 0) at its size.
	if got := Scale(src.SubImage(image.Rect(1, 0, 3, 2)), 2, 2); got.NRGBAAt(0, 0).A != 255 || got.NRGBAAt(1, 0).A != 0 {
		t.Errorf("part %v", got.Pix)
	}
}
