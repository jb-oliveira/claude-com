package main

import (
	"fmt"

	"github.com/gogpu/gg"
	"github.com/gogpu/gg/text"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"

	"umbralwatch/internal/menu"
)

type fonts struct{ title, item, small text.Face }

func loadFonts() (fonts, error) {
	bold, err := text.NewFontSource(gobold.TTF)
	if err != nil {
		return fonts{}, fmt.Errorf("load bold font: %w", err)
	}
	regular, err := text.NewFontSource(goregular.TTF)
	if err != nil {
		return fonts{}, fmt.Errorf("load regular font: %w", err)
	}
	return fonts{title: bold.Face(54), item: bold.Face(20), small: regular.Face(14)}, nil
}

// drawOverlay paints the title and buttons on top of the 3D scene.
func drawOverlay(cc *gg.Context, f fonts, m *menu.Menu, w, h float64) {
	// The canvas keeps its pixels between frames, so start transparent.
	cc.ClearWithColor(gg.RGBA{})

	left := min(w*0.08, w-min(340, w*0.8))

	cc.SetFont(f.title)
	cc.SetRGBA(0.88, 0.97, 1, 1)
	cc.DrawString("UMBRAL WATCH", left, h*0.24)
	cc.SetFont(f.small)
	cc.SetRGBA(1, 0.58, 0.25, 1)
	cc.DrawString("THEY ARRIVE AFTER DARK", left+3, h*0.24+28)

	items := m.Items()
	cc.SetFont(f.item)
	for i, r := range menu.Layout(w, h, len(items)) {
		selected := i == m.Selected()
		if selected {
			cc.SetRGBA(0.08, 0.45, 0.52, 0.85)
		} else {
			cc.SetRGBA(0.04, 0.09, 0.12, 0.72)
		}
		cc.DrawRectangle(r.X, r.Y, r.W, r.H)
		_ = cc.Fill()
		if selected {
			cc.SetRGBA(1, 0.58, 0.25, 1)
			cc.DrawRectangle(r.X, r.Y, 4, r.H)
			_ = cc.Fill()
		}
		switch {
		case items[i].Disabled:
			cc.SetRGBA(0.4, 0.47, 0.5, 1)
		case selected:
			cc.SetRGBA(1, 1, 1, 1)
		default:
			cc.SetRGBA(0.7, 0.83, 0.87, 1)
		}
		cc.DrawStringAnchored(items[i].Label, r.X+22, r.Y+r.H/2, 0, 0.5)
	}

	cc.SetFont(f.small)
	cc.SetRGBA(0.45, 0.6, 0.65, 1)
	cc.DrawString("Arrows or W/S to move, Enter to select, Esc to go back", left, h-24)
}
