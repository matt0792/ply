package viewer

import (
	"bytes"
	"fmt"
	"image"
	"math"
	"os"
	"runtime"
	"sync"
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

const maxVerticesPerBatch = 65532
const maxQuadsPerBatch = maxVerticesPerBatch / 4

const maxRadius = 20

type Vec3 struct{ X, Y, Z float32 }

type projected struct {
	sx, sy int
	depth  float32
	// radius  int
	visible bool
}

// type circleSpan struct{ dy, dxMin, dxMax int }

type vertexWorker struct {
	vertices []ebiten.Vertex
}

type cov3 struct {
	M00, M01, M02 float32
	M10, M11, M12 float32
	M20, M21, M22 float32
}

type Window struct {
	splats []ply.Splat
	pixels []byte
	colors []byte
	covs   []cov3

	// bins    [][]int
	numBins int

	sorted      []int
	binCounts   []int
	projBins    []int32
	survivorBuf []int

	projs []projected

	splatTex *ebiten.Image
	vertices []ebiten.Vertex
	indices  []uint16
	workers  []vertexWorker

	occupancy []uint64
	survivors []int

	orbit *OrbitController
	fps   *FPSController
	ctrl  CameraController

	width, height int

	avgProj, avgBin, avgDraw time.Duration
	debugStr                 string
	lastDebugUpdate          time.Time

	cullEnabled bool

	// baseRadius  float32
	isDebug bool
	// useVertices bool
}

type WindowOpt func(w *Window)

func WithZBins(count int) WindowOpt {
	return func(w *Window) {
		w.numBins = count
	}
}

// func WithBaseRadius(radius float32) WindowOpt {
// 	return func(w *Window) {
// 		w.baseRadius = radius
// 	}
// }

func WithDebug(isDebug bool) WindowOpt {
	return func(w *Window) {
		w.isDebug = isDebug
	}
}

// func WithVertices(useVertices bool) WindowOpt {
// 	return func(w *Window) {
// 		w.useVertices = useVertices
// 	}
// }

func NewWindow(splats []ply.Splat, opts ...WindowOpt) *Window {
	sw, sh := 640, 480

	w := &Window{
		pixels:  make([]byte, sw*sh*4),
		splats:  splats,
		numBins: 256,
		// baseRadius: 0.0001,
		width:       defaultWidth,
		height:      defaultHeight,
		isDebug:     false,
		cullEnabled: true,
	}

	for _, opt := range opts {
		opt(w)
	}

	w.splatTex = makeCircleTexture(32, true)
	w.workers = make([]vertexWorker, runtime.NumCPU())

	w.vertices = make([]ebiten.Vertex, maxVerticesPerBatch)
	w.indices = make([]uint16, maxQuadsPerBatch*6)
	for j := 0; j < maxQuadsPerBatch; j++ {
		base := uint16(j * 4)
		off := j * 6
		w.indices[off+0] = base + 0
		w.indices[off+1] = base + 1
		w.indices[off+2] = base + 2
		w.indices[off+3] = base + 0
		w.indices[off+4] = base + 2
		w.indices[off+5] = base + 3
	}

	// for r := 1; r <= maxRadius; r++ {
	// 	r2 := r * r
	// 	spans := make([]circleSpan, 0, 2*r+1)
	// 	for dy := -r; dy <= r; dy++ {
	// 		dxMax := int(math.Sqrt(float64(r2 - dy*dy)))
	// 		spans = append(spans, circleSpan{dy, -dxMax, dxMax})
	// 	}
	// 	w.circleSpans[r] = spans
	// }

	// w.bins = make([][]int, w.numBins)

	w.colors = make([]byte, len(splats)*3)
	for i, sp := range splats {
		w.colors[i*3+0] = convertColor(sp.Color[0])
		w.colors[i*3+1] = convertColor(sp.Color[1])
		w.colors[i*3+2] = convertColor(sp.Color[2])
	}

	w.covs = make([]cov3, len(splats))
	for i, sp := range splats {
		w.covs[i] = quatToScaledRotation(sp.Rotation, sp.Scale)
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
	ebiten.SetCursorMode(ebiten.CursorModeVisible)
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

	if inpututil.IsKeyJustPressed(ebiten.KeyC) {
		w.cullEnabled = !w.cullEnabled
	}

	w.ctrl.Update(w.width, w.height)
	return nil
}

func (w *Window) Draw(screen *ebiten.Image) {
	// bounds := screen.Bounds()
	// sw, sh := bounds.Dx(), bounds.Dy()

	// if w.width != sw || w.height != sh {
	// 	w.width = sw
	// 	w.height = sh
	// 	w.pixels = make([]byte, sw*sh*4)
	// }

	// clear(w.pixels)

	ptor := w.ctrl.Camera().Prepare(w.width, w.height)
	if cap(w.projs) < len(w.splats) {
		w.projs = make([]projected, len(w.splats))
	} else {
		w.projs = w.projs[:len(w.splats)]
	}

	// project
	// projStart := time.Now()
	// for i, sp := range w.splats {
	// 	p := Vec3{sp.Position[0], sp.Position[1], sp.Position[2]}
	// 	sx, sy, depth, visible := ptor.Project(p)
	// 	if !visible {
	// 		w.projs[i] = projected{visible: false}
	// 		continue
	// 	}
	// 	// r := int(w.baseRadius * rScale)
	// 	// if r < 1 {
	// 	// 	r = 1
	// 	// }
	// 	// if r > maxRadius {
	// 	// 	r = maxRadius
	// 	// }
	// 	w.projs[i] = projected{sx: sx, sy: sy, depth: depth,
	// 		// radius: int(rScale),
	// 		visible: true}
	// }
	// projTime := time.Since(projStart)

	projStart := time.Now()
	minZ, maxZ := float32(math.MaxFloat32), float32(-math.MaxFloat32)
	anyVisible := false
	for i, sp := range w.splats {
		p := Vec3{sp.Position[0], sp.Position[1], sp.Position[2]}
		sx, sy, depth, visible := ptor.Project(p)
		if !visible {
			w.projs[i] = projected{visible: false}
			continue
		}
		w.projs[i] = projected{sx: sx, sy: sy, depth: depth, visible: true}
		anyVisible = true
		if depth < minZ {
			minZ = depth
		}
		if depth > maxZ {
			maxZ = depth
		}
	}
	projTime := time.Since(projStart)

	if !anyVisible {
		screen.WritePixels(w.pixels)
		return
	}
	zSpan := maxZ - minZ
	if zSpan == 0 {
		zSpan = 1
	}

	// TODO can we get rid of bins? it's only used here
	// maybe combine w smth?
	// depth
	// binStart := time.Now()
	// var minZ, maxZ float32
	// initialized := false
	// for _, p := range w.projs {
	// 	if !p.visible {
	// 		continue
	// 	}
	// 	if !initialized {
	// 		minZ, maxZ = p.depth, p.depth
	// 		initialized = true
	// 		continue
	// 	}
	// 	if p.depth < minZ {
	// 		minZ = p.depth
	// 	}
	// 	if p.depth > maxZ {
	// 		maxZ = p.depth
	// 	}
	// }
	// if !initialized {
	// 	screen.WritePixels(w.pixels)
	// 	return
	// }
	// zSpan := maxZ - minZ
	// if zSpan == 0 {
	// 	zSpan = 1
	// }

	// for i := range w.bins {
	// 	w.bins[i] = w.bins[i][:0]
	// }
	// for i, p := range w.projs {
	// 	if !p.visible {
	// 		continue
	// 	}
	// 	b := int((p.depth - minZ) / zSpan * float32(w.numBins))
	// 	if b >= w.numBins {
	// 		b = w.numBins - 1
	// 	}
	// 	if b < 0 {
	// 		b = 0
	// 	}
	// 	w.bins[b] = append(w.bins[b], i)
	// }
	// gridWords := (w.width*w.height + 63) / 64
	// if cap(w.occupancy) < gridWords {
	// 	w.occupancy = make([]uint64, gridWords)
	// } else {
	// 	w.occupancy = w.occupancy[:gridWords]
	// 	clear(w.occupancy)
	// }

	// w.survivors = w.survivors[:0]

	// for b := w.numBins - 1; b >= 0; b-- {
	// 	for _, i := range w.bins[b] {
	// 		p := w.projs[i]
	// 		if p.sx < 0 || p.sx >= w.width || p.sy < 0 || p.sy >= w.height {
	// 			continue
	// 		}
	// 		cell := p.sy*w.width + p.sx
	// 		word := cell >> 6
	// 		mask := uint64(1) << uint(cell&63)
	// 		if w.occupancy[word]&mask != 0 {
	// 			continue
	// 		}
	// 		w.occupancy[word] |= mask
	// 		w.survivors = append(w.survivors, i)
	// 	}
	// }

	// for i, j := 0, len(w.survivors)-1; i < j; i, j = i+1, j-1 {
	// 	w.survivors[i], w.survivors[j] = w.survivors[j], w.survivors[i]
	// }
	binStart := time.Now()

	if cap(w.binCounts) < w.numBins {
		w.binCounts = make([]int, w.numBins)
	} else {
		w.binCounts = w.binCounts[:w.numBins]
		clear(w.binCounts)
	}
	if cap(w.projBins) < len(w.projs) {
		w.projBins = make([]int32, len(w.projs))
	} else {
		w.projBins = w.projBins[:len(w.projs)]
	}

	visibleCount := 0
	for i, p := range w.projs {
		if !p.visible {
			w.projBins[i] = -1
			continue
		}
		b := int((p.depth - minZ) / zSpan * float32(w.numBins))
		if b >= w.numBins {
			b = w.numBins - 1
		} else if b < 0 {
			b = 0
		}
		w.projBins[i] = int32(b)
		w.binCounts[b]++
		visibleCount++
	}

	if cap(w.sorted) < visibleCount {
		w.sorted = make([]int, visibleCount)
	} else {
		w.sorted = w.sorted[:visibleCount]
	}

	offset := 0
	for b := w.numBins - 1; b >= 0; b-- {
		c := w.binCounts[b]
		w.binCounts[b] = offset
		offset += c
	}
	for i, b := range w.projBins {
		if b < 0 {
			continue
		}
		pos := w.binCounts[b]
		w.sorted[pos] = i
		w.binCounts[b]++
	}

	gridWords := (w.width*w.height + 63) / 64
	if cap(w.occupancy) < gridWords {
		w.occupancy = make([]uint64, gridWords)
	} else {
		w.occupancy = w.occupancy[:gridWords]
		clear(w.occupancy)
	}

	if cap(w.survivorBuf) < visibleCount {
		w.survivorBuf = make([]int, visibleCount)
	}
	buf := w.survivorBuf[:visibleCount]
	tail := visibleCount

	for _, i := range w.sorted {
		p := w.projs[i]
		if p.sx < 0 || p.sx >= w.width || p.sy < 0 || p.sy >= w.height {
			continue
		}

		if w.cullEnabled {
			cell := p.sy*w.width + p.sx
			word := cell >> 6
			mask := uint64(1) << uint(cell&63)
			if w.occupancy[word]&mask != 0 {
				continue
			}
			w.occupancy[word] |= mask
		}

		tail--
		buf[tail] = i
	}
	w.survivors = buf[tail:]

	binTime := time.Since(binStart)

	// draw in bin order
	drawStart := time.Now()
	w.drawVerticesTriangles(screen, ptor)
	drawTime := time.Since(drawStart)

	if w.isDebug {
		const alpha = 0.1
		w.avgProj = time.Duration(float64(w.avgProj)*(1-alpha) + float64(projTime)*alpha)
		w.avgBin = time.Duration(float64(w.avgBin)*(1-alpha) + float64(binTime)*alpha)
		w.avgDraw = time.Duration(float64(w.avgDraw)*(1-alpha) + float64(drawTime)*alpha)

		modeStr := "orbit"
		if w.ctrl == w.fps {
			modeStr = "fp"
		}
		rendererStr := "vertices"
		// if !w.useVertices {
		// 	rendererStr = "pixels"
		// }
		if time.Since(w.lastDebugUpdate) > 400*time.Millisecond {
			w.debugStr = fmt.Sprintf(
				"fps: %.1f\ncam: %s, renderer: %s, cull: %t\ncount: %d, drawn: %d, proj: %s, bin: %s, draw: %s",
				ebiten.ActualFPS(), modeStr, rendererStr, w.cullEnabled,
				len(w.splats), len(w.survivors),
				w.avgProj.Round(time.Microsecond),
				w.avgBin.Round(time.Microsecond),
				w.avgDraw.Round(time.Microsecond),
			)
			w.lastDebugUpdate = time.Now()
		}
		ebitenutil.DebugPrint(screen, w.debugStr)
	}
}

func (w *Window) Layout(outsideWidth, outsideHeight int) (int, int) {
	if outsideWidth != w.width || outsideHeight != w.height {
		w.width = outsideWidth
		w.height = outsideHeight
		w.pixels = make([]byte, outsideWidth*outsideHeight*4)
	}
	return outsideWidth, outsideHeight
}

func (w *Window) drawVerticesTriangles(screen *ebiten.Image, ptor Projector) {
	n := len(w.survivors)
	if n == 0 {
		return
	}
	texW, texH := float32(w.splatTex.Bounds().Dx()), float32(w.splatTex.Bounds().Dy())
	numWorkers := len(w.workers)
	chunk := (n + numWorkers - 1) / numWorkers

	var wg sync.WaitGroup
	for k := 0; k < numWorkers; k++ {
		lo := k * chunk
		hi := lo + chunk
		if hi > n {
			hi = n
		}
		if lo >= hi {
			continue
		}
		wg.Add(1)
		go func(k, lo, hi int) {
			defer wg.Done()
			verts := w.workers[k].vertices[:0]
			for _, i := range w.survivors[lo:hi] {
				p := w.projs[i]
				r := float32(w.colors[i*3+0]) / 255
				g := float32(w.colors[i*3+1]) / 255
				bl := float32(w.colors[i*3+2]) / 255

				angle, radiusA, radiusB := ptor.ProjectCov(Vec3{w.splats[i].Position[0], w.splats[i].Position[1], w.splats[i].Position[2]}, w.covs[i])
				cosA := float32(math.Cos(float64(angle)))
				sinA := float32(math.Sin(float64(angle)))

				corners := [4][2]float32{
					{-radiusA, -radiusB}, {radiusA, -radiusB},
					{radiusA, radiusB}, {-radiusA, radiusB},
				}
				var vs [4]ebiten.Vertex
				uv := [4][2]float32{{0, 0}, {texW, 0}, {texW, texH}, {0, texH}}
				for c, corner := range corners {
					rx := corner[0]*cosA - corner[1]*sinA
					ry := corner[0]*sinA + corner[1]*cosA
					vs[c] = ebiten.Vertex{
						DstX: rx + float32(p.sx), DstY: ry + float32(p.sy),
						SrcX: uv[c][0], SrcY: uv[c][1],
						ColorR: r, ColorG: g, ColorB: bl, ColorA: 1,
					}
				}
				verts = append(verts, vs[0], vs[1], vs[2], vs[3])
			}
			w.workers[k].vertices = verts
		}(k, lo, hi)
	}
	wg.Wait()

	for k := 0; k < numWorkers; k++ {
		verts := w.workers[k].vertices
		for start := 0; start < len(verts); start += maxVerticesPerBatch {
			end := start + maxVerticesPerBatch
			if end > len(verts) {
				end = len(verts)
			}
			quads := (end - start) / 4
			screen.DrawTriangles(verts[start:end], w.indices[:quads*6], w.splatTex, nil)
		}
	}
}

// func (w *Window) drawVerticesPixels() {
// 	stride := w.width * 4
// 	numWorkers := runtime.NumCPU()
// 	stripH := (w.height + numWorkers - 1) / numWorkers

// 	var wg sync.WaitGroup
// 	for k := 0; k < numWorkers; k++ {
// 		yLo := k * stripH
// 		yHi := yLo + stripH
// 		if yHi > w.height {
// 			yHi = w.height
// 		}
// 		if yLo >= yHi {
// 			continue
// 		}
// 		wg.Add(1)
// 		go func(yLo, yHi int) {
// 			defer wg.Done()
// 			for _, i := range w.survivors {
// 				p := w.projs[i]
// 				if p.sx+p.radius < 0 || p.sx-p.radius >= w.width ||
// 					p.sy+p.radius < 0 || p.sy-p.radius >= w.height {
// 					continue
// 				}
// 				if p.sy+p.radius < yLo || p.sy-p.radius >= yHi {
// 					continue
// 				}

// 				r := w.colors[i*3+0]
// 				g := w.colors[i*3+1]
// 				bl := w.colors[i*3+2]

// 				for _, s := range w.circleSpans[p.radius] {
// 					py := p.sy + s.dy
// 					if py < yLo || py >= yHi {
// 						continue
// 					}
// 					dxLo, dxHi := s.dxMin, s.dxMax
// 					if p.sx+dxLo < 0 {
// 						dxLo = -p.sx
// 					}
// 					if p.sx+dxHi >= w.width {
// 						dxHi = w.width - 1 - p.sx
// 					}
// 					rowBase := py * stride
// 					for dx := dxLo; dx <= dxHi; dx++ {
// 						idx := rowBase + (p.sx+dx)*4
// 						pixel := w.pixels[idx : idx+4 : idx+4]
// 						pixel[0] = r
// 						pixel[1] = g
// 						pixel[2] = bl
// 						pixel[3] = 0xff
// 					}
// 				}
// 			}
// 		}(yLo, yHi)
// 	}
// 	wg.Wait()
// }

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

func quatToScaledRotation(rot [4]float32, scale [3]float32) cov3 {
	w, x, y, z := rot[0], rot[1], rot[2], rot[3]

	r00 := 1 - 2*(y*y+z*z)
	r01 := 2 * (x*y - w*z)
	r02 := 2 * (x*z + w*y)
	r10 := 2 * (x*y + w*z)
	r11 := 1 - 2*(x*x+z*z)
	r12 := 2 * (y*z - w*x)
	r20 := 2 * (x*z - w*y)
	r21 := 2 * (y*z + w*x)
	r22 := 1 - 2*(x*x+y*y)

	sx := float32(math.Exp(float64(scale[0])))
	sy := float32(math.Exp(float64(scale[1])))
	sz := float32(math.Exp(float64(scale[2])))

	// M = R * diag(scale)
	m00, m01, m02 := r00*sx, r01*sy, r02*sz
	m10, m11, m12 := r10*sx, r11*sy, r12*sz
	m20, m21, m22 := r20*sx, r21*sy, r22*sz

	// M * M^T
	s00 := m00*m00 + m01*m01 + m02*m02
	s01 := m00*m10 + m01*m11 + m02*m12
	s02 := m00*m20 + m01*m21 + m02*m22
	s11 := m10*m10 + m11*m11 + m12*m12
	s12 := m10*m20 + m11*m21 + m12*m22
	s22 := m20*m20 + m21*m21 + m22*m22

	return cov3{
		M00: s00, M01: s01, M02: s02,
		M10: s01, M11: s11, M12: s12,
		M20: s02, M21: s12, M22: s22,
	}
}

func makeCircleTexture(size int, soft bool) *ebiten.Image {
	rgba := image.NewRGBA(image.Rect(0, 0, size, size))
	center := float64(size-1) / 2
	radius := float64(size) / 2
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) - center
			dy := float64(y) - center
			d := math.Sqrt(dx*dx+dy*dy) / radius

			var a float64
			const sigmaExtent = 3.0 // TODO
			if d <= 1 {
				a = math.Exp(-0.5 * (d * sigmaExtent) * (d * sigmaExtent))
			}

			v := byte(a * 255)
			i := (y*size + x) * 4
			rgba.Pix[i+0] = v
			rgba.Pix[i+1] = v
			rgba.Pix[i+2] = v
			rgba.Pix[i+3] = v
		}
	}
	img := ebiten.NewImage(size, size)
	img.WritePixels(rgba.Pix)
	return img
}
