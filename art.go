package main

import (
	"math"

	"github.com/gogpu/gg"
)

// Original illustrations for the dossiers, drawn in a 200 by 200 square with
// the origin at its centre.
var artworks = map[string]func(*gg.Context){
	"arclance":    artArcLance,
	"flarecaster": artFlareCaster,
	"tether":      artTether,
	"chime":       artChime,
	"duskweave":   artVest,
	"bulwark":     artRig,
	"lamp":        artHood,
	"nightjar":    artNightjar,
	"packmule":    artPackmule,
	"lookout":     artKite,
	"tallow":      artTallow,
	"hush":        artHush,
	"glasswing":   artGlasswing,
	"cairn":       artCairn,
}

// drawArtwork paints the illustration of id centred at (x, y), size points wide.
func drawArtwork(cc *gg.Context, id string, x, y, size float64) {
	draw, ok := artworks[id]
	if !ok {
		return
	}
	cc.Push()
	cc.Translate(x, y)
	cc.Scale(size/200, size/200)
	draw(cc)
	cc.ClearPath()
	cc.Pop()
}

type tone struct{ r, g, b float64 }

var (
	steel = tone{0.45, 0.55, 0.62}
	dark  = tone{0.13, 0.19, 0.24}
	amber = tone{1, 0.62, 0.28}
	cyan  = tone{0.35, 0.85, 0.95}
	wax   = tone{0.86, 0.82, 0.70}
	red   = tone{0.95, 0.22, 0.16}
)

func paint(cc *gg.Context, t tone, alpha float64) { cc.SetRGBA(t.r, t.g, t.b, alpha) }

// shape fills a closed polygon given as x, y pairs.
func shape(cc *gg.Context, t tone, pts ...float64) {
	cc.MoveTo(pts[0], pts[1])
	for i := 2; i < len(pts); i += 2 {
		cc.LineTo(pts[i], pts[i+1])
	}
	cc.ClosePath()
	paint(cc, t, 1)
	_ = cc.Fill()
}

func disc(cc *gg.Context, t tone, alpha, x, y, rx, ry float64) {
	cc.DrawEllipse(x, y, rx, ry)
	paint(cc, t, alpha)
	_ = cc.Fill()
}

func line(cc *gg.Context, t tone, width float64, pts ...float64) {
	cc.MoveTo(pts[0], pts[1])
	for i := 2; i < len(pts); i += 2 {
		cc.LineTo(pts[i], pts[i+1])
	}
	cc.SetLineWidth(width)
	paint(cc, t, 1)
	_ = cc.Stroke()
}

func artArcLance(cc *gg.Context) {
	line(cc, steel, 12, -75, 70, 35, -40)
	line(cc, dark, 18, -55, 50, -30, 25)
	line(cc, steel, 7, 30, -52, 48, -72)
	line(cc, steel, 7, 47, -35, 72, -48)
	line(cc, cyan, 4, 50, -72, 58, -62, 50, -58, 72, -50)
	line(cc, cyan, 2, 56, -62, 76, -80, 74, -66, 88, -70)
}

func artFlareCaster(cc *gg.Context) {
	shape(cc, steel, -60, -18, 45, -18, 45, 18, -60, 18)
	shape(cc, dark, 45, -26, 70, -26, 70, 26, 45, 26)
	shape(cc, dark, -45, 18, -18, 18, -32, 70, -58, 64)
	line(cc, amber, 5, -40, -6, 30, -6)
	disc(cc, amber, 0.35, 85, 0, 22, 22)
	disc(cc, wax, 1, 85, 0, 8, 8)
}

func artTether(cc *gg.Context) {
	shape(cc, steel, -80, 20, -20, -5, -8, 22, -68, 47)
	shape(cc, dark, -62, 42, -42, 34, -30, 76, -50, 82)
	for i := range 5 {
		f := float64(i)
		line(cc, wax, 2, -10, 6, 80, -80+f*30)
		line(cc, wax, 2, 20+f*15, -20-f*13, 20+f*15, 22+f*9)
	}
	for i := range 5 {
		disc(cc, amber, 1, 80, -80+float64(i)*30, 5, 5)
	}
}

func artChime(cc *gg.Context) {
	cc.DrawRoundedRectangle(-28, -45, 56, 100, 16)
	paint(cc, steel, 1)
	_ = cc.Fill()
	shape(cc, dark, -16, -62, 16, -62, 16, -45, -16, -45)
	line(cc, amber, 6, -28, -12, 28, -12)
	line(cc, amber, 6, -28, 22, 28, 22)
	for _, r := range []float64{50, 68, 86} {
		for _, side := range []float64{0, math.Pi} {
			cc.DrawArc(0, 5, r, side-0.55, side+0.55)
			cc.SetLineWidth(3)
			paint(cc, cyan, 1-r/110)
			_ = cc.Stroke()
		}
	}
}

func artVest(cc *gg.Context) {
	shape(cc, dark, -55, -70, -22, -72, 0, -40, 22, -72, 55, -70, 72, -30, 52, -18, 58, 76, -58, 76, -52, -18, -72, -30)
	line(cc, steel, 3, 0, -40, 0, 76)
	for _, y := range []float64{-5, 20, 45} {
		line(cc, cyan, 2, -48, y, -8, y+8)
		line(cc, cyan, 2, 48, y, 8, y+8)
	}
}

func artRig(cc *gg.Context) {
	shape(cc, steel, -40, -50, 40, -50, 50, 20, 0, 42, -50, 20)
	shape(cc, dark, -20, -80, 20, -80, 24, -52, -24, -52)
	line(cc, amber, 6, -10, -66, 10, -66)
	for _, s := range []float64{-1, 1} {
		shape(cc, steel, s*42, -56, s*85, -46, s*78, -8, s*48, -14)
		line(cc, dark, 16, s*66, -12, s*72, 46)
		line(cc, dark, 20, s*24, 34, s*34, 86)
	}
	disc(cc, amber, 1, 0, -12, 11, 11)
}

func artHood(cc *gg.Context) {
	disc(cc, dark, 1, 0, -5, 62, 70)
	disc(cc, cyan, 0.45, 0, -8, 40, 34)
	shape(cc, steel, -34, 50, 34, 50, 46, 82, -46, 82)
	for i := range 7 {
		a := math.Pi + float64(i)*math.Pi/6
		disc(cc, amber, 1, 56*math.Cos(a), -5+62*math.Sin(a), 6, 6)
	}
}

func artNightjar(cc *gg.Context) {
	shape(cc, dark, 0, -85, 14, -20, 88, 48, 20, 36, 10, 70, -10, 70, -20, 36, -88, 48, -14, -20)
	shape(cc, steel, 0, -72, 8, -18, 0, 10, -8, -18)
	line(cc, cyan, 2, 14, -10, 80, 46)
	line(cc, cyan, 2, -14, -10, -80, 46)
	disc(cc, amber, 0.9, 0, 72, 7, 12)
}

func artPackmule(cc *gg.Context) {
	cc.DrawRoundedRectangle(-62, -22, 124, 52, 22)
	paint(cc, steel, 1)
	_ = cc.Fill()
	for _, x := range []float64{-58, 58} {
		line(cc, dark, 8, x, -22, x, -48)
		disc(cc, cyan, 0.35, x, -52, 42, 7)
		disc(cc, dark, 1, x, -52, 7, 7)
	}
	for _, x := range []float64{-30, -5, 20} {
		disc(cc, dark, 1, x, -2, 8, 8)
	}
	line(cc, dark, 6, -45, 30, -55, 55, -30, 55)
	line(cc, dark, 6, 45, 30, 55, 55, 30, 55)
}

func artKite(cc *gg.Context) {
	shape(cc, steel, -92, -5, 0, -24, 92, -5, 0, -6)
	line(cc, dark, 7, 0, -18, 0, 58)
	shape(cc, dark, -28, 62, 0, 48, 28, 62, 0, 56)
	disc(cc, amber, 1, 0, -16, 7, 7)
	for _, x := range []float64{-55, -30, 30, 55} {
		line(cc, cyan, 3, x-9, -11, x+9, -11)
	}
}

func artTallow(cc *gg.Context) {
	disc(cc, wax, 1, 0, -52, 22, 30)
	cc.MoveTo(-20, -30)
	cc.QuadraticTo(-62, 30, -46, 84)
	cc.QuadraticTo(-20, 66, -6, 86)
	cc.QuadraticTo(16, 62, 46, 84)
	cc.QuadraticTo(60, 24, 20, -30)
	cc.ClosePath()
	paint(cc, wax, 1)
	_ = cc.Fill()
	disc(cc, dark, 1, -8, -56, 5, 9)
	disc(cc, dark, 1, 11, -50, 4, 6)
	disc(cc, wax, 1, -34, 40, 7, 20)
}

func artHush(cc *gg.Context) {
	for i, x := range []float64{-34, 0, 34} {
		cc.MoveTo(x-30, -20)
		cc.QuadraticTo(x, -100+float64(i%2)*-12, x+30, -20)
		cc.QuadraticTo(x+4, 30, x+18, 80)
		cc.QuadraticTo(x-14, 40, x-30, -20)
		cc.ClosePath()
		paint(cc, steel, 0.35)
		_ = cc.Fill()
	}
	for _, p := range [][2]float64{{-18, -38}, {6, -48}, {20, -28}, {-2, -22}, {-30, -16}} {
		disc(cc, cyan, 0.3, p[0], p[1], 10, 10)
		disc(cc, cyan, 1, p[0], p[1], 3.5, 3.5)
	}
}

func artGlasswing(cc *gg.Context) {
	for _, s := range []float64{-1, 1} {
		disc(cc, cyan, 0.3, s*48, -26, 46, 20)
		disc(cc, cyan, 0.22, s*40, 18, 34, 14)
		line(cc, cyan, 1.5, s*8, -12, s*88, -34)
		line(cc, cyan, 1.5, s*8, -8, s*70, 24)
		line(cc, dark, 4, s*8, 20, s*30, 52, s*24, 76)
	}
	disc(cc, steel, 1, 0, -26, 16, 16)
	disc(cc, steel, 1, 0, 14, 11, 34)
	disc(cc, red, 1, -7, -30, 4, 4)
	disc(cc, red, 1, 7, -30, 4, 4)
}

func artCairn(cc *gg.Context) {
	disc(cc, red, 0.3, 0, -4, 38, 38)
	disc(cc, amber, 1, 0, -4, 13, 13)
	shape(cc, steel, -28, -74, 14, -82, 28, -52, -18, -46)
	shape(cc, dark, -52, -34, -20, -30, -16, 8, -46, 14)
	shape(cc, dark, 22, -36, 56, -26, 48, 12, 18, 6)
	shape(cc, steel, -34, 30, 36, 26, 44, 52, -40, 56)
	shape(cc, dark, -40, 62, -8, 62, -12, 88, -46, 88)
	shape(cc, dark, 10, 62, 42, 62, 48, 88, 14, 88)
}
