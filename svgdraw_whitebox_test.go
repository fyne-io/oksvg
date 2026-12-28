// Copyright 2018 The oksvg Authors. All rights reserved.
// created: 2018 by S.R.Wiley
package oksvg

import (
	"image"
	"strings"
	"testing"

	"github.com/srwiley/rasterx"
)

func TestReadFloat(t *testing.T) {
	c := new(PathCursor)

	fStr := "23.4.56"
	c.ReadFloat(fStr)
	if len(c.points) != 2 || c.points[0] != 23.4 || c.points[1] != 0.56 {
		t.Error("read float failed", fStr, c.points)
	}

	c.points = nil

	fStr = "23.4"
	c.ReadFloat(fStr)
	if len(c.points) != 1 || c.points[0] != 23.4 {
		t.Error("read float failed", fStr)
	}
	c.points = nil

	fStr = "23"
	c.ReadFloat(fStr)
	if len(c.points) != 1 || c.points[0] != 23.0 {
		t.Error("read float failed", fStr, c.points)
	}

	c.points = nil
	fStr = ".4"
	c.ReadFloat(fStr)
	if len(c.points) != 1 || c.points[0] != 0.4 {
		t.Error("read float failed", fStr, c.points)
	}

	c.points = nil
	fStr = "23.4.56.67.32"
	c.ReadFloat(fStr)
	if len(c.points) != 4 || c.points[0] != 23.4 || c.points[1] != 0.56 ||
		c.points[2] != 0.67 || c.points[3] != 0.32 {
		t.Error("read float failed", fStr, c.points)
	}
}

func TestReadIconStream_GradientDefinedAfterUse(t *testing.T) {
	const svg = `<svg width="10" height="10" viewBox="0 0 10 10" xmlns="http://www.w3.org/2000/svg">
<path d="M0 0H10V10H0Z" fill="url(#later)"/>
<defs>
<linearGradient id="later" x1="0" y1="0" x2="10" y2="0" gradientUnits="userSpaceOnUse">
<stop offset="0" stop-color="#ff0000"/>
<stop offset="1" stop-color="#0000ff"/>
</linearGradient>
</defs>
</svg>`

	icon, err := ReadIconStream(strings.NewReader(svg), StrictErrorMode)
	if err != nil {
		t.Fatal(err)
	}
	if len(icon.SVGPaths) != 1 {
		t.Fatalf("expected 1 path, got %d", len(icon.SVGPaths))
	}
	grad, ok := icon.SVGPaths[0].fillerColor.(rasterx.Gradient)
	if !ok {
		t.Fatalf("expected a gradient fill, got %T", icon.SVGPaths[0].fillerColor)
	}
	if len(grad.Stops) != 2 {
		t.Fatalf("expected 2 gradient stops, got %d", len(grad.Stops))
	}
}

func TestDraw_StrokeScalesWithTarget(t *testing.T) {
	const svg = `<svg viewBox="0 0 10 10" xmlns="http://www.w3.org/2000/svg">
<path d="M0 5H10" fill="none" stroke="#000000" stroke-width="4"/>
</svg>`

	icon, err := ReadIconStream(strings.NewReader(svg))
	if err != nil {
		t.Fatal(err)
	}

	const size = 100
	icon.SetTarget(0, 0, size, size)
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	scanner := rasterx.NewScannerGV(size, size, img, img.Bounds())
	icon.Draw(rasterx.NewDasher(size, size, scanner), 1)

	covered := 0
	for y := 0; y < size; y++ {
		if img.RGBAAt(size/2, y).A > 0x7f {
			covered++
		}
	}
	if covered != 40 {
		t.Error("a stroke 4 wide in a 10 high view should cover 40 of 100 rows, got", covered)
	}
}
