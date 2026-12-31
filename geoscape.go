package main

import (
	"fmt"
	"math"

	"github.com/gogpu/gg"
	"github.com/gogpu/gogpu/input"

	"umbralwatch/internal/geo"
	"umbralwatch/internal/menu"
)

// geoscape is the strategic screen of a running campaign.
type geoscape struct {
	globe *globe
	clock *geo.Clock

	// follow keeps the view fixed to the sun, so the planet spins with game
	// time. Otherwise the planet holds still and the night sweeps across it.
	follow   bool
	lat, lon float64 // view centre; lon is relative to the sun when following
	distance float64

	rail    rail
	library library
	hover   int // rail button under the pointer, or -1

	dragging     bool
	lastX, lastY float32
}

const (
	sunOffset            = 55.0 // degrees east of the sun, so dusk is in view
	minZoom, maxZoom     = 2.0, 6.0
	keyTurn              = 70.0 // degrees per second
	timeButtonW, buttonH = 76.0, 36.0
	buttonGap            = 6.0
)

func newGeoscape(g *globe) *geoscape {
	s := &geoscape{globe: g, clock: geo.NewClock(), follow: true, lat: 20, lon: sunOffset, distance: 3.6, hover: -1}
	s.apply()
	return s
}

// timeButtons places one button per clock speed along the bottom edge.
func timeButtons(w, h float64) []menu.Rect {
	n := float64(len(geo.Speeds))
	x := (w - n*timeButtonW - (n-1)*buttonGap) / 2
	rects := make([]menu.Rect, len(geo.Speeds))
	for i := range rects {
		rects[i] = menu.Rect{X: x + float64(i)*(timeButtonW+buttonGap), Y: h - 74, W: timeButtonW, H: buttonH}
	}
	return rects
}

var speedKeys = []input.Key{input.Key0, input.Key1, input.Key2, input.Key3, input.Key4, input.Key5, input.Key6}

// update handles input and time. It returns false to go back to the menu.
func (s *geoscape) update(dt float64, in *input.State, w, h float64) bool {
	// The dossiers cover the globe and stop the clock while open.
	if s.reading() {
		if s.library.update(in, w) {
			s.rail.close()
		}
		return true
	}

	kb, mouse := in.Keyboard(), in.Mouse()
	if kb.JustPressed(input.KeyEscape) && !s.rail.close() {
		s.dragging = false
		return false
	}

	for i, k := range speedKeys {
		if kb.JustPressed(k) {
			s.clock.SetSpeed(i)
		}
	}
	if kb.JustPressed(input.KeySpace) {
		s.clock.TogglePause()
	}
	if kb.JustPressed(input.KeyF) {
		s.toggleFollow()
	}

	turn := keyTurn * dt * s.distance / maxZoom
	if kb.Pressed(input.KeyLeft) || kb.Pressed(input.KeyA) {
		s.lon -= turn
	}
	if kb.Pressed(input.KeyRight) || kb.Pressed(input.KeyD) {
		s.lon += turn
	}
	if kb.Pressed(input.KeyUp) || kb.Pressed(input.KeyW) {
		s.lat += turn
	}
	if kb.Pressed(input.KeyDown) || kb.Pressed(input.KeyS) {
		s.lat -= turn
	}
	if kb.Pressed(input.KeyQ) {
		s.distance += 2 * dt
	}
	if kb.Pressed(input.KeyE) {
		s.distance -= 2 * dt
	}
	_, scroll := mouse.Scroll()
	s.distance += float64(scroll) * 0.01

	x, y := mouse.Position()
	s.hover = menu.Hit(railButtons(), float64(x), float64(y))
	if mouse.JustPressed(input.MouseButtonLeft) {
		_, panelOpen := s.rail.panel()
		if s.hover >= 0 {
			if s.rail.press(s.hover) {
				s.dragging = false
				return false
			}
		} else if hit := menu.Hit(timeButtons(w, h), float64(x), float64(y)); hit >= 0 {
			s.clock.SetSpeed(hit)
		} else if !panelOpen || menu.Hit([]menu.Rect{panelRect()}, float64(x), float64(y)) < 0 {
			s.dragging = true
			s.lastX, s.lastY = x, y
		}
	}
	if !mouse.Pressed(input.MouseButtonLeft) {
		s.dragging = false
	}
	if s.dragging {
		perPixel := 0.12 * (s.distance - 1) / 2.6
		s.lon -= float64(x-s.lastX) * perPixel
		s.lat += float64(y-s.lastY) * perPixel
		s.lastX, s.lastY = x, y
	}

	s.lat = max(-85, min(85, s.lat))
	s.lon = math.Remainder(s.lon, 360)
	s.distance = max(minZoom, min(maxZoom, s.distance))

	s.clock.Advance(dt)
	s.apply()
	return true
}

// reading reports whether the dossier screen is open.
func (s *geoscape) reading() bool {
	e, open := s.rail.panel()
	return open && e.name == dossiersEntry
}

// toggleFollow switches camera mode without moving the current view.
func (s *geoscape) toggleFollow() {
	_, sunLon := geo.Subsolar(s.clock.Now())
	if s.follow {
		s.lon += sunLon
	} else {
		s.lon -= sunLon
	}
	s.follow = !s.follow
}

// apply pushes clock and view state into the 3D scene.
func (s *geoscape) apply() {
	sunLat, sunLon := geo.Subsolar(s.clock.Now())
	lon := s.lon
	if s.follow {
		lon += sunLon
	}
	s.globe.setSun(sunLat, sunLon)
	s.globe.look(s.lat, lon)
	s.globe.zoom(s.distance)
}

// draw paints the date and time controls over the globe.
func (s *geoscape) draw(cc *gg.Context, f fonts, w, h float64) {
	cc.ClearWithColor(gg.RGBA{})
	if s.reading() {
		s.library.draw(cc, f, w, h)
		return
	}

	now := s.clock.Now()
	cc.SetRGBA(0.04, 0.09, 0.12, 0.78)
	cc.DrawRectangle(20, 20, 250, 92)
	_ = cc.Fill()
	cc.SetFont(f.title)
	cc.SetRGBA(0.88, 0.97, 1, 1)
	cc.DrawString(now.Format("15:04"), 36, 74)
	cc.SetFont(f.small)
	cc.SetRGBA(1, 0.58, 0.25, 1)
	cc.DrawString(fmt.Sprintf("%s UTC", now.Format("Mon 02 Jan 2006")), 38, 100)

	for i, r := range timeButtons(w, h) {
		if i == s.clock.Speed() {
			cc.SetRGBA(0.08, 0.45, 0.52, 0.92)
		} else {
			cc.SetRGBA(0.04, 0.09, 0.12, 0.78)
		}
		cc.DrawRectangle(r.X, r.Y, r.W, r.H)
		_ = cc.Fill()
		cc.SetRGBA(0.85, 0.95, 1, 1)
		cc.DrawStringAnchored(geo.Speeds[i].Label, r.X+r.W/2, r.Y+r.H/2, 0.5, 0.5)
	}

	s.rail.draw(cc, f, s.hover)

	cc.SetFont(f.small)
	mode := "planet turns with time"
	if !s.follow {
		mode = "planet fixed, night moves"
	}
	cc.SetRGBA(0.45, 0.6, 0.65, 1)
	cc.DrawStringAnchored(
		"Drag or arrows: rotate   Scroll or Q/E: zoom   0-6: speed   Space: pause   F: "+mode+"   Esc: menu",
		w/2, h-18, 0.5, 0.5)
}
