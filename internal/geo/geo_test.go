package geo

import (
	"math"
	"testing"
	"time"
)

func near(t *testing.T, name string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("%s = %.3f, want %.3f ± %.3f", name, got, want, tol)
	}
}

func TestClockAdvancesBySpeed(t *testing.T) {
	c := NewClock()
	start := c.Now()
	c.Advance(2) // starts at 1 minute per second
	if got := c.Now().Sub(start); got != 2*time.Minute {
		t.Fatalf("advanced %v, want 2m", got)
	}
}

func TestClockPauseAndResume(t *testing.T) {
	c := NewClock()
	c.SetSpeed(4)
	c.TogglePause()
	start := c.Now()
	c.Advance(10)
	if c.Now() != start || c.Speed() != 0 {
		t.Fatal("paused clock moved")
	}
	c.TogglePause()
	if c.Speed() != 4 {
		t.Fatalf("resumed at %d, want 4", c.Speed())
	}
}

func TestClockIgnoresBadSpeed(t *testing.T) {
	c := NewClock()
	for _, s := range []int{-1, len(Speeds)} {
		c.SetSpeed(s)
		if c.Speed() != 2 {
			t.Fatalf("SetSpeed(%d) changed speed to %d", s, c.Speed())
		}
	}
}

func TestSubsolarPoint(t *testing.T) {
	at := func(m time.Month, d, h int) (float64, float64) {
		return Subsolar(time.Date(2031, m, d, h, 0, 0, 0, time.UTC))
	}
	lat, lon := at(time.March, 21, 12)
	near(t, "equinox lat", lat, 0, 1.5)
	near(t, "noon lon", lon, 0, 0.001)
	lat, _ = at(time.June, 21, 12)
	near(t, "june lat", lat, 23.44, 0.1)
	lat, _ = at(time.December, 21, 12)
	near(t, "december lat", lat, -23.44, 0.1)
	_, lon = at(time.March, 21, 18)
	near(t, "18h lon", lon, -90, 0.001)
	_, lon = at(time.March, 21, 6)
	near(t, "06h lon", lon, 90, 0.001)
}

func TestVector(t *testing.T) {
	for _, c := range []struct {
		lat, lon float64
		want     [3]float64
	}{
		{0, 0, [3]float64{0, 0, 1}},
		{0, 90, [3]float64{1, 0, 0}},
		{90, 0, [3]float64{0, 1, 0}},
	} {
		got := Vector(c.lat, c.lon)
		for i := range got {
			near(t, "vector", got[i], c.want[i], 1e-9)
		}
	}
}

func TestTerrain(t *testing.T) {
	w, err := LoadWorld()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name     string
		lat, lon float64
		want     Terrain
	}{
		{"Brasilia", -15.8, -47.9, Land},
		{"Siberia", 62, 100, Land},
		{"Australia", -25, 134, Land},
		{"mid Atlantic", 0, -30, Ocean},
		{"mid Pacific", 0, -140, Ocean},
		{"Greenland", 75, -40, Ice},
		{"Antarctica", -80, 30, Ice},
	} {
		if got := w.At(c.lat, c.lon); got != c.want {
			t.Errorf("%s = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestSphereFacesOutwardAndMapsTexture(t *testing.T) {
	m := Sphere(4)
	pos := func(i uint32) [3]float64 {
		v := m.Vertices[i*8:]
		return [3]float64{float64(v[0]), float64(v[1]), float64(v[2])}
	}
	for k := 0; k < len(m.Indices); k += 3 {
		a, b, c := pos(m.Indices[k]), pos(m.Indices[k+1]), pos(m.Indices[k+2])
		u := [3]float64{b[0] - a[0], b[1] - a[1], b[2] - a[2]}
		v := [3]float64{c[0] - a[0], c[1] - a[1], c[2] - a[2]}
		n := [3]float64{u[1]*v[2] - u[2]*v[1], u[2]*v[0] - u[0]*v[2], u[0]*v[1] - u[1]*v[0]}
		if n[0]*(a[0]+b[0]+c[0])+n[1]*(a[1]+b[1]+c[1])+n[2]*(a[2]+b[2]+c[2]) <= 0 {
			t.Fatalf("triangle %d faces inward or is degenerate", k/3)
		}
	}
	// 90 by 45 cells: two triangles each, one in the pole rows.
	if got, want := len(m.Indices)/3, 90*45*2-2*90; got != want {
		t.Fatalf("triangles = %d, want %d", got, want)
	}
	// Equirectangular map: u goes west to east, v goes north to south.
	for i := 0; i < len(m.Vertices); i += 8 {
		x, y, z, u, v := m.Vertices[i], m.Vertices[i+1], m.Vertices[i+2], m.Vertices[i+6], m.Vertices[i+7]
		lat := 90 - float64(v)*180
		lon := float64(u)*360 - 180
		want := Vector(lat, lon)
		near(t, "x", float64(x), want[0], 1e-5)
		near(t, "y", float64(y), want[1], 1e-5)
		near(t, "z", float64(z), want[2], 1e-5)
	}
}
