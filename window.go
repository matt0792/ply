package main

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

type Vec3 struct{ X, Y, Z float32 }

type projected struct {
	sx, sy  int
	depth   float32
	radius  int
	visible bool
}

const maxRadius = 20

type Window struct {
	splats []Splat
	pixels []byte
	frame  int

	bins    [][]int
	numBins int

	projs []projected

	baseRadius float32

	orbit *OrbitController
	fps   *FPSController
	ctrl  CameraController

	tabWasDown bool
}

func NewWindow(splats []Splat, zBins int, baseRadius float32) *Window {
	w := &Window{
		pixels:     make([]byte, screenWidth*screenHeight*4),
		splats:     splats,
		numBins:    zBins,
		baseRadius: baseRadius / 10000,
		bins:       make([][]int, zBins),
	}

	orbitCam := &OrbitCamera{Zoom: 1}
	fpsCam := &FPSCamera{
		FOV:       float32(math.Pi / 3),
		NearPlane: 0.05,
	}

	if len(splats) > 0 {
		minX, maxX := float32(math.MaxFloat32), float32(-math.MaxFloat32)
		minY, maxY := float32(math.MaxFloat32), float32(-math.MaxFloat32)
		var cx, cy, cz float32
		for _, sp := range splats {
			x, y, z := sp.Position[0], sp.Position[1], sp.Position[2]
			if x < minX {
				minX = x
			}
			if x > maxX {
				maxX = x
			}
			if y < minY {
				minY = y
			}
			if y > maxY {
				maxY = y
			}
			cx += x
			cy += y
			cz += z
		}
		n := float32(len(splats))
		cx, cy, cz = cx/n, cy/n, cz/n

		xSpan := maxX - minX
		ySpan := maxY - minY
		zoomX := float32(screenWidth) * 0.9 / xSpan
		zoomY := float32(screenHeight) * 0.9 / ySpan
		orbitCam.Zoom = float32(math.Min(float64(zoomX), float64(zoomY)))

		span := float32(math.Max(float64(xSpan), float64(ySpan)))
		fpsCam.Pos = Vec3{cx, cy, cz + span*1.5}
	}

	w.orbit = NewOrbitController(orbitCam)
	w.fps = NewFPSController(fpsCam)
	w.ctrl = w.orbit
	return w
}

func (w *Window) Update() error {
	w.frame++

	// edge-triggered Tab to toggle mode
	tabDown := ebiten.IsKeyPressed(ebiten.KeyTab)
	if tabDown && !w.tabWasDown {
		if w.ctrl == w.orbit {
			w.ctrl = w.fps
			w.fps.Reseed()
			ebiten.SetCursorMode(ebiten.CursorModeCaptured)
		} else {
			w.ctrl = w.orbit
			ebiten.SetCursorMode(ebiten.CursorModeVisible)
		}
	}
	w.tabWasDown = tabDown

	w.ctrl.Update()
	return nil
}

func (w *Window) Draw(screen *ebiten.Image) {
	// clear
	// for i := 0; i < len(w.pixels); i += 4 {
	// 	w.pixels[i] = 0
	// 	w.pixels[i+1] = 0
	// 	w.pixels[i+2] = 0
	// 	w.pixels[i+3] = 255
	// }

	clear(w.pixels)

	if len(w.splats) == 0 {
		screen.WritePixels(w.pixels)
		return
	}

	cam := w.ctrl.Camera()
	ptor := cam.Prepare()

	if cap(w.projs) < len(w.splats) {
		w.projs = make([]projected, len(w.splats))
	} else {
		w.projs = w.projs[:len(w.splats)]
	}

	for i, sp := range w.splats {
		p := Vec3{sp.Position[0], sp.Position[1], sp.Position[2]}
		sx, sy, depth, rScale, ok := ptor.Project(p)
		if !ok {
			w.projs[i] = projected{visible: false}
			continue
		}
		r := int(w.baseRadius * rScale * 200)
		if r < 1 {
			r = 1
		}
		if r > maxRadius {
			r = maxRadius
		}
		w.projs[i] = projected{sx: sx, sy: sy, depth: depth, radius: r, visible: true}
	}

	// depth range
	var minZ, maxZ float32
	initialized := false
	for _, p := range w.projs {
		if !p.visible {
			continue
		}
		if !initialized {
			minZ, maxZ = p.depth, p.depth
			initialized = true
			continue
		}
		if p.depth < minZ {
			minZ = p.depth
		}
		if p.depth > maxZ {
			maxZ = p.depth
		}
	}
	if !initialized {
		screen.WritePixels(w.pixels)
		return
	}
	zSpan := maxZ - minZ
	if zSpan == 0 {
		zSpan = 1
	}

	for i := range w.bins {
		w.bins[i] = w.bins[i][:0]
	}
	for i, p := range w.projs {
		if !p.visible {
			continue
		}
		b := int((p.depth - minZ) / zSpan * float32(w.numBins))
		if b >= w.numBins {
			b = w.numBins - 1
		}
		if b < 0 {
			b = 0
		}
		w.bins[b] = append(w.bins[b], i)
	}

	for b := 0; b < w.numBins; b++ {
		for _, i := range w.bins[b] {
			p := w.projs[i]
			if p.sx+p.radius < 0 || p.sx-p.radius >= screenWidth ||
				p.sy+p.radius < 0 || p.sy-p.radius >= screenHeight {
				continue
			}

			sp := w.splats[i]
			r := convertColor(sp.Color[0])
			g := convertColor(sp.Color[1])
			bl := convertColor(sp.Color[2])
			r2 := p.radius * p.radius

			for dy := -p.radius; dy <= p.radius; dy++ {
				py := p.sy + dy
				if py < 0 || py >= screenHeight {
					continue
				}
				dy2 := dy * dy
				if dy2 > r2 {
					continue
				}
				// half-width of the circle at this row
				dxMax := int(math.Sqrt(float64(r2 - dy2)))
				dxLo, dxHi := -dxMax, dxMax
				// clip to screen
				if p.sx+dxLo < 0 {
					dxLo = -p.sx
				}
				if p.sx+dxHi >= screenWidth {
					dxHi = screenWidth - 1 - p.sx
				}
				rowBase := py * screenWidth * 4
				for dx := dxLo; dx <= dxHi; dx++ {
					idx := rowBase + (p.sx+dx)*4
					pixel := w.pixels[idx : idx+4 : idx+4]
					pixel[0] = r
					pixel[1] = g
					pixel[2] = bl
				}
			}
		}
	}

	screen.WritePixels(w.pixels)
	modeStr := "ORBIT"
	if w.ctrl == w.fps {
		modeStr = "FPS"
	}
	ebitenutil.DebugPrint(screen, fmt.Sprintf("%.1f %s count: %d", ebiten.ActualFPS(), modeStr, len(w.splats)))
}

func (w *Window) Layout(_, _ int) (int, int) {
	return screenWidth, screenHeight
}

func convertColor(f float32) byte {
	const shC0 = 0.28209479177387814
	val := 0.5 + (shC0 * f)
	if val < 0 {
		val = 0
	} else if val > 1 {
		val = 1
	}
	return byte(val * 255)
}

func rotatePoint(x, y, z, cosX, sinX, cosY, sinY float32) (float32, float32, float32) {
	xRotY := x*cosY + z*sinY
	yRotY := y
	zRotY := -x*sinY + z*cosY

	finalX := xRotY
	finalY := yRotY*cosX - zRotY*sinX
	finalZ := yRotY*sinX + zRotY*cosX

	return finalX, finalY, finalZ
}
