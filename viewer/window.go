package viewer

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/matt0792/ply/ply"
)

var (
	defaultWidth  = 640
	defaultHeight = 480
)

const maxRadius = 20

type Vec3 struct{ X, Y, Z float32 }

type projected struct {
	sx, sy  int
	depth   float32
	radius  int
	visible bool
}

type Window struct {
	splats []ply.Splat
	pixels []byte
	colors []byte

	bins       [][]int
	numBins    int
	baseRadius float32

	projs []projected

	orbit *OrbitController
	fps   *FPSController
	ctrl  CameraController

	width, height int

	avgProj, avgBin, avgDraw time.Duration
	debugStr                 string
	lastDebugUpdate          time.Time
}

type WindowOpt func(w *Window)

func WithZBins(count int) WindowOpt {
	return func(w *Window) {
		w.numBins = count
	}
}

func WithBaseRadius(radius float32) WindowOpt {
	return func(w *Window) {
		w.baseRadius = radius
	}
}

func NewWindow(splats []ply.Splat, opts ...WindowOpt) *Window {
	sw, sh := 640, 480

	w := &Window{
		pixels:     make([]byte, sw*sh*4),
		splats:     splats,
		numBins:    256,
		baseRadius: 0.01,
		width:      defaultWidth,
		height:     defaultHeight,
	}

	for _, opt := range opts {
		opt(w)
	}

	w.bins = make([][]int, w.numBins)

	w.colors = make([]byte, len(splats)*3)
	for i, sp := range splats {
		w.colors[i*3+0] = convertColor(sp.Color[0])
		w.colors[i*3+1] = convertColor(sp.Color[1])
		w.colors[i*3+2] = convertColor(sp.Color[2])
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
		zoomX := float32(sw) * 0.9 / xSpan
		zoomY := float32(sh) * 0.9 / ySpan
		orbitCam.Zoom = float32(math.Min(float64(zoomX), float64(zoomY)))

		span := float32(math.Max(float64(xSpan), float64(ySpan)))
		fpsCam.Pos = Vec3{cx, cy, cz + span*1.5}
	}

	w.orbit = NewOrbitController(orbitCam)
	w.fps = NewFPSController(fpsCam)
	w.ctrl = w.orbit
	return w
}

func Open(path string, opts ...WindowOpt) (*Window, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	ply, err := ply.Parse(bytes.NewBuffer(file))
	if err != nil {
		return nil, err
	}

	return NewWindow(ply.Splats, opts...), nil
}

func (w *Window) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyTab) {
		if w.ctrl == w.orbit {
			w.ctrl = w.fps
			w.fps.Reseed()
			ebiten.SetCursorMode(ebiten.CursorModeCaptured)
		} else {
			w.ctrl = w.orbit
			ebiten.SetCursorMode(ebiten.CursorModeVisible)
		}
	}

	w.ctrl.Update(w.width, w.height)
	return nil
}

func (w *Window) Draw(screen *ebiten.Image) {
	bounds := screen.Bounds()
	sw, sh := bounds.Dx(), bounds.Dy()

	if w.width != sw || w.height != sh {
		w.width = sw
		w.height = sh
		w.pixels = make([]byte, sw*sh*4)
	}

	clear(w.pixels)

	ptor := w.ctrl.Camera().Prepare(w.width, w.height)
	if cap(w.projs) < len(w.splats) {
		w.projs = make([]projected, len(w.splats))
	} else {
		w.projs = w.projs[:len(w.splats)]
	}

	// project
	projStart := time.Now()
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
	projTime := time.Since(projStart)

	// depth
	binStart := time.Now()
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
	binTime := time.Since(binStart)

	// draw in bin order
	drawStart := time.Now()
	for b := 0; b < w.numBins; b++ {
		for _, i := range w.bins[b] {
			p := w.projs[i]
			if p.sx+p.radius < 0 || p.sx-p.radius >= w.width ||
				p.sy+p.radius < 0 || p.sy-p.radius >= w.height {
				continue
			}

			r := w.colors[i*3+0]
			g := w.colors[i*3+1]
			bl := w.colors[i*3+2]
			r2 := p.radius * p.radius

			for dy := -p.radius; dy <= p.radius; dy++ {
				py := p.sy + dy
				if py < 0 || py >= w.height {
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
				if p.sx+dxHi >= w.width {
					dxHi = w.width - 1 - p.sx
				}
				rowBase := py * w.width * 4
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

	drawTime := time.Since(drawStart)

	const alpha = 0.1
	w.avgProj = time.Duration(float64(w.avgProj)*(1-alpha) + float64(projTime)*alpha)
	w.avgBin = time.Duration(float64(w.avgBin)*(1-alpha) + float64(binTime)*alpha)
	w.avgDraw = time.Duration(float64(w.avgDraw)*(1-alpha) + float64(drawTime)*alpha)

	screen.WritePixels(w.pixels)
	modeStr := "ORBIT"
	if w.ctrl == w.fps {
		modeStr = "FPS"
	}
	if time.Since(w.lastDebugUpdate) > 400*time.Millisecond {
		w.debugStr = fmt.Sprintf(
			"%.1f %s count: %d, proj: %s, bin: %s, draw: %s",
			ebiten.ActualFPS(), modeStr, len(w.splats),
			w.avgProj.Round(time.Microsecond),
			w.avgBin.Round(time.Microsecond),
			w.avgDraw.Round(time.Microsecond),
		)
		w.lastDebugUpdate = time.Now()
	}
	ebitenutil.DebugPrint(screen, w.debugStr)
}

func (w *Window) Layout(outsideWidth, outsideHeight int) (int, int) {
	if outsideWidth != w.width || outsideHeight != w.height {
		w.width = outsideWidth
		w.height = outsideHeight
		w.pixels = make([]byte, outsideWidth*outsideHeight*4)
	}
	return outsideWidth, outsideHeight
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
