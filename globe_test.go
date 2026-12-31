package main

import (
	"image"
	"math"
	"testing"

	"umbralwatch/internal/geo"
)

func TestViewBringsCentreToCamera(t *testing.T) {
	g := newGlobe()
	for _, c := range [][2]float64{{0, 0}, {35, 120}, {-50, -70}} {
		g.look(c[0], c[1])
		v := geo.Vector(c[0], c[1])
		m := g.spin.WorldMatrix()
		var got [3]float64
		for i := range got {
			got[i] = float64(m[i])*v[0] + float64(m[4+i])*v[1] + float64(m[8+i])*v[2]
		}
		if math.Abs(got[0]) > 1e-5 || math.Abs(got[1]) > 1e-5 || math.Abs(got[2]-1) > 1e-5 {
			t.Errorf("centre %v ends at %v, want +Z", c, got)
		}
	}
}

func TestSunDirectionPointsAtSubsolarPoint(t *testing.T) {
	g := newGlobe()
	g.setSun(23, 90)
	want := geo.Vector(23, 90)
	for i := range want {
		if math.Abs(float64(g.sun[i])-want[i]) > 1e-6 {
			t.Fatalf("sun = %v, want %v", g.sun, want)
		}
	}
}

func TestMipChainHalvesDownToOnePixel(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 8, 4))
	for i := range src.Pix {
		src.Pix[i] = 200
	}
	levels := mipChain(src)
	want := []image.Point{{8, 4}, {4, 2}, {2, 1}, {1, 1}}
	if len(levels) != len(want) {
		t.Fatalf("%d levels, want %d", len(levels), len(want))
	}
	for i, l := range levels {
		if l.Rect.Size() != want[i] || l.Pix[0] != 200 {
			t.Fatalf("level %d is %v value %d", i, l.Rect.Size(), l.Pix[0])
		}
	}
}
