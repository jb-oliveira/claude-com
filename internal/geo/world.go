package geo

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
)

// Land outlines from Natural Earth 1:110m (public domain).
//
//go:embed data/land.geojson
var landJSON []byte

// Terrain classifies a point of the globe.
type Terrain int

const (
	Ocean Terrain = iota
	Land
	Ice
)

type polygon struct {
	rings                          [][][2]float64 // lon, lat
	minLon, minLat, maxLon, maxLat float64
}

// World answers terrain queries.
type World struct{ polygons []polygon }

// LoadWorld parses the embedded land outlines.
func LoadWorld() (*World, error) {
	var doc struct {
		Features []struct {
			Geometry struct {
				Type        string         `json:"type"`
				Coordinates [][][2]float64 `json:"coordinates"`
			} `json:"geometry"`
		} `json:"features"`
	}
	if err := json.Unmarshal(landJSON, &doc); err != nil {
		return nil, fmt.Errorf("parse land outlines: %w", err)
	}
	w := &World{}
	for i, f := range doc.Features {
		if f.Geometry.Type != "Polygon" {
			return nil, fmt.Errorf("feature %d: unexpected geometry %q", i, f.Geometry.Type)
		}
		p := polygon{rings: f.Geometry.Coordinates, minLon: 180, minLat: 90, maxLon: -180, maxLat: -90}
		for _, ring := range p.rings {
			for _, pt := range ring {
				p.minLon, p.maxLon = min(p.minLon, pt[0]), max(p.maxLon, pt[0])
				p.minLat, p.maxLat = min(p.minLat, pt[1]), max(p.maxLat, pt[1])
			}
		}
		w.polygons = append(w.polygons, p)
	}
	return w, nil
}

// contains uses the even-odd rule, so inner rings are holes.
func (p *polygon) contains(lat, lon float64) bool {
	if lon < p.minLon || lon > p.maxLon || lat < p.minLat || lat > p.maxLat {
		return false
	}
	inside := false
	for _, ring := range p.rings {
		for i, j := 0, len(ring)-1; i < len(ring); j, i = i, i+1 {
			a, b := ring[i], ring[j]
			if (a[1] > lat) != (b[1] > lat) && lon < (b[0]-a[0])*(lat-a[1])/(b[1]-a[1])+a[0] {
				inside = !inside
			}
		}
	}
	return inside
}

// At returns the terrain at a latitude and longitude in degrees.
func (w *World) At(lat, lon float64) Terrain {
	for i := range w.polygons {
		if w.polygons[i].contains(lat, lon) {
			greenland := lat > 60 && lon > -55 && lon < -20
			if lat < -60 || lat > 77 || (greenland && lat > 62) {
				return Ice
			}
			return Land
		}
	}
	return Ocean
}

// Mesh is indexed triangle data: position, normal and uv, 8 floats per vertex.
type Mesh struct {
	Vertices []float32
	Indices  []uint32
}

func (m *Mesh) vertex(lat, lon float64) uint32 {
	v := Vector(lat, lon)
	i := uint32(len(m.Vertices) / 8)
	x, y, z := float32(v[0]), float32(v[1]), float32(v[2])
	m.Vertices = append(m.Vertices, x, y, z, x, y, z,
		float32((lon+180)/360), float32((90-lat)/180))
	return i
}

// Sphere builds a unit sphere with equirectangular texture coordinates, using
// cells of the given size in degrees. The size must divide 180.
func Sphere(cell float64) Mesh {
	var m Mesh
	rows, cols := int(math.Round(180/cell)), int(math.Round(360/cell))
	for r := range rows {
		south := -90 + float64(r)*cell
		north := south + cell
		for c := range cols {
			west := -180 + float64(c)*cell
			east := west + cell
			sw, se := m.vertex(south, west), m.vertex(south, east)
			ne, nw := m.vertex(north, east), m.vertex(north, west)
			// Cells touching a pole collapse to one triangle.
			if r > 0 {
				m.Indices = append(m.Indices, sw, se, ne)
			}
			if r < rows-1 {
				m.Indices = append(m.Indices, sw, ne, nw)
			}
		}
	}
	return m
}
