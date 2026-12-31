// Command umbralwatch is an original squad tactics game. It has a main menu and
// the strategic globe so far.
package main

import (
	"log"

	"github.com/gogpu/g3d"
	"github.com/gogpu/gg"
	_ "github.com/gogpu/gg/gpu" // GPU accelerated 2D
	"github.com/gogpu/gg/integration/ggcanvas"
	"github.com/gogpu/gogpu"
	"github.com/gogpu/gogpu/input"
	"github.com/gogpu/wgpu"

	"umbralwatch/internal/menu"
)

func main() {
	face, err := loadFonts()
	if err != nil {
		log.Fatal(err)
	}

	app := gogpu.NewApp(gogpu.DefaultConfig().
		WithTitle("Umbral Watch").
		WithSize(1280, 720).
		WithMinSize(800, 560).
		WithContinuousRender(true))

	m := menu.New()
	bg := newBackdrop()
	globe := newGlobe()
	var campaign *geoscape // nil until a campaign starts
	inGeoscape := false
	var renderer *g3d.Renderer
	var canvas *ggcanvas.Canvas
	var lastX, lastY float32

	app.OnUpdate(func(dt float64) {
		if inGeoscape {
			w, h := app.Size()
			inGeoscape = campaign.update(dt, app.Input(), float64(w), float64(h))
			return
		}
		if m.Motion() {
			bg.update(dt)
		}

		in := app.Input()
		kb, mouse := in.Keyboard(), in.Mouse()
		var action menu.Action
		switch {
		case kb.JustPressed(input.KeyUp) || kb.JustPressed(input.KeyW):
			m.Move(-1)
		case kb.JustPressed(input.KeyDown) || kb.JustPressed(input.KeyS):
			m.Move(1)
		case kb.JustPressed(input.KeyEnter) || kb.JustPressed(input.KeyNumpadEnter) || kb.JustPressed(input.KeySpace):
			action = m.Activate()
		case kb.JustPressed(input.KeyEscape):
			m.Back()
		}

		w, h := app.Size()
		x, y := mouse.Position()
		hit := menu.Hit(menu.Layout(float64(w), float64(h), len(m.Items())), float64(x), float64(y))
		// Hover only when the pointer moves, so it does not fight the keyboard.
		if x != lastX || y != lastY {
			lastX, lastY = x, y
			m.Select(hit)
		}
		if hit >= 0 && mouse.JustPressed(input.MouseButtonLeft) && !m.Items()[hit].Disabled {
			m.Select(hit)
			action = m.Activate()
		}

		switch action {
		case menu.ActionStartCampaign:
			campaign, inGeoscape = newGeoscape(globe), true
		case menu.ActionQuit:
			app.Quit()
		case menu.ActionToggleFullscreen:
			app.ToggleFullscreen()
		}
	})

	app.OnDraw(func(dc *gogpu.Context) {
		fbW, fbH := dc.FramebufferSize()
		view := dc.SurfaceView()
		if fbW <= 0 || fbH <= 0 || view == nil {
			return
		}
		if renderer == nil {
			if renderer, err = g3d.NewRenderer(app.GPUContextProvider()); err != nil {
				log.Fatalf("3D renderer: %v", err)
			}
		}
		w, h := dc.Size()
		if canvas == nil {
			if canvas, err = ggcanvas.New(app.GPUContextProvider(), w, h); err != nil {
				log.Fatalf("2D canvas: %v", err)
			}
		}

		renderer.SetSize(uint32(fbW), uint32(fbH))
		if inGeoscape {
			// g3d has no texture support, so the Earth has its own pipeline.
			provider := app.GPUContextProvider()
			globe.camera.SetAspect(float32(fbW) / float32(fbH))
			if err := globe.render(wgpu.DeviceFromHandle(provider.Device()), provider.SurfaceFormat(), view); err != nil {
				log.Fatalf("render globe: %v", err)
			}
		} else {
			bg.camera.SetAspect(float32(fbW) / float32(fbH))
			if err := renderer.Render(bg.scene, bg.camera, view); err != nil {
				log.Printf("render scene: %v", err)
			}
		}
		dc.MarkPreserveContent() // keep the 3D pass under the menu

		if err := canvas.Draw(func(cc *gg.Context) {
			if inGeoscape {
				campaign.draw(cc, face, float64(w), float64(h))
				return
			}
			drawOverlay(cc, face, m, float64(w), float64(h))
		}); err != nil {
			log.Printf("draw menu: %v", err)
		}
		if err := canvas.Render(dc.RenderTarget()); err != nil {
			log.Printf("render menu: %v", err)
		}
	})

	app.OnClose(func() {
		gg.CloseAccelerator()
		if canvas != nil {
			_ = canvas.Close()
		}
		globe.close()
		if renderer != nil {
			renderer.Release()
		}
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
