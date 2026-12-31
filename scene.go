package main

import (
	"math"

	"github.com/gogpu/g3d"
)

// backdrop is the original 3D scene behind the menu: a faceted monolith ringed
// by drifting shards above a tactical grid.
type backdrop struct {
	scene  *g3d.Scene
	camera *g3d.PerspectiveCamera
	core   *g3d.Node
	ring   *g3d.Node
	shards []*g3d.Node
	time   float64
}

const shardCount = 14

// Camera and object X offset keep the monolith right of the menu column.
const focusX = 2.2

func newBackdrop() *backdrop {
	b := &backdrop{scene: g3d.NewScene(), ring: g3d.NewNode()}
	b.scene.SetBackground(g3d.RGB(0.012, 0.022, 0.035))

	light := func(l any) {
		n := g3d.NewNode()
		n.SetUserData(l)
		b.scene.Add(n)
	}
	light(g3d.NewAmbientLight(g3d.WithLightColor(g3d.RGB(0.5, 0.6, 0.8)), g3d.WithLightIntensity(0.35)))
	sun := g3d.NewDirectionalLight(g3d.WithLightColor(g3d.RGB(0.7, 0.9, 1)), g3d.WithLightIntensity(1.1))
	sun.LightNode().SetRotation(g3d.Euler{X: g3d.Radians(-40), Y: g3d.Radians(-35)})
	b.scene.Add(sun.LightNode())
	rim := g3d.NewDirectionalLight(g3d.WithLightColor(g3d.RGB(1, 0.45, 0.2)), g3d.WithLightIntensity(0.7))
	rim.LightNode().SetRotation(g3d.Euler{X: g3d.Radians(-10), Y: g3d.Radians(120)})
	b.scene.Add(rim.LightNode())

	mesh := func(g g3d.Geometry, color, glow g3d.Color) *g3d.Node {
		return g3d.NewMesh(g, g3d.NewStandardMaterial(
			g3d.WithColor(color), g3d.WithEmissive(glow),
			g3d.WithMetallic(0.6), g3d.WithRoughness(0.35),
		)).MeshNode()
	}

	// Core: a low-segment sphere reads as a cut crystal.
	b.core = mesh(g3d.NewSphereGeometry(0.85, g3d.WithSegments(7, 4)),
		g3d.RGB(0.12, 0.28, 0.34), g3d.RGB(0.0, 0.05, 0.07))
	b.core.SetScale(g3d.Vec3{X: 1, Y: 1.7, Z: 1})
	b.core.SetPosition(g3d.Vec3{X: focusX, Y: 0.4})
	b.scene.Add(b.core)

	b.ring.SetPosition(g3d.Vec3{X: focusX, Y: 0.4})
	shard := g3d.NewBoxGeometry(0.12, 0.42, 0.12)
	for range shardCount {
		n := mesh(shard, g3d.RGB(0.35, 0.3, 0.28), g3d.RGB(0.25, 0.09, 0.01))
		b.ring.Add(n)
		b.shards = append(b.shards, n)
	}
	b.scene.Add(b.ring)

	line := g3d.NewBasicMaterial(g3d.WithColor(g3d.RGB(0.05, 0.22, 0.26)))
	alongX := g3d.NewBoxGeometry(40, 0.012, 0.012)
	alongZ := g3d.NewBoxGeometry(0.012, 0.012, 40)
	for i := -20; i <= 20; i++ {
		x := g3d.NewMesh(alongX, line).MeshNode()
		x.SetPosition(g3d.Vec3{Y: -1.8, Z: float32(i)})
		z := g3d.NewMesh(alongZ, line).MeshNode()
		z.SetPosition(g3d.Vec3{X: float32(i), Y: -1.8})
		b.scene.Add(x)
		b.scene.Add(z)
	}

	b.camera = g3d.NewPerspectiveCamera(50, 16.0/9.0, 0.1, 100)
	b.camera.CameraNode().SetPosition(g3d.Vec3{Y: 0.9, Z: 6.5})
	b.update(0)
	return b
}

// update advances the animation by dt seconds.
func (b *backdrop) update(dt float64) {
	b.time += dt
	t := float32(b.time)
	b.core.SetRotation(g3d.Euler{Y: t * 0.35})
	b.ring.SetRotation(g3d.Euler{X: g3d.Radians(12), Y: -t * 0.18, Z: g3d.Radians(-8)})
	for i, n := range b.shards {
		a := float64(i) / shardCount * 2 * math.Pi
		bob := math.Sin(b.time*1.3+a*3) * 0.14
		n.SetPosition(g3d.Vec3{X: float32(1.9 * math.Cos(a)), Y: float32(bob), Z: float32(1.9 * math.Sin(a))})
		n.SetRotation(g3d.Euler{X: t*0.6 + float32(a), Z: float32(a)})
	}
}
