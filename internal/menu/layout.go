package menu

// Rect is a button area in logical window coordinates.
type Rect struct{ X, Y, W, H float64 }

// Layout places n buttons in a column on the left side of a w by h window.
func Layout(w, h float64, n int) []Rect {
	bh := min(52, h/float64(n+4))
	gap := bh * 0.25
	bw := min(340, w*0.8)
	x := min(w*0.08, w-bw)
	y := h * 0.42
	if total := float64(n)*(bh+gap) - gap; y+total > h {
		y = h - total
	}
	rects := make([]Rect, n)
	for i := range rects {
		rects[i] = Rect{X: x, Y: y + float64(i)*(bh+gap), W: bw, H: bh}
	}
	return rects
}

// Hit returns the index of the rect containing (x, y), or -1.
func Hit(rects []Rect, x, y float64) int {
	for i, r := range rects {
		if x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H {
			return i
		}
	}
	return -1
}
