package main

import (
	"github.com/gogpu/gg"

	"umbralwatch/internal/menu"
)

// railEntry is one command on the side rail of the globe screen.
type railEntry struct {
	name, blurb string
	icon        func(cc *gg.Context, x, y float64) // centred at x, y
}

const dossiersEntry = "DOSSIERS"

var railEntries = []railEntry{
	{"SCRAMBLE", "Send interceptors after unknown contacts.", iconArrow},
	{"HAVENS", "Found and manage your hidden bases.", iconHexagon},
	{"SIGNALS", "Activity reports and trend lines.", iconWave},
	{dossiersEntry, "Everything the Watch has learned.", iconFolder},
	{"PATRONS", "Who funds the Watch, and how much.", iconCoins},
	{"SYSTEM", "Return to the main menu.", iconPower},
}

// rail tracks which panel is open. The zero value has none.
type rail struct{ open int } // entry index plus one

// press handles a click on entry i and reports whether to leave the globe.
func (r *rail) press(i int) (leave bool) {
	switch {
	case i == len(railEntries)-1:
		r.open = 0
		return true
	case r.open == i+1:
		r.open = 0
	default:
		r.open = i + 1
	}
	return false
}

// close shuts the open panel and reports whether there was one.
func (r *rail) close() bool {
	was := r.open != 0
	r.open = 0
	return was
}

func (r *rail) panel() (railEntry, bool) {
	if r.open == 0 {
		return railEntry{}, false
	}
	return railEntries[r.open-1], true
}

const (
	railX, railY = 20.0, 128.0
	railW, railH = 164.0, 46.0
	railGap      = 9.0
)

func railButtons() []menu.Rect {
	rects := make([]menu.Rect, len(railEntries))
	for i := range rects {
		rects[i] = menu.Rect{X: railX, Y: railY + float64(i)*(railH+railGap), W: railW, H: railH}
	}
	return rects
}

func panelRect() menu.Rect {
	return menu.Rect{X: railX + railW + 14, Y: railY, W: 300, H: 130}
}

// chamfer traces a box with two cut corners.
func chamfer(cc *gg.Context, r menu.Rect) {
	const cut = 12.0
	cc.MoveTo(r.X+cut, r.Y)
	cc.LineTo(r.X+r.W, r.Y)
	cc.LineTo(r.X+r.W, r.Y+r.H-cut)
	cc.LineTo(r.X+r.W-cut, r.Y+r.H)
	cc.LineTo(r.X, r.Y+r.H)
	cc.LineTo(r.X, r.Y+cut)
	cc.ClosePath()
}

func box(cc *gg.Context, r menu.Rect, lit bool) {
	chamfer(cc, r)
	if lit {
		cc.SetRGBA(0.08, 0.36, 0.44, 0.94)
	} else {
		cc.SetRGBA(0.03, 0.08, 0.12, 0.82)
	}
	_ = cc.Fill()
	chamfer(cc, r)
	cc.SetLineWidth(1.2)
	if lit {
		cc.SetRGBA(1, 0.62, 0.28, 1)
	} else {
		cc.SetRGBA(0.2, 0.55, 0.65, 0.7)
	}
	_ = cc.Stroke()
}

// draw paints the rail and the open panel. hover is a button index or -1.
func (r *rail) draw(cc *gg.Context, f fonts, hover int) {
	for i, rect := range railButtons() {
		lit := i == hover || r.open == i+1
		box(cc, rect, lit)
		cc.SetRGBA(1, 0.62, 0.28, 1)
		cc.SetLineWidth(2)
		railEntries[i].icon(cc, rect.X+28, rect.Y+rect.H/2)
		cc.SetFont(f.small)
		cc.SetRGBA(0.86, 0.95, 1, 1)
		cc.DrawStringAnchored(railEntries[i].name, rect.X+54, rect.Y+rect.H/2, 0, 0.5)
	}

	e, open := r.panel()
	if !open {
		return
	}
	p := panelRect()
	box(cc, p, false)
	cc.SetFont(f.item)
	cc.SetRGBA(0.88, 0.97, 1, 1)
	cc.DrawString(e.name, p.X+18, p.Y+34)
	cc.SetFont(f.small)
	cc.SetRGBA(0.7, 0.83, 0.87, 1)
	cc.DrawString(e.blurb, p.X+18, p.Y+66)
	cc.SetRGBA(1, 0.62, 0.28, 1)
	cc.DrawString("Not built yet. Esc closes.", p.X+18, p.Y+104)
}

// Icons, about 18 points across.

func polyline(cc *gg.Context, x, y float64, pts ...float64) {
	cc.MoveTo(x+pts[0], y+pts[1])
	for i := 2; i < len(pts); i += 2 {
		cc.LineTo(x+pts[i], y+pts[i+1])
	}
	_ = cc.Stroke()
}

func iconArrow(cc *gg.Context, x, y float64) {
	polyline(cc, x, y, -8, 8, 0, -9, 8, 8, 0, 3, -8, 8)
}

func iconHexagon(cc *gg.Context, x, y float64) {
	polyline(cc, x, y, 0, -9, 8, -4.5, 8, 4.5, 0, 9, -8, 4.5, -8, -4.5, 0, -9)
	polyline(cc, x, y, -3, 3, 0, -2, 3, 3)
}

func iconWave(cc *gg.Context, x, y float64) {
	polyline(cc, x, y, -9, 2, -5, 2, -2, -8, 2, 8, 5, -2, 9, -2)
}

func iconFolder(cc *gg.Context, x, y float64) {
	polyline(cc, x, y, -9, 7, -9, -7, -3, -7, 0, -4, 9, -4, 9, 7, -9, 7)
}

func iconCoins(cc *gg.Context, x, y float64) {
	for _, dy := range []float64{-5, 1, 7} {
		polyline(cc, x, y, -8, dy, -4, dy-3, 4, dy-3, 8, dy, 4, dy+1, -4, dy+1, -8, dy)
	}
}

func iconPower(cc *gg.Context, x, y float64) {
	polyline(cc, x, y, -5, -6, -8, -1, -6, 6, 0, 9, 6, 6, 8, -1, 5, -6)
	polyline(cc, x, y, 0, -10, 0, 0)
}
