package main

import (
	"github.com/gogpu/gg"
	"github.com/gogpu/gogpu/input"

	"umbralwatch/internal/dossier"
	"umbralwatch/internal/menu"
)

// library is the dossier screen: a list on the left, one page on the right.
type library struct{ current int }

func (l *library) step(dir int) {
	n := len(dossier.Entries)
	l.current = (l.current + dir + n) % n
}

const (
	listX, listW, rowH = 24.0, 200.0, 26.0
	pageX, pageY       = listX + listW + 20, 24.0
)

// libraryRows places one row per entry, leaving a gap for each category title.
func libraryRows() []menu.Rect {
	rects := make([]menu.Rect, len(dossier.Entries))
	y, last := pageY, dossier.Category(-1)
	for i, e := range dossier.Entries {
		if e.Category != last {
			last = e.Category
			y += rowH
		}
		rects[i] = menu.Rect{X: listX, Y: y, W: listW, H: rowH - 2}
		y += rowH
	}
	return rects
}

func closeButton(w float64) menu.Rect {
	return menu.Rect{X: w - 24 - 90, Y: pageY + 12, W: 78, H: 30}
}

// update handles input and reports whether the screen should close.
func (l *library) update(in *input.State, w float64) (closed bool) {
	kb, mouse := in.Keyboard(), in.Mouse()
	if kb.JustPressed(input.KeyEscape) {
		return true
	}
	if kb.JustPressed(input.KeyUp) || kb.JustPressed(input.KeyW) {
		l.step(-1)
	}
	if kb.JustPressed(input.KeyDown) || kb.JustPressed(input.KeyS) {
		l.step(1)
	}
	if mouse.JustPressed(input.MouseButtonLeft) {
		x, y := mouse.Position()
		if i := menu.Hit(libraryRows(), float64(x), float64(y)); i >= 0 {
			l.current = i
		}
		return menu.Hit([]menu.Rect{closeButton(w)}, float64(x), float64(y)) == 0
	}
	return false
}

func (l *library) draw(cc *gg.Context, f fonts, w, h float64) {
	cc.SetRGBA(0.01, 0.025, 0.04, 0.93)
	cc.DrawRectangle(0, 0, w, h)
	_ = cc.Fill()

	rows := libraryRows()
	last := dossier.Category(-1)
	cc.SetFont(f.small)
	for i, e := range dossier.Entries {
		r := rows[i]
		if e.Category != last {
			last = e.Category
			cc.SetRGBA(1, 0.62, 0.28, 1)
			cc.DrawStringAnchored(dossier.CategoryNames[e.Category], r.X, r.Y-rowH/2, 0, 0.5)
		}
		if i == l.current {
			box(cc, r, true)
		}
		cc.SetRGBA(0.86, 0.95, 1, 1)
		cc.DrawStringAnchored(e.Name, r.X+14, r.Y+r.H/2, 0, 0.5)
	}

	e := dossier.Entries[l.current]
	page := menu.Rect{X: pageX, Y: pageY, W: w - pageX - 24, H: h - 2*pageY}
	box(cc, page, false)
	centre := page.X + page.W/2
	drawArtwork(cc, e.ID, centre, page.Y+120, 200)

	textW := min(page.W-48, 520)
	left := centre - textW/2
	cc.SetFont(f.item)
	cc.SetRGBA(0.88, 0.97, 1, 1)
	cc.DrawString(e.Name, left, page.Y+252)
	cc.SetFont(f.small)
	cc.SetRGBA(0.74, 0.86, 0.9, 1)
	cc.DrawStringWrapped(e.Text, left, page.Y+270, 0, 0, textW, 1.4, gg.AlignLeft)

	for i, fact := range e.Facts {
		y := page.Y + 404 + float64(i)*24
		cc.SetRGBA(1, 0.62, 0.28, 1)
		cc.DrawString(fact.Label, left, y)
		cc.SetRGBA(0.88, 0.97, 1, 1)
		cc.DrawString(fact.Value, left+130, y)
	}

	b := closeButton(w)
	box(cc, b, false)
	cc.SetRGBA(0.86, 0.95, 1, 1)
	cc.DrawStringAnchored("Esc  Close", b.X+b.W/2, b.Y+b.H/2, 0.5, 0.5)
}
