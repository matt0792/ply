package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"github.com/matt0792/ply/ply"
)

const resolutionScale = 3.0

func main() {
	outDir := flag.String("out", "testdata", "output directory")
	flag.Parse()
	writeAllDemos(*outDir)
}

func writeAllDemos(dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("mkdir %s: %w", dir, err)
	}

	scenes := []struct {
		name   string
		splats []ply.Splat
	}{
		{"axes", axes(scaled(30))},
		{"rainbow_cube", rainbowCube(scaled(30))},
		{"hollow_cube", hollowCube(scaled(40))},
		{"sphere", sphere(15, scaled(60))},
		{"helix", helix(6, scaled(200), 8, 30)},
		{"torus", torus(10, 3, scaled(120), scaled(40))},
		{"random_cloud", randomCloud(scaled(20000), 15)},
		{"axes_with_hollow_cube", append(axes(scaled(20)), hollowCube(scaled(30))...)},
		{"spiral_galaxy", spiralGalaxy(4, scaled(2000), 20)},
		{"mobius_strip", mobiusStrip(scaled(200), scaled(30), 10, 6)},
		{"wave", wave(scaled(80), 3, 0.4)},
		{"lorenz_attractor", lorenzAttractor(scaled(15000), 0.005)},
		{"menger_sponge", menger(3, 27)},
		{"heart", heart(scaled(60), scaled(100), 8)},
		{"starburst", starburst(scaled(30), scaled(100), 15)},
		{"trefoil_knot", trefoilKnot(scaled(400), scaled(30), 0.8)},
		{"grid_planes", gridPlanes(scaled(20), 1)},
		{"noise_terrain", noiseTerrain(scaled(80), 4)},
		{"spiral_staircase", spiralStaircase(scaled(40), 3, 0.4, 2, 6)},
		{"dna_helix", dnaHelix(8, scaled(80), 3, 25)},
		{"mandelbulb", mandelbulb(scaled(30), 8, 8)},
		{"fibonacci_sphere", fibonacciSphere(scaled(6000), 12)},
		{"fractal_tree", fractalTree3D(5, 12, 0xB0FA)},
		{"aizawa_attractor", aizawaAttractor(scaled(15000), 0.005)},
		{"klein_bottle", kleinBottle(scaled(120), scaled(50), 2.5, 3)},
		{"fireworks", fireworks(scaled(10), scaled(30), 25, 15)},
		{"nautilus", nautilus(4, scaled(80), scaled(25))},
		{"sierpinski_tetrahedron", sierpinskiTetrahedron(4, 15)},
		{"hopf_fibration", hopfFibration(scaled(35), scaled(180), 3)},
		{"supershape", supershape(scaled(80), scaled(40), 6, 1, 1, 8, 3, 2, 8, 4, 5)},
		{"phyllotaxis_disk", phyllotaxisDisk(scaled(3000), 12)},
		{"forest", forest(scaled(50), 3, scaled(15), 3)},
	}

	for _, s := range scenes {
		if err := writeSplats(dir, s.name, s.splats); err != nil {
			return err
		}
	}
	return nil
}

func scaled(n int) int {
	r := int(float32(n) * resolutionScale)
	if r < 1 {
		return 1
	}
	return r
}

func axes(length int) []ply.Splat {
	var ss []ply.Splat
	for i := 0; i < length; i++ {
		f := float32(i)
		ss = append(ss,
			ply.Splat{Position: [3]float32{f, 0, 0}, Color: rgbSplat(1, 0, 0)},
			ply.Splat{Position: [3]float32{0, f, 0}, Color: rgbSplat(0, 1, 0)},
			ply.Splat{Position: [3]float32{0, 0, f}, Color: rgbSplat(0, 0, 1)},
		)
	}
	// origin marker in white so you can find it
	ss = append(ss, ply.Splat{Position: [3]float32{0, 0, 0}, Color: rgbSplat(1, 1, 1)})
	return ss
}

func rainbowCube(size int) []ply.Splat {
	var ss []ply.Splat
	s := float32(size - 1)
	if s == 0 {
		s = 1
	}
	for x := 0; x < size; x++ {
		for y := 0; y < size; y++ {
			for z := 0; z < size; z++ {
				r := float32(x) / s
				g := float32(y) / s
				b := float32(z) / s
				ss = append(ss, ply.Splat{
					Position: [3]float32{float32(x), float32(y), float32(z)},
					Color:    rgbSplat(r, g, b),
				})
			}
		}
	}
	return ss
}

func hollowCube(size int) []ply.Splat {
	var ss []ply.Splat
	s := float32(size - 1)
	if s == 0 {
		s = 1
	}
	for x := 0; x < size; x++ {
		for y := 0; y < size; y++ {
			for z := 0; z < size; z++ {
				onSurface := x == 0 || x == size-1 ||
					y == 0 || y == size-1 ||
					z == 0 || z == size-1
				if !onSurface {
					continue
				}
				r := float32(x) / s
				g := float32(y) / s
				b := float32(z) / s
				ss = append(ss, ply.Splat{
					Position: [3]float32{float32(x), float32(y), float32(z)},
					Color:    rgbSplat(r, g, b),
				})
			}
		}
	}
	return ss
}

func sphere(radius float32, rings int) []ply.Splat {
	var ss []ply.Splat
	for i := 0; i <= rings; i++ {
		// theta: 0 at north pole, pi at south pole
		theta := float32(i) / float32(rings) * float32(math.Pi)
		sinT := float32(math.Sin(float64(theta)))
		cosT := float32(math.Cos(float64(theta)))
		// number of points at this ring scales with sin(theta) so density stays even-ish
		pts := int(float32(2*rings) * sinT)
		if pts < 1 {
			pts = 1
		}
		for j := 0; j < pts; j++ {
			phi := float32(j) / float32(pts) * 2 * float32(math.Pi)
			x := radius * sinT * float32(math.Cos(float64(phi)))
			y := radius * cosT
			z := radius * sinT * float32(math.Sin(float64(phi)))
			// color from HSV, hue rotates by longitude, brightness by latitude
			r, g, b := hsvToRGB(phi/(2*float32(math.Pi)), 1, 0.5+0.5*cosT)
			ss = append(ss, ply.Splat{
				Position: [3]float32{x, y, z},
				Color:    rgbSplat(r, g, b),
			})
		}
	}
	return ss
}

func helix(turns int, pointsPerTurn int, radius, height float32) []ply.Splat {
	var ss []ply.Splat
	total := turns * pointsPerTurn
	for i := 0; i < total; i++ {
		t := float32(i) / float32(pointsPerTurn)
		angle := t * 2 * float32(math.Pi)
		x := radius * float32(math.Cos(float64(angle)))
		y := (t / float32(turns)) * height
		z := radius * float32(math.Sin(float64(angle)))
		hue := float32(i) / float32(total)
		r, g, b := hsvToRGB(hue, 1, 1)
		ss = append(ss, ply.Splat{
			Position: [3]float32{x, y, z},
			Color:    rgbSplat(r, g, b),
		})
	}
	return ss
}

func torus(majorRadius, minorRadius float32, majorSegments, minorSegments int) []ply.Splat {
	var ss []ply.Splat
	for i := 0; i < majorSegments; i++ {
		u := float32(i) / float32(majorSegments) * 2 * float32(math.Pi)
		cu := float32(math.Cos(float64(u)))
		su := float32(math.Sin(float64(u)))
		for j := 0; j < minorSegments; j++ {
			v := float32(j) / float32(minorSegments) * 2 * float32(math.Pi)
			cv := float32(math.Cos(float64(v)))
			sv := float32(math.Sin(float64(v)))
			x := (majorRadius + minorRadius*cv) * cu
			y := minorRadius * sv
			z := (majorRadius + minorRadius*cv) * su
			hue := float32(i) / float32(majorSegments)
			r, g, b := hsvToRGB(hue, 1, 1)
			ss = append(ss, ply.Splat{
				Position: [3]float32{x, y, z},
				Color:    rgbSplat(r, g, b),
			})
		}
	}
	return ss
}

func randomCloud(count int, radius float32) []ply.Splat {
	// deterministic, easy to reproduce a scene
	seed := uint32(12345)
	rand := func() float32 {
		seed = seed*1664525 + 1013904223
		return float32(seed) / float32(1<<32)
	}
	var ss []ply.Splat
	for len(ss) < count {
		x := (rand()*2 - 1) * radius
		y := (rand()*2 - 1) * radius
		z := (rand()*2 - 1) * radius
		if x*x+y*y+z*z > radius*radius {
			continue // rejection sample so it's actually a sphere, not a cube
		}
		hue := rand()
		r, g, b := hsvToRGB(hue, 1, 1)
		ss = append(ss, ply.Splat{
			Position: [3]float32{x, y, z},
			Color:    rgbSplat(r, g, b),
		})
	}
	return ss
}

// spiralGalaxy: log-spiral arms with a dense core. Colored by arm.
func spiralGalaxy(arms int, pointsPerArm int, radius float32) []ply.Splat {
	var ss []ply.Splat
	for a := 0; a < arms; a++ {
		armPhase := float32(a) / float32(arms) * 2 * float32(math.Pi)
		hue := float32(a) / float32(arms)
		for i := 0; i < pointsPerArm; i++ {
			t := float32(i) / float32(pointsPerArm)
			// log spiral: r = a*exp(b*theta)
			r := radius * t
			theta := armPhase + t*float32(math.Pi)*4
			// add some jitter perpendicular to the arm for thickness
			jitter := (float32(i%17)/17 - 0.5) * radius * 0.15
			jitterY := (float32(i%13)/13 - 0.5) * radius * 0.05
			x := r*float32(math.Cos(float64(theta))) + jitter*float32(math.Sin(float64(theta)))
			y := jitterY
			z := r*float32(math.Sin(float64(theta))) - jitter*float32(math.Cos(float64(theta)))

			// brighter toward the center
			brightness := 1.0 - t*0.5
			rgbR, rgbG, rgbB := hsvToRGB(hue, 0.7, brightness)
			ss = append(ss, ply.Splat{
				Position: [3]float32{x, y, z},
				Color:    rgbSplat(rgbR, rgbG, rgbB),
			})
		}
	}
	return ss
}

// mobiusStrip: a mobius band. Colored so you can see the twist.
func mobiusStrip(uSteps, vSteps int, radius, width float32) []ply.Splat {
	var ss []ply.Splat
	for i := 0; i < uSteps; i++ {
		u := float32(i) / float32(uSteps) * 2 * float32(math.Pi)
		cosU := float32(math.Cos(float64(u)))
		sinU := float32(math.Sin(float64(u)))
		cosHalfU := float32(math.Cos(float64(u / 2)))
		sinHalfU := float32(math.Sin(float64(u / 2)))
		hue := float32(i) / float32(uSteps)
		for j := 0; j < vSteps; j++ {
			v := (float32(j)/float32(vSteps-1) - 0.5) * width
			x := (radius + v*cosHalfU) * cosU
			y := v * sinHalfU
			z := (radius + v*cosHalfU) * sinU

			// brightness varies across the width so you see both faces
			b := 0.5 + 0.5*float32(j)/float32(vSteps-1)
			r, g, bl := hsvToRGB(hue, 1, b)
			ss = append(ss, ply.Splat{
				Position: [3]float32{x, y, z},
				Color:    rgbSplat(r, g, bl),
			})
		}
	}
	return ss
}

// wave: a rippled height field, like a stone dropped in a pond.
func wave(size int, amplitude, frequency float32) []ply.Splat {
	var ss []ply.Splat
	half := float32(size) / 2
	for x := 0; x < size; x++ {
		for z := 0; z < size; z++ {
			dx := float32(x) - half
			dz := float32(z) - half
			dist := float32(math.Sqrt(float64(dx*dx + dz*dz)))
			y := amplitude * float32(math.Sin(float64(dist*frequency)))
			// color by height
			norm := (y/amplitude + 1) / 2
			r, g, b := hsvToRGB(0.6-norm*0.6, 1, 1)
			ss = append(ss, ply.Splat{
				Position: [3]float32{float32(x), y, float32(z)},
				Color:    rgbSplat(r, g, b),
			})
		}
	}
	return ss
}

// lorenzAttractor: strange attractor traced out. Very pretty.
func lorenzAttractor(steps int, dt float32) []ply.Splat {
	// classic Lorenz parameters
	const sigma = 10.0
	const rho = 28.0
	const beta = 8.0 / 3.0

	var ss []ply.Splat
	x, y, z := float32(0.1), float32(0), float32(0)
	for i := 0; i < steps; i++ {
		dx := sigma * (y - x)
		dy := x*(rho-z) - y
		dz := x*y - beta*z
		x += dx * dt
		y += dy * dt
		z += dz * dt

		hue := float32(i) / float32(steps)
		r, g, b := hsvToRGB(hue, 1, 1)
		ss = append(ss, ply.Splat{
			Position: [3]float32{x, y, z},
			Color:    rgbSplat(r, g, b),
		})
	}
	return ss
}

// menger: Menger sponge, a classic 3D fractal. Depth 2 or 3 is plenty.
func menger(depth int, size float32) []ply.Splat {
	var ss []ply.Splat
	var recurse func(cx, cy, cz, s float32, d int)
	recurse = func(cx, cy, cz, s float32, d int) {
		if d == 0 {
			// color by position for depth cues
			r := (cx/size + 1) / 2
			g := (cy/size + 1) / 2
			b := (cz/size + 1) / 2
			ss = append(ss, ply.Splat{
				Position: [3]float32{cx, cy, cz},
				Color:    rgbSplat(r, g, b),
			})
			return
		}
		ns := s / 3
		for x := -1; x <= 1; x++ {
			for y := -1; y <= 1; y++ {
				for z := -1; z <= 1; z++ {
					// skip the center of each face and the very center
					filled := 0
					if x == 0 {
						filled++
					}
					if y == 0 {
						filled++
					}
					if z == 0 {
						filled++
					}
					if filled >= 2 {
						continue
					}
					recurse(cx+float32(x)*ns, cy+float32(y)*ns, cz+float32(z)*ns, ns, d-1)
				}
			}
		}
	}
	recurse(0, 0, 0, size, depth)
	return ss
}

// heart: parametric 3D heart. Cheesy but delightful.
func heart(uSteps, vSteps int, scale float32) []ply.Splat {
	var ss []ply.Splat
	for i := 0; i < uSteps; i++ {
		u := float32(i) / float32(uSteps) * float32(math.Pi)
		for j := 0; j < vSteps; j++ {
			v := float32(j) / float32(vSteps) * 2 * float32(math.Pi)
			// parametric heart from Taubin
			sinU := float32(math.Sin(float64(u)))
			cosU := float32(math.Cos(float64(u)))
			sinV := float32(math.Sin(float64(v)))
			cosV := float32(math.Cos(float64(v)))

			x := scale * sinU * cosV * (1 - 0.5*sinU)
			y := scale * cosU
			z := scale * sinU * sinV * (0.4 + 0.3*cosV*cosV)

			// pink to deep red gradient by height
			t := (cosU + 1) / 2
			r, g, b := hsvToRGB(0.95, 0.5+t*0.5, 1)
			ss = append(ss, ply.Splat{
				Position: [3]float32{x, y, z},
				Color:    rgbSplat(r, g, b),
			})
		}
	}
	return ss
}

// starburst: points along rays outward from origin, like a fireworks freeze-frame.
func starburst(rays int, pointsPerRay int, maxRadius float32) []ply.Splat {
	// deterministic pseudo-random for ray directions
	seed := uint32(0xC0FFEE)
	rand := func() float32 {
		seed = seed*1664525 + 1013904223
		return float32(seed) / float32(1<<32)
	}

	var ss []ply.Splat
	for r := 0; r < rays; r++ {
		// pick a random point on a sphere
		theta := rand() * 2 * float32(math.Pi)
		phi := float32(math.Acos(float64(rand()*2 - 1)))
		dx := float32(math.Sin(float64(phi))) * float32(math.Cos(float64(theta)))
		dy := float32(math.Sin(float64(phi))) * float32(math.Sin(float64(theta)))
		dz := float32(math.Cos(float64(phi)))
		hue := rand()
		for i := 0; i < pointsPerRay; i++ {
			t := float32(i) / float32(pointsPerRay-1)
			dist := t * maxRadius
			// brighter near the origin, fading out
			brightness := 1 - t*0.7
			rgbR, rgbG, rgbB := hsvToRGB(hue, 1, brightness)
			ss = append(ss, ply.Splat{
				Position: [3]float32{dx * dist, dy * dist, dz * dist},
				Color:    rgbSplat(rgbR, rgbG, rgbB),
			})
		}
	}
	return ss
}

// trefoilKnot: the classic overhand knot, parametric.
func trefoilKnot(steps int, tubeSteps int, tubeRadius float32) []ply.Splat {
	var ss []ply.Splat
	for i := 0; i < steps; i++ {
		t := float32(i) / float32(steps) * 2 * float32(math.Pi)
		// trefoil knot parametric equations
		sinT := float32(math.Sin(float64(t)))
		cosT := float32(math.Cos(float64(t)))
		sin2T := float32(math.Sin(float64(2 * t)))
		cos2T := float32(math.Cos(float64(2 * t)))
		sin3T := float32(math.Sin(float64(3 * t)))

		cx := sinT + 2*sin2T
		cy := cosT - 2*cos2T
		cz := -sin3T

		// rough tangent for tube orientation
		tx := cosT + 4*cos2T
		ty := -sinT + 4*sin2T
		tz := -3 * float32(math.Cos(float64(3*t)))
		tLen := float32(math.Sqrt(float64(tx*tx + ty*ty + tz*tz)))
		tx, ty, tz = tx/tLen, ty/tLen, tz/tLen

		// arbitrary perpendicular via cross with up
		nx := ty*0 - tz*1
		ny := tz*0 - tx*0
		nz := tx*1 - ty*0
		nLen := float32(math.Sqrt(float64(nx*nx + ny*ny + nz*nz)))
		if nLen == 0 {
			nx, ny, nz = 1, 0, 0
		} else {
			nx, ny, nz = nx/nLen, ny/nLen, nz/nLen
		}
		// binormal
		bx := ty*nz - tz*ny
		by := tz*nx - tx*nz
		bz := tx*ny - ty*nx

		hue := float32(i) / float32(steps)
		for j := 0; j < tubeSteps; j++ {
			a := float32(j) / float32(tubeSteps) * 2 * float32(math.Pi)
			ca := float32(math.Cos(float64(a)))
			sa := float32(math.Sin(float64(a)))
			x := cx + tubeRadius*(ca*nx+sa*bx)
			y := cy + tubeRadius*(ca*ny+sa*by)
			z := cz + tubeRadius*(ca*nz+sa*bz)

			r, g, b := hsvToRGB(hue, 1, 1)
			ss = append(ss, ply.Splat{
				Position: [3]float32{x, y, z},
				Color:    rgbSplat(r, g, b),
			})
		}
	}
	return ss
}

// gridPlanes: three perpendicular colored grid planes, useful for orientation.
func gridPlanes(size int, spacing float32) []ply.Splat {
	var ss []ply.Splat
	fs := float32(size) * spacing / 2
	for i := -size / 2; i <= size/2; i++ {
		f := float32(i) * spacing
		for j := -size / 2; j <= size/2; j++ {
			g := float32(j) * spacing
			// XY plane (blue-tinted)
			ss = append(ss, ply.Splat{
				Position: [3]float32{f, g, 0},
				Color:    rgbSplat(0.2, 0.2, 0.8),
			})
			// XZ plane (green-tinted)
			ss = append(ss, ply.Splat{
				Position: [3]float32{f, 0, g},
				Color:    rgbSplat(0.2, 0.8, 0.2),
			})
			// YZ plane (red-tinted)
			ss = append(ss, ply.Splat{
				Position: [3]float32{0, f, g},
				Color:    rgbSplat(0.8, 0.2, 0.2),
			})
		}
		_ = fs
	}
	return ss
}

// noiseTerrain: pseudo-fractal terrain via summed sines. Colored by height.
func noiseTerrain(size int, amplitude float32) []ply.Splat {
	var ss []ply.Splat
	for x := 0; x < size; x++ {
		fx := float32(x) / float32(size)
		for z := 0; z < size; z++ {
			fz := float32(z) / float32(size)
			// sum of a few sines at different frequencies
			h := float32(0)
			h += float32(math.Sin(float64(fx*4))) * amplitude
			h += float32(math.Sin(float64(fz*4))) * amplitude
			h += float32(math.Sin(float64(fx*12+fz*8))) * amplitude * 0.3
			h += float32(math.Sin(float64(fx*20-fz*15))) * amplitude * 0.15

			// color: low = blue (water), mid = green, high = white
			norm := (h/amplitude + 3) / 6
			if norm < 0 {
				norm = 0
			}
			if norm > 1 {
				norm = 1
			}
			var r, g, b float32
			switch {
			case norm < 0.35:
				// water blue
				r, g, b = 0.1, 0.3, 0.7
			case norm < 0.65:
				// green
				r, g, b = 0.2, 0.6, 0.2
			case norm < 0.85:
				// brown
				r, g, b = 0.5, 0.4, 0.2
			default:
				// snow
				r, g, b = 0.95, 0.95, 0.95
			}
			ss = append(ss, ply.Splat{
				Position: [3]float32{float32(x), h, float32(z)},
				Color:    rgbSplat(r, g, b),
			})
		}
	}
	return ss
}

// spiralStaircase: a staircase you could walk down in FPS mode.
func spiralStaircase(steps int, stepDepth, stepHeight, innerRadius, outerRadius float32) []ply.Splat {
	var ss []ply.Splat
	for step := 0; step < steps; step++ {
		angle := float32(step) * float32(math.Pi) / 8
		cosA := float32(math.Cos(float64(angle)))
		sinA := float32(math.Sin(float64(angle)))
		y := float32(step) * stepHeight
		hue := float32(step) / float32(steps)
		r, g, b := hsvToRGB(hue, 0.6, 1)

		// fill the step from inner to outer radius, with some depth
		rSteps := int((outerRadius - innerRadius) / 0.3)
		dSteps := int(stepDepth / 0.3)
		for ri := 0; ri <= rSteps; ri++ {
			rr := innerRadius + float32(ri)*(outerRadius-innerRadius)/float32(rSteps)
			for di := 0; di <= dSteps; di++ {
				d := (float32(di)/float32(dSteps) - 0.5) * stepDepth
				// sweep a small arc for this step
				for as := 0; as < 4; as++ {
					aa := angle + float32(as)*float32(math.Pi)/32
					cA := float32(math.Cos(float64(aa)))
					sA := float32(math.Sin(float64(aa)))
					x := rr*cA + d*sinA
					z := rr*sA - d*cosA
					ss = append(ss, ply.Splat{
						Position: [3]float32{x, y, z},
						Color:    rgbSplat(r, g, b),
					})
				}
				_ = cosA
				_ = sinA
			}
		}
	}
	return ss
}

func dnaHelix(turns int, pointsPerTurn int, radius, height float32) []ply.Splat {
	var ss []ply.Splat
	total := turns * pointsPerTurn

	baseSpacing := pointsPerTurn / 12
	if baseSpacing < 1 {
		baseSpacing = 1
	}
	basePairSteps := 22

	for i := 0; i < total; i++ {
		t := float32(i) / float32(pointsPerTurn)
		angle := t * 2 * float32(math.Pi)
		y := (t / float32(turns)) * height
		cosA := float32(math.Cos(float64(angle)))
		sinA := float32(math.Sin(float64(angle)))

		x1, z1 := radius*cosA, radius*sinA
		x2, z2 := -radius*cosA, -radius*sinA

		ss = append(ss,
			ply.Splat{
				Position: [3]float32{x1, y, z1},
				Color:    rgbSplat(0.2, 0.5, 1),
			},
			ply.Splat{
				Position: [3]float32{x2, y, z2},
				Color:    rgbSplat(1, 0.5, 0.2),
			},
		)

		if i%baseSpacing != 0 {
			continue
		}
		hue := float32((i/baseSpacing)%16) / 16
		r, g, b := hsvToRGB(hue, 0.9, 1)
		// skip the endpoints so we don't stack on top of the backbone points
		for s := 1; s < basePairSteps; s++ {
			f := float32(s) / float32(basePairSteps)
			x := x1 + (x2-x1)*f
			z := z1 + (z2-z1)*f
			ss = append(ss, ply.Splat{
				Position: [3]float32{x, y, z},
				Color:    rgbSplat(r, g, b),
			})
		}
	}
	return ss
}

// mandelbulb iterates the classic power-n Mandelbulb formula over a 3D
// grid, then keeps only surface voxels (in the set with at least one
// out-of-set neighbor). Without the surface pass you'd get a solid blob;
// with it you see the fractal detail.
func mandelbulb(gridSize int, power int, scale float32) []ply.Splat {
	const maxIter = 8
	const escape = 2.0
	const halfWidth = 1.25 // sample the box [-halfWidth, halfWidth]^3

	inSet := make([]bool, gridSize*gridSize*gridSize)
	idx := func(x, y, z int) int { return (x*gridSize+y)*gridSize + z }

	// pass 1: which voxels stay bounded under iteration
	for xi := 0; xi < gridSize; xi++ {
		cx := float32(xi)/float32(gridSize-1)*2*halfWidth - halfWidth
		for yi := 0; yi < gridSize; yi++ {
			cy := float32(yi)/float32(gridSize-1)*2*halfWidth - halfWidth
			for zi := 0; zi < gridSize; zi++ {
				cz := float32(zi)/float32(gridSize-1)*2*halfWidth - halfWidth

				x, y, z := cx, cy, cz
				escaped := false
				for k := 0; k < maxIter; k++ {
					r2 := x*x + y*y + z*z
					if r2 > escape*escape {
						escaped = true
						break
					}
					r := float32(math.Sqrt(float64(r2)))
					theta := float32(math.Acos(float64(z / r)))
					phi := float32(math.Atan2(float64(y), float64(x)))
					rn := float32(math.Pow(float64(r), float64(power)))
					nt := theta * float32(power)
					np := phi * float32(power)
					sinNT := float32(math.Sin(float64(nt)))
					x = rn*sinNT*float32(math.Cos(float64(np))) + cx
					y = rn*sinNT*float32(math.Sin(float64(np))) + cy
					z = rn*float32(math.Cos(float64(nt))) + cz
				}
				if !escaped {
					inSet[idx(xi, yi, zi)] = true
				}
			}
		}
	}

	// pass 2: keep only shell voxels
	neighbors := [6][3]int{
		{1, 0, 0}, {-1, 0, 0},
		{0, 1, 0}, {0, -1, 0},
		{0, 0, 1}, {0, 0, -1},
	}
	var ss []ply.Splat
	for xi := 0; xi < gridSize; xi++ {
		for yi := 0; yi < gridSize; yi++ {
			for zi := 0; zi < gridSize; zi++ {
				if !inSet[idx(xi, yi, zi)] {
					continue
				}
				surface := false
				for _, d := range neighbors {
					nx, ny, nz := xi+d[0], yi+d[1], zi+d[2]
					if nx < 0 || nx >= gridSize || ny < 0 || ny >= gridSize || nz < 0 || nz >= gridSize {
						surface = true
						break
					}
					if !inSet[idx(nx, ny, nz)] {
						surface = true
						break
					}
				}
				if !surface {
					continue
				}
				px := (float32(xi)/float32(gridSize-1)*2 - 1) * scale
				py := (float32(yi)/float32(gridSize-1)*2 - 1) * scale
				pz := (float32(zi)/float32(gridSize-1)*2 - 1) * scale
				hue := float32(yi) / float32(gridSize-1)
				r, g, b := hsvToRGB(hue, 0.75, 1)
				ss = append(ss, ply.Splat{
					Position: [3]float32{px, py, pz},
					Color:    rgbSplat(r, g, b),
				})
			}
		}
	}
	return ss
}

// fibonacciSphere places points on a sphere using the golden angle.
// Distribution is much more even than a lat/long grid: no clumps at the poles.
func fibonacciSphere(count int, radius float32) []ply.Splat {
	var ss []ply.Splat
	goldenAngle := float32(math.Pi) * (3 - float32(math.Sqrt(5)))
	for i := 0; i < count; i++ {
		y := 1 - float32(i)/float32(count-1)*2
		r := float32(math.Sqrt(float64(1 - y*y)))
		theta := goldenAngle * float32(i)
		x := r * float32(math.Cos(float64(theta)))
		z := r * float32(math.Sin(float64(theta)))

		hue := float32(i) / float32(count)
		cr, cg, cb := hsvToRGB(hue, 1, 1)
		ss = append(ss, ply.Splat{
			Position: [3]float32{x * radius, y * radius, z * radius},
			Color:    rgbSplat(cr, cg, cb),
		})
	}
	return ss
}

// fractalTree3D grows a recursive branching tree. Each branch spawns
// several children rotated by tilt+azimuth from the parent direction.
// Tips get a scatter of green "leaf" points. Seed lets you grow
// different-looking trees from the same generator.
func fractalTree3D(depth int, initialLength float32, seed uint32) []ply.Splat {
	var ss []ply.Splat
	rand := func() float32 {
		seed = seed*1664525 + 1013904223
		return float32(seed) / float32(1<<32)
	}

	var recurse func(x, y, z, dx, dy, dz, l float32, d int)
	recurse = func(x, y, z, dx, dy, dz, l float32, d int) {
		// draw this branch as a line of brown points, denser near the trunk
		segments := int(l * 4)
		if segments < 2 {
			segments = 2
		}
		woodShade := 0.25 + 0.4*float32(d)/float32(depth)
		for i := 0; i <= segments; i++ {
			f := float32(i) / float32(segments)
			px := x + dx*l*f
			py := y + dy*l*f
			pz := z + dz*l*f
			ss = append(ss, ply.Splat{
				Position: [3]float32{px, py, pz},
				Color:    rgbSplat(0.55*woodShade, 0.3*woodShade, 0.15*woodShade),
			})
		}

		endX, endY, endZ := x+dx*l, y+dy*l, z+dz*l

		if d == 0 {
			// leaf cluster: puff of green points around the branch tip
			for i := 0; i < 40; i++ {
				jx := (rand()*2 - 1) * l * 0.6
				jy := (rand()*2 - 1) * l * 0.6
				jz := (rand()*2 - 1) * l * 0.6
				lg := 0.5 + rand()*0.4
				lr := 0.15 + rand()*0.2
				lb := 0.1 + rand()*0.15
				ss = append(ss, ply.Splat{
					Position: [3]float32{endX + jx, endY + jy, endZ + jz},
					Color:    rgbSplat(lr, lg, lb),
				})
			}
			return
		}

		// build a local frame perpendicular to the branch direction.
		// right = branchDir x worldUp, with a fallback if the branch is
		// nearly vertical (in which case worldUp x branchDir is degenerate).
		var rx, ry, rz float32
		if dx*dx+dz*dz > 0.001 {
			rx, ry, rz = dz, 0, -dx
		} else {
			rx, ry, rz = 1, 0, 0
		}
		rl := float32(math.Sqrt(float64(rx*rx + ry*ry + rz*rz)))
		rx, ry, rz = rx/rl, ry/rl, rz/rl
		fx := dy*rz - dz*ry
		fy := dz*rx - dx*rz
		fz := dx*ry - dy*rx

		const branches = 3
		for c := 0; c < branches; c++ {
			azimuth := (float32(c)/branches + rand()*0.15) * 2 * float32(math.Pi)
			tilt := float32(math.Pi)/6 + rand()*float32(math.Pi)/8
			sinT := float32(math.Sin(float64(tilt)))
			cosT := float32(math.Cos(float64(tilt)))
			cosA := float32(math.Cos(float64(azimuth)))
			sinA := float32(math.Sin(float64(azimuth)))

			ndx := cosT*dx + sinT*(cosA*rx+sinA*fx)
			ndy := cosT*dy + sinT*(cosA*ry+sinA*fy)
			ndz := cosT*dz + sinT*(cosA*rz+sinA*fz)
			nl := float32(math.Sqrt(float64(ndx*ndx + ndy*ndy + ndz*ndz)))
			ndx, ndy, ndz = ndx/nl, ndy/nl, ndz/nl

			newLen := l * (0.6 + rand()*0.15)
			recurse(endX, endY, endZ, ndx, ndy, ndz, newLen, d-1)
		}
	}
	recurse(0, 0, 0, 0, 1, 0, initialLength, depth)
	return ss
}

// aizawaAttractor traces the Aizawa strange attractor. Different flavor
// of chaos than Lorenz - a swirling top with a spike through the center.
func aizawaAttractor(steps int, dt float32) []ply.Splat {
	const a = 0.95
	const b = 0.7
	const c = 0.6
	const d = 3.5
	const e = 0.25
	const f = 0.1

	var ss []ply.Splat
	x, y, z := float32(0.1), float32(0), float32(0)
	for i := 0; i < steps; i++ {
		dx := (z-b)*x - d*y
		dy := d*x + (z-b)*y
		dz := c + a*z - z*z*z/3 - (x*x+y*y)*(1+e*z) + f*z*x*x*x
		x += dx * dt
		y += dy * dt
		z += dz * dt

		hue := float32(i) / float32(steps)
		cr, cg, cb := hsvToRGB(hue, 1, 1)
		ss = append(ss, ply.Splat{
			Position: [3]float32{x * 4, y * 4, z * 4},
			Color:    rgbSplat(cr, cg, cb),
		})
	}
	return ss
}

// kleinBottle: the classic non-orientable surface, using the "figure-8
// immersion". It self-intersects in R3 (that's unavoidable) but is easy
// to see through, and the coloring makes the twist obvious.
func kleinBottle(uSteps, vSteps int, radius, scale float32) []ply.Splat {
	var ss []ply.Splat
	for i := 0; i < uSteps; i++ {
		u := float32(i) / float32(uSteps) * 2 * float32(math.Pi)
		cosU := float32(math.Cos(float64(u)))
		sinU := float32(math.Sin(float64(u)))
		cosHalfU := float32(math.Cos(float64(u / 2)))
		sinHalfU := float32(math.Sin(float64(u / 2)))
		for j := 0; j < vSteps; j++ {
			v := float32(j) / float32(vSteps) * 2 * float32(math.Pi)
			sinV := float32(math.Sin(float64(v)))
			sin2V := float32(math.Sin(float64(2 * v)))

			common := radius + cosHalfU*sinV - sinHalfU*sin2V
			x := scale * common * cosU
			y := scale * common * sinU
			z := scale * (sinHalfU*sinV + cosHalfU*sin2V)

			hue := u / (2 * float32(math.Pi))
			bright := 0.5 + 0.5*float32(math.Cos(float64(v)))
			r, g, b := hsvToRGB(hue, 1, bright)
			ss = append(ss, ply.Splat{
				Position: [3]float32{x, y, z},
				Color:    rgbSplat(r, g, b),
			})
		}
	}
	return ss
}

// fireworks: several bursts scattered in the scene volume. Each burst
// fires particles in random directions, and each particle draws a trail
// that arcs back down under "gravity". Trails fade in brightness and
// shift hue slightly as embers cool.
func fireworks(bursts int, particlesPerBurst int, trailPoints int, area float32) []ply.Splat {
	seed := uint32(0xF17E)
	rand := func() float32 {
		seed = seed*1664525 + 1013904223
		return float32(seed) / float32(1<<32)
	}

	var ss []ply.Splat
	for b := 0; b < bursts; b++ {
		cx := (rand()*2 - 1) * area
		cy := rand()*area*0.7 + area*0.3
		cz := (rand()*2 - 1) * area
		burstHue := rand()

		for p := 0; p < particlesPerBurst; p++ {
			// uniform random direction on the unit sphere
			theta := rand() * 2 * float32(math.Pi)
			phi := float32(math.Acos(float64(rand()*2 - 1)))
			dx := float32(math.Sin(float64(phi))) * float32(math.Cos(float64(theta)))
			dy := float32(math.Sin(float64(phi))) * float32(math.Sin(float64(theta)))
			dz := float32(math.Cos(float64(phi)))
			speed := 3 + rand()*3

			for t := 0; t < trailPoints; t++ {
				tf := float32(t) / float32(trailPoints-1)
				x := cx + dx*speed*tf
				y := cy + dy*speed*tf - 8*tf*tf
				z := cz + dz*speed*tf

				brightness := 1 - tf*0.7
				hueShift := burstHue + tf*0.1
				if hueShift > 1 {
					hueShift -= 1
				}
				cr, cg, cb := hsvToRGB(hueShift, 0.6+tf*0.4, brightness)
				ss = append(ss, ply.Splat{
					Position: [3]float32{x, y, z},
					Color:    rgbSplat(cr, cg, cb),
				})
			}
		}
	}
	return ss
}

// nautilus: a logarithmic spiral with a tube whose radius grows alongside
// it. Colored with cream-and-orange bands running along the shell.
func nautilus(turns float32, pointsPerTurn int, tubeSteps int) []ply.Splat {
	var ss []ply.Splat
	const growth = 0.18 // how fast the spiral opens out
	total := int(turns * float32(pointsPerTurn))

	for i := 0; i < total; i++ {
		t := float32(i) / float32(pointsPerTurn)
		angle := t * 2 * float32(math.Pi)
		r := float32(math.Exp(float64(t * growth)))
		cx := r * float32(math.Cos(float64(angle)))
		cz := r * float32(math.Sin(float64(angle)))
		tubeR := r * 0.35

		outX := float32(math.Cos(float64(angle)))
		outZ := float32(math.Sin(float64(angle)))

		for j := 0; j < tubeSteps; j++ {
			a := float32(j) / float32(tubeSteps) * 2 * float32(math.Pi)
			ca := float32(math.Cos(float64(a)))
			sa := float32(math.Sin(float64(a)))

			x := cx + tubeR*ca*outX
			y := tubeR * sa
			z := cz + tubeR*ca*outZ

			// cream base, with reddish bands modulated by position along spiral
			band := 0.5 + 0.5*float32(math.Sin(float64(t*3*float32(math.Pi))))
			hue := 0.05 + band*0.04
			sat := 0.2 + band*0.35
			val := 0.75 + 0.25*sa
			cr, cg, cb := hsvToRGB(hue, sat, val)
			ss = append(ss, ply.Splat{
				Position: [3]float32{x, y, z},
				Color:    rgbSplat(cr, cg, cb),
			})
		}
	}
	return ss
}

// sierpinskiTetrahedron: recursive tetrahedron fractal. At the leaves,
// each small tet's six edges are drawn as strings of points so the
// self-similar structure is clearly visible.
func sierpinskiTetrahedron(depth int, size float32) []ply.Splat {
	verts := [4][3]float32{
		{1, 1, 1},
		{1, -1, -1},
		{-1, 1, -1},
		{-1, -1, 1},
	}
	edgeSteps := 15

	var ss []ply.Splat
	var recurse func(cx, cy, cz, s float32, d int)
	recurse = func(cx, cy, cz, s float32, d int) {
		if d == 0 {
			var pv [4][3]float32
			for i, v := range verts {
				pv[i] = [3]float32{cx + v[0]*s, cy + v[1]*s, cz + v[2]*s}
			}
			for i := 0; i < 4; i++ {
				for j := i + 1; j < 4; j++ {
					for k := 0; k <= edgeSteps; k++ {
						f := float32(k) / float32(edgeSteps)
						x := pv[i][0] + (pv[j][0]-pv[i][0])*f
						y := pv[i][1] + (pv[j][1]-pv[i][1])*f
						z := pv[i][2] + (pv[j][2]-pv[i][2])*f
						cr := (x/size + 1) / 2
						cg := (y/size + 1) / 2
						cb := (z/size + 1) / 2
						ss = append(ss, ply.Splat{
							Position: [3]float32{x, y, z},
							Color:    rgbSplat(cr, cg, cb),
						})
					}
				}
			}
			return
		}
		ns := s / 2
		for _, v := range verts {
			recurse(cx+v[0]*ns, cy+v[1]*ns, cz+v[2]*ns, ns, d-1)
		}
	}
	recurse(0, 0, 0, size, depth)
	return ss
}

// hopfFibration samples fibers of the Hopf map S3 -> S2, then
// stereographically projects them from R4 into R3. Each base point on S2
// becomes an interlocking ring that never crosses any other ring. Every
// ring gets its own color so you can trace fibers individually.
//
// The math: for a base point (X,Y,Z) on S2, set alpha=acos(Z), beta=atan2(Y,X).
// The fiber is (z1,z2) = (cos(a/2)*e^{i(b+p)/2}, sin(a/2)*e^{i(p-b)/2})
// which closes after psi advances by 4*pi (half angles inside the exponentials).
// We stereographically project (x1,y1,x2,y2) -> (x1,y1,x2)/(1-y2).
//
// Base points near Z=-1 make sin(a/2) close to 1, which puts y2 near 1 for
// some psi and blows up the projection; we clip Z to keep things well behaved.
func hopfFibration(fibers int, pointsPerFiber int, scale float32) []ply.Splat {
	var ss []ply.Splat
	goldenAngle := float32(math.Pi) * (3 - float32(math.Sqrt(5)))

	for i := 0; i < fibers; i++ {
		// distribute base points on S2 with Z in roughly [-0.85, 1.0]
		Zb := 1 - float32(i)/float32(fibers-1)*1.85
		rXY := float32(math.Sqrt(float64(1 - Zb*Zb)))
		theta := goldenAngle * float32(i)
		Xb := rXY * float32(math.Cos(float64(theta)))
		Yb := rXY * float32(math.Sin(float64(theta)))

		alpha := float32(math.Acos(float64(Zb)))
		beta := float32(math.Atan2(float64(Yb), float64(Xb)))
		cosHA := float32(math.Cos(float64(alpha / 2)))
		sinHA := float32(math.Sin(float64(alpha / 2)))

		hue := (beta + float32(math.Pi)) / (2 * float32(math.Pi))
		bright := 0.5 + 0.5*(Zb+1)/2
		cr, cg, cb := hsvToRGB(hue, 1, bright)

		for j := 0; j < pointsPerFiber; j++ {
			psi := float32(j) / float32(pointsPerFiber) * 4 * float32(math.Pi)
			arg1 := (beta + psi) / 2
			arg2 := (psi - beta) / 2

			x1 := cosHA * float32(math.Cos(float64(arg1)))
			y1 := cosHA * float32(math.Sin(float64(arg1)))
			x2 := sinHA * float32(math.Cos(float64(arg2)))
			y2 := sinHA * float32(math.Sin(float64(arg2)))

			denom := 1 - y2
			if denom < 0.01 {
				continue
			}
			rx := x1 / denom * scale
			ry := y1 / denom * scale
			rz := x2 / denom * scale
			ss = append(ss, ply.Splat{
				Position: [3]float32{rx, ry, rz},
				Color:    rgbSplat(cr, cg, cb),
			})
		}
	}
	return ss
}

// supershape: Gielis's superformula in 3D. Two independent radial
// functions control latitude and longitude. Depending on the parameters
// you get stars, gears, flowers, pebbles - a huge range of shapes from
// eight numbers.
func supershape(thetaSteps, phiSteps int, m1, n1a, n1b, n1c, m2, n2a, n2b, n2c, scale float32) []ply.Splat {
	// r(angle) = (|cos(m*angle/4)|^n2 + |sin(m*angle/4)|^n3)^(-1/n1)
	rf := func(m, n1, n2, n3, angle float32) float32 {
		c := float32(math.Cos(float64(m * angle / 4)))
		s := float32(math.Sin(float64(m * angle / 4)))
		t1 := float32(math.Pow(math.Abs(float64(c)), float64(n2)))
		t2 := float32(math.Pow(math.Abs(float64(s)), float64(n3)))
		return float32(math.Pow(float64(t1+t2), -1/float64(n1)))
	}

	var ss []ply.Splat
	for i := 0; i < thetaSteps; i++ {
		theta := float32(i)/float32(thetaSteps)*2*float32(math.Pi) - float32(math.Pi)
		r1 := rf(m1, n1a, n1b, n1c, theta)
		cosT := float32(math.Cos(float64(theta)))
		sinT := float32(math.Sin(float64(theta)))
		for j := 0; j < phiSteps; j++ {
			phi := float32(j)/float32(phiSteps)*float32(math.Pi) - float32(math.Pi)/2
			r2 := rf(m2, n2a, n2b, n2c, phi)
			cosP := float32(math.Cos(float64(phi)))
			sinP := float32(math.Sin(float64(phi)))

			x := scale * r1 * cosT * r2 * cosP
			y := scale * r2 * sinP
			z := scale * r1 * sinT * r2 * cosP

			hue := (theta + float32(math.Pi)) / (2 * float32(math.Pi))
			bright := 0.5 + 0.5*(sinP+1)/2
			cr, cg, cb := hsvToRGB(hue, 1, bright)
			ss = append(ss, ply.Splat{
				Position: [3]float32{x, y, z},
				Color:    rgbSplat(cr, cg, cb),
			})
		}
	}
	return ss
}

// phyllotaxisDisk: the sunflower head pattern. Seed i sits at
// (r*cos(i*goldenAngle), r*sin(i*goldenAngle)) with r = sqrt(i). Given a
// gentle bowl in Y so it isn't flat, this makes a subtle 3D flower head.
func phyllotaxisDisk(seeds int, scale float32) []ply.Splat {
	var ss []ply.Splat
	goldenAngle := float32(math.Pi) * (3 - float32(math.Sqrt(5)))
	maxR := float32(math.Sqrt(float64(seeds - 1)))

	for i := 0; i < seeds; i++ {
		r := float32(math.Sqrt(float64(i)))
		theta := goldenAngle * float32(i)
		x := scale * r * float32(math.Cos(float64(theta))) / maxR
		z := scale * r * float32(math.Sin(float64(theta))) / maxR
		y := 0.3 * scale * (1 - (r/maxR)*(r/maxR))

		// yellow-to-orange radial gradient
		radial := r / maxR
		hue := 0.13 - radial*0.08
		if hue < 0 {
			hue = 0
		}
		sat := 0.8 + 0.2*radial
		val := 1 - radial*0.3
		cr, cg, cb := hsvToRGB(hue, sat, val)
		ss = append(ss, ply.Splat{
			Position: [3]float32{x, y, z},
			Color:    rgbSplat(cr, cg, cb),
		})
	}
	return ss
}

// forest: a chunk of noise terrain, with fractal trees scattered on the
// grass-height band (skipping water and mountain-peak zones). Shows that
// the individual generators compose into scenes.
func forest(terrainSize int, amplitude float32, trees int, treeDepth int) []ply.Splat {
	ss := noiseTerrain(terrainSize, amplitude)

	// same height field as noiseTerrain, so trees sit correctly on the surface
	heightAt := func(x, z float32) float32 {
		fx := x / float32(terrainSize)
		fz := z / float32(terrainSize)
		h := float32(0)
		h += float32(math.Sin(float64(fx*4))) * amplitude
		h += float32(math.Sin(float64(fz*4))) * amplitude
		h += float32(math.Sin(float64(fx*12+fz*8))) * amplitude * 0.3
		h += float32(math.Sin(float64(fx*20-fz*15))) * amplitude * 0.15
		return h
	}

	seed := uint32(0xF04E51)
	rand := func() float32 {
		seed = seed*1664525 + 1013904223
		return float32(seed) / float32(1<<32)
	}

	placed := 0
	attempts := 0
	for placed < trees && attempts < trees*10 {
		attempts++
		tx := rand() * float32(terrainSize)
		tz := rand() * float32(terrainSize)
		h := heightAt(tx, tz)
		// keep to grass-like bands (matches the green zone in noiseTerrain)
		norm := (h/amplitude + 3) / 6
		if norm < 0.4 || norm > 0.75 {
			continue
		}

		treeLen := 2 + rand()*1.5
		tree := fractalTree3D(treeDepth, treeLen, seed^0xCAFEBABE)
		for _, splat := range tree {
			ss = append(ss, ply.Splat{
				Position: [3]float32{
					splat.Position[0] + tx,
					splat.Position[1] + h,
					splat.Position[2] + tz,
				},
				Color: splat.Color,
			})
		}
		placed++
	}
	return ss
}

func writeSplats(dir, name string, splats []ply.Splat) error {
	p := &ply.PLY{
		Header: ply.Header{
			Format: ply.Format{
				Encoding: "binary_little_endian",
				Version:  "1.0",
			},
		},
		Splats: splats,
	}

	path := filepath.Join(dir, name+".ply")
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	defer f.Close()

	if _, err := p.WriteTo(f); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close %s: %w", path, err)
	}

	fmt.Printf("wrote %s (%d splats)\n", path, len(splats))
	return nil
}

func rgbToSH(c float32) float32 {
	const shC0 = 0.28209479177387814
	return (c - 0.5) / shC0
}

func rgbSplat(r, g, b float32) [3]float32 {
	return [3]float32{rgbToSH(r), rgbToSH(g), rgbToSH(b)}
}

func hsvToRGB(h, s, v float32) (float32, float32, float32) {
	i := int(h * 6)
	f := h*6 - float32(i)
	p := v * (1 - s)
	q := v * (1 - f*s)
	t := v * (1 - (1-f)*s)
	switch i % 6 {
	case 0:
		return v, t, p
	case 1:
		return q, v, p
	case 2:
		return p, v, t
	case 3:
		return p, q, v
	case 4:
		return t, p, v
	default:
		return v, p, q
	}
}
