package main

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"fmt"
	"image"
	"image/jpeg"
	"math"

	"github.com/gogpu/g3d"
	"github.com/gogpu/gputypes"
	"github.com/gogpu/wgpu"
	"golang.org/x/image/draw"

	"umbralwatch/internal/geo"
)

// Earth maps from NASA (Blue Marble and Black Marble), equirectangular.
var (
	//go:embed assets/earth_day.jpg
	dayJPEG []byte
	//go:embed assets/earth_night.jpg
	nightJPEG []byte
	//go:embed globe.wgsl
	globeShader string
)

const (
	globeCell           = 2.0 // mesh cell size in degrees
	mapWidth, mapHeight = 4096, 2048
	uniformSize         = 2*64 + 2*16
	vertexStride        = 8 * 4
)

// globe is the 3D Earth. The camera stays still: the planet is turned so the
// viewed point faces it. The sun is a direction in the planet's own frame.
type globe struct {
	camera *g3d.PerspectiveCamera
	tilt   *g3d.Node // view latitude
	spin   *g3d.Node // view longitude
	sun    [3]float32

	// GPU state, created on the first draw.
	pipeline *wgpu.RenderPipeline
	bindings *wgpu.BindGroup
	uniforms *wgpu.Buffer
	vertices *wgpu.Buffer
	indices  *wgpu.Buffer
	count    uint32
	release  []interface{ Release() }
}

func newGlobe() *globe {
	g := &globe{tilt: g3d.NewNode(), spin: g3d.NewNode()}
	g.tilt.Add(g.spin)
	g.camera = g3d.NewPerspectiveCamera(40, 16.0/9.0, 0.1, 100)
	return g
}

// look turns the planet so the given latitude and longitude face the camera.
func (g *globe) look(lat, lon float64) {
	g.tilt.SetRotation(g3d.Euler{X: g3d.Radians(float32(lat))})
	g.spin.SetRotation(g3d.Euler{Y: g3d.Radians(float32(-lon))})
}

// setSun places the sun overhead at the given point of the planet.
func (g *globe) setSun(lat, lon float64) {
	v := geo.Vector(lat, lon)
	g.sun = [3]float32{float32(v[0]), float32(v[1]), float32(v[2])}
}

// zoom sets the camera distance from the planet centre.
func (g *globe) zoom(distance float64) {
	g.camera.CameraNode().SetPosition(g3d.Vec3{Z: float32(distance)})
}

// mipChain returns src followed by successively halved copies down to 1x1.
func mipChain(src *image.RGBA) []*image.RGBA {
	levels := []*image.RGBA{src}
	for w, h := src.Rect.Dx(), src.Rect.Dy(); w > 1 || h > 1; {
		w, h = max(1, w/2), max(1, h/2)
		next := image.NewRGBA(image.Rect(0, 0, w, h))
		prev := levels[len(levels)-1]
		draw.ApproxBiLinear.Scale(next, next.Rect, prev, prev.Rect, draw.Src, nil)
		levels = append(levels, next)
	}
	return levels
}

func (g *globe) keep(r interface{ Release() }) { g.release = append(g.release, r) }

func (g *globe) texture(device *wgpu.Device, name string, data []byte) (*wgpu.TextureView, error) {
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode %s map: %w", name, err)
	}
	base := image.NewRGBA(image.Rect(0, 0, mapWidth, mapHeight))
	draw.BiLinear.Scale(base, base.Rect, img, img.Bounds(), draw.Src, nil)
	levels := mipChain(base)

	tex, err := device.CreateTexture(&wgpu.TextureDescriptor{
		Label:         name,
		Size:          wgpu.Extent3D{Width: mapWidth, Height: mapHeight, DepthOrArrayLayers: 1},
		MipLevelCount: uint32(len(levels)),
		SampleCount:   1,
		Dimension:     gputypes.TextureDimension2D,
		Format:        gputypes.TextureFormatRGBA8Unorm,
		Usage:         gputypes.TextureUsageTextureBinding | gputypes.TextureUsageCopyDst,
	})
	if err != nil {
		return nil, fmt.Errorf("create %s texture: %w", name, err)
	}
	g.keep(tex)
	for i, l := range levels {
		w, h := uint32(l.Rect.Dx()), uint32(l.Rect.Dy())
		err := device.Queue().WriteTexture(
			&wgpu.ImageCopyTexture{Texture: tex, MipLevel: uint32(i)}, l.Pix,
			&wgpu.ImageDataLayout{BytesPerRow: w * 4, RowsPerImage: h},
			&wgpu.Extent3D{Width: w, Height: h, DepthOrArrayLayers: 1})
		if err != nil {
			return nil, fmt.Errorf("upload %s level %d: %w", name, i, err)
		}
	}
	view, err := device.CreateTextureView(tex, nil)
	if err != nil {
		return nil, fmt.Errorf("view %s texture: %w", name, err)
	}
	g.keep(view)
	return view, nil
}

func (g *globe) buffer(device *wgpu.Device, usage gputypes.BufferUsage, data []byte) (*wgpu.Buffer, error) {
	buf, err := device.CreateBuffer(&wgpu.BufferDescriptor{
		Size:  uint64(len(data)),
		Usage: usage | gputypes.BufferUsageCopyDst,
	})
	if err != nil {
		return nil, fmt.Errorf("create buffer: %w", err)
	}
	g.keep(buf)
	if err := device.Queue().WriteBuffer(buf, 0, data); err != nil {
		return nil, fmt.Errorf("fill buffer: %w", err)
	}
	return buf, nil
}

// init creates the pipeline, textures and mesh.
func (g *globe) init(device *wgpu.Device, format gputypes.TextureFormat) error {
	day, err := g.texture(device, "day", dayJPEG)
	if err != nil {
		return err
	}
	night, err := g.texture(device, "night", nightJPEG)
	if err != nil {
		return err
	}
	sampler, err := device.CreateSampler(&wgpu.SamplerDescriptor{
		AddressModeU: gputypes.AddressModeRepeat,
		AddressModeV: gputypes.AddressModeClampToEdge,
		AddressModeW: gputypes.AddressModeClampToEdge,
		MagFilter:    gputypes.FilterModeLinear,
		MinFilter:    gputypes.FilterModeLinear,
		MipmapFilter: gputypes.FilterModeLinear,
	})
	if err != nil {
		return fmt.Errorf("create sampler: %w", err)
	}
	g.keep(sampler)

	mesh := geo.Sphere(globeCell)
	vertexData, err := binary.Append(nil, binary.LittleEndian, mesh.Vertices)
	if err != nil {
		return err
	}
	indexData, err := binary.Append(nil, binary.LittleEndian, mesh.Indices)
	if err != nil {
		return err
	}
	if g.vertices, err = g.buffer(device, gputypes.BufferUsageVertex, vertexData); err != nil {
		return err
	}
	if g.indices, err = g.buffer(device, gputypes.BufferUsageIndex, indexData); err != nil {
		return err
	}
	g.count = uint32(len(mesh.Indices))
	if g.uniforms, err = g.buffer(device, gputypes.BufferUsageUniform, make([]byte, uniformSize)); err != nil {
		return err
	}

	shader, err := device.CreateShaderModule(&wgpu.ShaderModuleDescriptor{Label: "globe", WGSL: globeShader})
	if err != nil {
		return fmt.Errorf("compile globe shader: %w", err)
	}
	g.keep(shader)

	mapEntry := func(binding uint32) gputypes.BindGroupLayoutEntry {
		return gputypes.BindGroupLayoutEntry{
			Binding: binding, Visibility: gputypes.ShaderStageFragment,
			Texture: &gputypes.TextureBindingLayout{
				SampleType:    gputypes.TextureSampleTypeFloat,
				ViewDimension: gputypes.TextureViewDimension2D,
			},
		}
	}
	layout, err := device.CreateBindGroupLayout(&wgpu.BindGroupLayoutDescriptor{
		Entries: []gputypes.BindGroupLayoutEntry{
			{
				Binding:    0,
				Visibility: gputypes.ShaderStageVertex | gputypes.ShaderStageFragment,
				Buffer:     &gputypes.BufferBindingLayout{Type: gputypes.BufferBindingTypeUniform},
			},
			{
				Binding: 1, Visibility: gputypes.ShaderStageFragment,
				Sampler: &gputypes.SamplerBindingLayout{Type: gputypes.SamplerBindingTypeFiltering},
			},
			mapEntry(2),
			mapEntry(3),
		},
	})
	if err != nil {
		return fmt.Errorf("create bind group layout: %w", err)
	}
	g.keep(layout)
	g.bindings, err = device.CreateBindGroup(&wgpu.BindGroupDescriptor{
		Layout: layout,
		Entries: []wgpu.BindGroupEntry{
			{Binding: 0, Buffer: g.uniforms, Size: uniformSize},
			{Binding: 1, Sampler: sampler},
			{Binding: 2, TextureView: day},
			{Binding: 3, TextureView: night},
		},
	})
	if err != nil {
		return fmt.Errorf("create bind group: %w", err)
	}
	g.keep(g.bindings)

	pipelineLayout, err := device.CreatePipelineLayout(&wgpu.PipelineLayoutDescriptor{
		BindGroupLayouts: []*wgpu.BindGroupLayout{layout},
	})
	if err != nil {
		return fmt.Errorf("create pipeline layout: %w", err)
	}
	g.keep(pipelineLayout)
	// A sphere is convex, so back face culling replaces a depth buffer.
	g.pipeline, err = device.CreateRenderPipeline(&wgpu.RenderPipelineDescriptor{
		Label:  "globe",
		Layout: pipelineLayout,
		Vertex: wgpu.VertexState{
			Module: shader, EntryPoint: "vs_main",
			Buffers: []gputypes.VertexBufferLayout{{
				ArrayStride: vertexStride,
				StepMode:    gputypes.VertexStepModeVertex,
				Attributes: []gputypes.VertexAttribute{
					{Format: gputypes.VertexFormatFloat32x3, Offset: 0, ShaderLocation: 0},
					{Format: gputypes.VertexFormatFloat32x2, Offset: 24, ShaderLocation: 1},
				},
			}},
		},
		Fragment: &wgpu.FragmentState{
			Module: shader, EntryPoint: "fs_main",
			Targets: []gputypes.ColorTargetState{{Format: format, WriteMask: gputypes.ColorWriteMaskAll}},
		},
		Primitive:   gputypes.PrimitiveState{Topology: gputypes.PrimitiveTopologyTriangleList, CullMode: gputypes.CullModeBack},
		Multisample: gputypes.MultisampleState{Count: 1, Mask: 0xFFFFFFFF},
	})
	if err != nil {
		return fmt.Errorf("create globe pipeline: %w", err)
	}
	g.keep(g.pipeline)
	return nil
}

// render clears target and draws the planet into it.
func (g *globe) render(device *wgpu.Device, format gputypes.TextureFormat, target *wgpu.TextureView) error {
	if g.pipeline == nil {
		if err := g.init(device, format); err != nil {
			return err
		}
	}

	model := g.spin.WorldMatrix()
	mvp := g.camera.ViewProjectionMatrix().Mul(model)
	eye := g.camera.CameraNode().Position.Z
	// The camera position in the planet's frame, for the atmosphere rim.
	data := make([]byte, 0, uniformSize)
	for _, v := range [][]float32{
		mvp[:], model[:],
		{g.sun[0], g.sun[1], g.sun[2], 0},
		{0, 0, eye, 1},
	} {
		for _, f := range v {
			data = binary.LittleEndian.AppendUint32(data, math.Float32bits(f))
		}
	}
	if err := device.Queue().WriteBuffer(g.uniforms, 0, data); err != nil {
		return fmt.Errorf("write globe uniforms: %w", err)
	}

	encoder, err := device.CreateCommandEncoder(nil)
	if err != nil {
		return fmt.Errorf("create encoder: %w", err)
	}
	pass, err := encoder.BeginRenderPass(&wgpu.RenderPassDescriptor{
		ColorAttachments: []wgpu.RenderPassColorAttachment{{
			View:       target,
			LoadOp:     gputypes.LoadOpClear,
			StoreOp:    gputypes.StoreOpStore,
			ClearValue: gputypes.Color{R: 0.006, G: 0.01, B: 0.02, A: 1},
		}},
	})
	if err != nil {
		encoder.DiscardEncoding()
		return fmt.Errorf("begin globe pass: %w", err)
	}
	pass.SetPipeline(g.pipeline)
	pass.SetBindGroup(0, g.bindings, nil)
	pass.SetVertexBuffer(0, g.vertices, 0)
	pass.SetIndexBuffer(g.indices, gputypes.IndexFormatUint32, 0)
	pass.DrawIndexed(gputypes.DrawIndexedArgs{IndexCount: g.count, InstanceCount: 1})
	if err := pass.End(); err != nil {
		return fmt.Errorf("end globe pass: %w", err)
	}
	commands, err := encoder.Finish()
	if err != nil {
		return fmt.Errorf("finish encoder: %w", err)
	}
	if _, err := device.Queue().Submit(commands); err != nil {
		return fmt.Errorf("submit globe: %w", err)
	}
	return nil
}

// close frees the GPU resources, newest first.
func (g *globe) close() {
	for i := len(g.release) - 1; i >= 0; i-- {
		g.release[i].Release()
	}
	g.release, g.pipeline = nil, nil
}
