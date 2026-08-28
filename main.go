package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matt0792/ply/viewer"
)

func main() {
	// file, _ := os.ReadFile("./testdata/forest.ply")
	// fPly, _ := ply.Parse(bytes.NewBuffer(file))
	// dPly := fPly.Downsample(1000000)

	// path := "./testdata/forest1000000.ply"
	// f, err := os.Create(path)
	// if err != nil {
	// 	panic(err)
	// }
	// defer f.Close()

	// if _, err := dPly.WriteTo(f); err != nil {
	// 	panic(err)
	// }

	// os.Exit(0)

	dirPath := "./testdata"

	b := viewer.NewBrowser(dirPath)
	g := viewer.WrapESC(b)

	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}

// func cube(size int) []Splat {
// 	const shC0 = 0.28209479177387814
// 	white := float32(0.5 / shC0)

// 	var ss []Splat
// 	for x := 0; x < size; x++ {
// 		for y := 0; y < size; y++ {
// 			for z := 0; z < size; z++ {
// 				ss = append(ss, Splat{
// 					Position: [3]float32{float32(x), float32(y), float32(z)},
// 					Color:    [3]float32{white, white, white},
// 				})
// 			}
// 		}
// 	}
// 	return ss
// }

// func axes(length int) []Splat {
// 	var ss []Splat
// 	for i := 0; i < length; i++ {
// 		f := float32(i)
// 		ss = append(ss,
// 			Splat{Position: [3]float32{f, 0, 0}, Color: rgbSplat(1, 0, 0)},
// 			Splat{Position: [3]float32{0, f, 0}, Color: rgbSplat(0, 1, 0)},
// 			Splat{Position: [3]float32{0, 0, f}, Color: rgbSplat(0, 0, 1)},
// 		)
// 	}
// 	// origin marker in white so you can find it
// 	ss = append(ss, Splat{Position: [3]float32{0, 0, 0}, Color: rgbSplat(1, 1, 1)})
// 	return ss
// }

// func rainbowCube(size int) []Splat {
// 	var ss []Splat
// 	s := float32(size - 1)
// 	if s == 0 {
// 		s = 1
// 	}
// 	for x := 0; x < size; x++ {
// 		for y := 0; y < size; y++ {
// 			for z := 0; z < size; z++ {
// 				r := float32(x) / s
// 				g := float32(y) / s
// 				b := float32(z) / s
// 				ss = append(ss, Splat{
// 					Position: [3]float32{float32(x), float32(y), float32(z)},
// 					Color:    rgbSplat(r, g, b),
// 				})
// 			}
// 		}
// 	}
// 	return ss
// }

// func hollowCube(size int) []Splat {
// 	var ss []Splat
// 	s := float32(size - 1)
// 	if s == 0 {
// 		s = 1
// 	}
// 	for x := 0; x < size; x++ {
// 		for y := 0; y < size; y++ {
// 			for z := 0; z < size; z++ {
// 				onSurface := x == 0 || x == size-1 ||
// 					y == 0 || y == size-1 ||
// 					z == 0 || z == size-1
// 				if !onSurface {
// 					continue
// 				}
// 				r := float32(x) / s
// 				g := float32(y) / s
// 				b := float32(z) / s
// 				ss = append(ss, Splat{
// 					Position: [3]float32{float32(x), float32(y), float32(z)},
// 					Color:    rgbSplat(r, g, b),
// 				})
// 			}
// 		}
// 	}
// 	return ss
// }

// func sphere(radius float32, rings int) []Splat {
// 	var ss []Splat
// 	for i := 0; i <= rings; i++ {
// 		// theta: 0 at north pole, pi at south pole
// 		theta := float32(i) / float32(rings) * float32(math.Pi)
// 		sinT := float32(math.Sin(float64(theta)))
// 		cosT := float32(math.Cos(float64(theta)))
// 		// number of points at this ring scales with sin(theta) so density stays even-ish
// 		pts := int(float32(2*rings) * sinT)
// 		if pts < 1 {
// 			pts = 1
// 		}
// 		for j := 0; j < pts; j++ {
// 			phi := float32(j) / float32(pts) * 2 * float32(math.Pi)
// 			x := radius * sinT * float32(math.Cos(float64(phi)))
// 			y := radius * cosT
// 			z := radius * sinT * float32(math.Sin(float64(phi)))
// 			// color from HSV, hue rotates by longitude, brightness by latitude
// 			r, g, b := hsvToRGB(phi/(2*float32(math.Pi)), 1, 0.5+0.5*cosT)
// 			ss = append(ss, Splat{
// 				Position: [3]float32{x, y, z},
// 				Color:    rgbSplat(r, g, b),
// 			})
// 		}
// 	}
// 	return ss
// }

// func helix(turns int, pointsPerTurn int, radius, height float32) []Splat {
// 	var ss []Splat
// 	total := turns * pointsPerTurn
// 	for i := 0; i < total; i++ {
// 		t := float32(i) / float32(pointsPerTurn)
// 		angle := t * 2 * float32(math.Pi)
// 		x := radius * float32(math.Cos(float64(angle)))
// 		y := (t / float32(turns)) * height
// 		z := radius * float32(math.Sin(float64(angle)))
// 		hue := float32(i) / float32(total)
// 		r, g, b := hsvToRGB(hue, 1, 1)
// 		ss = append(ss, Splat{
// 			Position: [3]float32{x, y, z},
// 			Color:    rgbSplat(r, g, b),
// 		})
// 	}
// 	return ss
// }

// func torus(majorRadius, minorRadius float32, majorSegments, minorSegments int) []Splat {
// 	var ss []Splat
// 	for i := 0; i < majorSegments; i++ {
// 		u := float32(i) / float32(majorSegments) * 2 * float32(math.Pi)
// 		cu := float32(math.Cos(float64(u)))
// 		su := float32(math.Sin(float64(u)))
// 		for j := 0; j < minorSegments; j++ {
// 			v := float32(j) / float32(minorSegments) * 2 * float32(math.Pi)
// 			cv := float32(math.Cos(float64(v)))
// 			sv := float32(math.Sin(float64(v)))
// 			x := (majorRadius + minorRadius*cv) * cu
// 			y := minorRadius * sv
// 			z := (majorRadius + minorRadius*cv) * su
// 			hue := float32(i) / float32(majorSegments)
// 			r, g, b := hsvToRGB(hue, 1, 1)
// 			ss = append(ss, Splat{
// 				Position: [3]float32{x, y, z},
// 				Color:    rgbSplat(r, g, b),
// 			})
// 		}
// 	}
// 	return ss
// }

// func randomCloud(count int, radius float32) []Splat {
// 	// deterministic, easy to reproduce a scene
// 	seed := uint32(12345)
// 	rand := func() float32 {
// 		seed = seed*1664525 + 1013904223
// 		return float32(seed) / float32(1<<32)
// 	}
// 	var ss []Splat
// 	for len(ss) < count {
// 		x := (rand()*2 - 1) * radius
// 		y := (rand()*2 - 1) * radius
// 		z := (rand()*2 - 1) * radius
// 		if x*x+y*y+z*z > radius*radius {
// 			continue // rejection sample so it's actually a sphere, not a cube
// 		}
// 		hue := rand()
// 		r, g, b := hsvToRGB(hue, 1, 1)
// 		ss = append(ss, Splat{
// 			Position: [3]float32{x, y, z},
// 			Color:    rgbSplat(r, g, b),
// 		})
// 	}
// 	return ss
// }

// // spiralGalaxy: log-spiral arms with a dense core. Colored by arm.
// func spiralGalaxy(arms int, pointsPerArm int, radius float32) []Splat {
// 	var ss []Splat
// 	for a := 0; a < arms; a++ {
// 		armPhase := float32(a) / float32(arms) * 2 * float32(math.Pi)
// 		hue := float32(a) / float32(arms)
// 		for i := 0; i < pointsPerArm; i++ {
// 			t := float32(i) / float32(pointsPerArm)
// 			// log spiral: r = a*exp(b*theta)
// 			r := radius * t
// 			theta := armPhase + t*float32(math.Pi)*4
// 			// add some jitter perpendicular to the arm for thickness
// 			jitter := (float32(i%17)/17 - 0.5) * radius * 0.15
// 			jitterY := (float32(i%13)/13 - 0.5) * radius * 0.05
// 			x := r*float32(math.Cos(float64(theta))) + jitter*float32(math.Sin(float64(theta)))
// 			y := jitterY
// 			z := r*float32(math.Sin(float64(theta))) - jitter*float32(math.Cos(float64(theta)))

// 			// brighter toward the center
// 			brightness := 1.0 - t*0.5
// 			rgbR, rgbG, rgbB := hsvToRGB(hue, 0.7, brightness)
// 			ss = append(ss, Splat{
// 				Position: [3]float32{x, y, z},
// 				Color:    rgbSplat(rgbR, rgbG, rgbB),
// 			})
// 		}
// 	}
// 	return ss
// }

// // mobiusStrip: a mobius band. Colored so you can see the twist.
// func mobiusStrip(uSteps, vSteps int, radius, width float32) []Splat {
// 	var ss []Splat
// 	for i := 0; i < uSteps; i++ {
// 		u := float32(i) / float32(uSteps) * 2 * float32(math.Pi)
// 		cosU := float32(math.Cos(float64(u)))
// 		sinU := float32(math.Sin(float64(u)))
// 		cosHalfU := float32(math.Cos(float64(u / 2)))
// 		sinHalfU := float32(math.Sin(float64(u / 2)))
// 		hue := float32(i) / float32(uSteps)
// 		for j := 0; j < vSteps; j++ {
// 			v := (float32(j)/float32(vSteps-1) - 0.5) * width
// 			x := (radius + v*cosHalfU) * cosU
// 			y := v * sinHalfU
// 			z := (radius + v*cosHalfU) * sinU

// 			// brightness varies across the width so you see both faces
// 			b := 0.5 + 0.5*float32(j)/float32(vSteps-1)
// 			r, g, bl := hsvToRGB(hue, 1, b)
// 			ss = append(ss, Splat{
// 				Position: [3]float32{x, y, z},
// 				Color:    rgbSplat(r, g, bl),
// 			})
// 		}
// 	}
// 	return ss
// }

// // wave: a rippled height field, like a stone dropped in a pond.
// func wave(size int, amplitude, frequency float32) []Splat {
// 	var ss []Splat
// 	half := float32(size) / 2
// 	for x := 0; x < size; x++ {
// 		for z := 0; z < size; z++ {
// 			dx := float32(x) - half
// 			dz := float32(z) - half
// 			dist := float32(math.Sqrt(float64(dx*dx + dz*dz)))
// 			y := amplitude * float32(math.Sin(float64(dist*frequency)))
// 			// color by height
// 			norm := (y/amplitude + 1) / 2
// 			r, g, b := hsvToRGB(0.6-norm*0.6, 1, 1)
// 			ss = append(ss, Splat{
// 				Position: [3]float32{float32(x), y, float32(z)},
// 				Color:    rgbSplat(r, g, b),
// 			})
// 		}
// 	}
// 	return ss
// }

// // lorenzAttractor: strange attractor traced out. Very pretty.
// func lorenzAttractor(steps int, dt float32) []Splat {
// 	// classic Lorenz parameters
// 	const sigma = 10.0
// 	const rho = 28.0
// 	const beta = 8.0 / 3.0

// 	var ss []Splat
// 	x, y, z := float32(0.1), float32(0), float32(0)
// 	for i := 0; i < steps; i++ {
// 		dx := sigma * (y - x)
// 		dy := x*(rho-z) - y
// 		dz := x*y - beta*z
// 		x += dx * dt
// 		y += dy * dt
// 		z += dz * dt

// 		hue := float32(i) / float32(steps)
// 		r, g, b := hsvToRGB(hue, 1, 1)
// 		ss = append(ss, Splat{
// 			Position: [3]float32{x, y, z},
// 			Color:    rgbSplat(r, g, b),
// 		})
// 	}
// 	return ss
// }

// // menger: Menger sponge, a classic 3D fractal. Depth 2 or 3 is plenty.
// func menger(depth int, size float32) []Splat {
// 	var ss []Splat
// 	var recurse func(cx, cy, cz, s float32, d int)
// 	recurse = func(cx, cy, cz, s float32, d int) {
// 		if d == 0 {
// 			// color by position for depth cues
// 			r := (cx/size + 1) / 2
// 			g := (cy/size + 1) / 2
// 			b := (cz/size + 1) / 2
// 			ss = append(ss, Splat{
// 				Position: [3]float32{cx, cy, cz},
// 				Color:    rgbSplat(r, g, b),
// 			})
// 			return
// 		}
// 		ns := s / 3
// 		for x := -1; x <= 1; x++ {
// 			for y := -1; y <= 1; y++ {
// 				for z := -1; z <= 1; z++ {
// 					// skip the center of each face and the very center
// 					filled := 0
// 					if x == 0 {
// 						filled++
// 					}
// 					if y == 0 {
// 						filled++
// 					}
// 					if z == 0 {
// 						filled++
// 					}
// 					if filled >= 2 {
// 						continue
// 					}
// 					recurse(cx+float32(x)*ns, cy+float32(y)*ns, cz+float32(z)*ns, ns, d-1)
// 				}
// 			}
// 		}
// 	}
// 	recurse(0, 0, 0, size, depth)
// 	return ss
// }

// // heart: parametric 3D heart. Cheesy but delightful.
// func heart(uSteps, vSteps int, scale float32) []Splat {
// 	var ss []Splat
// 	for i := 0; i < uSteps; i++ {
// 		u := float32(i) / float32(uSteps) * float32(math.Pi)
// 		for j := 0; j < vSteps; j++ {
// 			v := float32(j) / float32(vSteps) * 2 * float32(math.Pi)
// 			// parametric heart from Taubin
// 			sinU := float32(math.Sin(float64(u)))
// 			cosU := float32(math.Cos(float64(u)))
// 			sinV := float32(math.Sin(float64(v)))
// 			cosV := float32(math.Cos(float64(v)))

// 			x := scale * sinU * cosV * (1 - 0.5*sinU)
// 			y := scale * cosU
// 			z := scale * sinU * sinV * (0.4 + 0.3*cosV*cosV)

// 			// pink to deep red gradient by height
// 			t := (cosU + 1) / 2
// 			r, g, b := hsvToRGB(0.95, 0.5+t*0.5, 1)
// 			ss = append(ss, Splat{
// 				Position: [3]float32{x, y, z},
// 				Color:    rgbSplat(r, g, b),
// 			})
// 		}
// 	}
// 	return ss
// }

// // starburst: points along rays outward from origin, like a fireworks freeze-frame.
// func starburst(rays int, pointsPerRay int, maxRadius float32) []Splat {
// 	// deterministic pseudo-random for ray directions
// 	seed := uint32(0xC0FFEE)
// 	rand := func() float32 {
// 		seed = seed*1664525 + 1013904223
// 		return float32(seed) / float32(1<<32)
// 	}

// 	var ss []Splat
// 	for r := 0; r < rays; r++ {
// 		// pick a random point on a sphere
// 		theta := rand() * 2 * float32(math.Pi)
// 		phi := float32(math.Acos(float64(rand()*2 - 1)))
// 		dx := float32(math.Sin(float64(phi))) * float32(math.Cos(float64(theta)))
// 		dy := float32(math.Sin(float64(phi))) * float32(math.Sin(float64(theta)))
// 		dz := float32(math.Cos(float64(phi)))
// 		hue := rand()
// 		for i := 0; i < pointsPerRay; i++ {
// 			t := float32(i) / float32(pointsPerRay-1)
// 			dist := t * maxRadius
// 			// brighter near the origin, fading out
// 			brightness := 1 - t*0.7
// 			rgbR, rgbG, rgbB := hsvToRGB(hue, 1, brightness)
// 			ss = append(ss, Splat{
// 				Position: [3]float32{dx * dist, dy * dist, dz * dist},
// 				Color:    rgbSplat(rgbR, rgbG, rgbB),
// 			})
// 		}
// 	}
// 	return ss
// }

// // trefoilKnot: the classic overhand knot, parametric.
// func trefoilKnot(steps int, tubeSteps int, tubeRadius float32) []Splat {
// 	var ss []Splat
// 	for i := 0; i < steps; i++ {
// 		t := float32(i) / float32(steps) * 2 * float32(math.Pi)
// 		// trefoil knot parametric equations
// 		sinT := float32(math.Sin(float64(t)))
// 		cosT := float32(math.Cos(float64(t)))
// 		sin2T := float32(math.Sin(float64(2 * t)))
// 		cos2T := float32(math.Cos(float64(2 * t)))
// 		sin3T := float32(math.Sin(float64(3 * t)))

// 		cx := sinT + 2*sin2T
// 		cy := cosT - 2*cos2T
// 		cz := -sin3T

// 		// rough tangent for tube orientation
// 		tx := cosT + 4*cos2T
// 		ty := -sinT + 4*sin2T
// 		tz := -3 * float32(math.Cos(float64(3*t)))
// 		tLen := float32(math.Sqrt(float64(tx*tx + ty*ty + tz*tz)))
// 		tx, ty, tz = tx/tLen, ty/tLen, tz/tLen

// 		// arbitrary perpendicular via cross with up
// 		nx := ty*0 - tz*1
// 		ny := tz*0 - tx*0
// 		nz := tx*1 - ty*0
// 		nLen := float32(math.Sqrt(float64(nx*nx + ny*ny + nz*nz)))
// 		if nLen == 0 {
// 			nx, ny, nz = 1, 0, 0
// 		} else {
// 			nx, ny, nz = nx/nLen, ny/nLen, nz/nLen
// 		}
// 		// binormal
// 		bx := ty*nz - tz*ny
// 		by := tz*nx - tx*nz
// 		bz := tx*ny - ty*nx

// 		hue := float32(i) / float32(steps)
// 		for j := 0; j < tubeSteps; j++ {
// 			a := float32(j) / float32(tubeSteps) * 2 * float32(math.Pi)
// 			ca := float32(math.Cos(float64(a)))
// 			sa := float32(math.Sin(float64(a)))
// 			x := cx + tubeRadius*(ca*nx+sa*bx)
// 			y := cy + tubeRadius*(ca*ny+sa*by)
// 			z := cz + tubeRadius*(ca*nz+sa*bz)

// 			r, g, b := hsvToRGB(hue, 1, 1)
// 			ss = append(ss, Splat{
// 				Position: [3]float32{x, y, z},
// 				Color:    rgbSplat(r, g, b),
// 			})
// 		}
// 	}
// 	return ss
// }

// // gridPlanes: three perpendicular colored grid planes, useful for orientation.
// func gridPlanes(size int, spacing float32) []Splat {
// 	var ss []Splat
// 	fs := float32(size) * spacing / 2
// 	for i := -size / 2; i <= size/2; i++ {
// 		f := float32(i) * spacing
// 		for j := -size / 2; j <= size/2; j++ {
// 			g := float32(j) * spacing
// 			// XY plane (blue-tinted)
// 			ss = append(ss, Splat{
// 				Position: [3]float32{f, g, 0},
// 				Color:    rgbSplat(0.2, 0.2, 0.8),
// 			})
// 			// XZ plane (green-tinted)
// 			ss = append(ss, Splat{
// 				Position: [3]float32{f, 0, g},
// 				Color:    rgbSplat(0.2, 0.8, 0.2),
// 			})
// 			// YZ plane (red-tinted)
// 			ss = append(ss, Splat{
// 				Position: [3]float32{0, f, g},
// 				Color:    rgbSplat(0.8, 0.2, 0.2),
// 			})
// 		}
// 		_ = fs
// 	}
// 	return ss
// }

// // noiseTerrain: pseudo-fractal terrain via summed sines. Colored by height.
// func noiseTerrain(size int, amplitude float32) []Splat {
// 	var ss []Splat
// 	for x := 0; x < size; x++ {
// 		fx := float32(x) / float32(size)
// 		for z := 0; z < size; z++ {
// 			fz := float32(z) / float32(size)
// 			// sum of a few sines at different frequencies
// 			h := float32(0)
// 			h += float32(math.Sin(float64(fx*4))) * amplitude
// 			h += float32(math.Sin(float64(fz*4))) * amplitude
// 			h += float32(math.Sin(float64(fx*12+fz*8))) * amplitude * 0.3
// 			h += float32(math.Sin(float64(fx*20-fz*15))) * amplitude * 0.15

// 			// color: low = blue (water), mid = green, high = white
// 			norm := (h/amplitude + 3) / 6
// 			if norm < 0 {
// 				norm = 0
// 			}
// 			if norm > 1 {
// 				norm = 1
// 			}
// 			var r, g, b float32
// 			switch {
// 			case norm < 0.35:
// 				// water blue
// 				r, g, b = 0.1, 0.3, 0.7
// 			case norm < 0.65:
// 				// green
// 				r, g, b = 0.2, 0.6, 0.2
// 			case norm < 0.85:
// 				// brown
// 				r, g, b = 0.5, 0.4, 0.2
// 			default:
// 				// snow
// 				r, g, b = 0.95, 0.95, 0.95
// 			}
// 			ss = append(ss, Splat{
// 				Position: [3]float32{float32(x), h, float32(z)},
// 				Color:    rgbSplat(r, g, b),
// 			})
// 		}
// 	}
// 	return ss
// }

// // spiralStaircase: a staircase you could walk down in FPS mode.
// func spiralStaircase(steps int, stepDepth, stepHeight, innerRadius, outerRadius float32) []Splat {
// 	var ss []Splat
// 	for step := 0; step < steps; step++ {
// 		angle := float32(step) * float32(math.Pi) / 8
// 		cosA := float32(math.Cos(float64(angle)))
// 		sinA := float32(math.Sin(float64(angle)))
// 		y := float32(step) * stepHeight
// 		hue := float32(step) / float32(steps)
// 		r, g, b := hsvToRGB(hue, 0.6, 1)

// 		// fill the step from inner to outer radius, with some depth
// 		rSteps := int((outerRadius - innerRadius) / 0.3)
// 		dSteps := int(stepDepth / 0.3)
// 		for ri := 0; ri <= rSteps; ri++ {
// 			rr := innerRadius + float32(ri)*(outerRadius-innerRadius)/float32(rSteps)
// 			for di := 0; di <= dSteps; di++ {
// 				d := (float32(di)/float32(dSteps) - 0.5) * stepDepth
// 				// sweep a small arc for this step
// 				for as := 0; as < 4; as++ {
// 					aa := angle + float32(as)*float32(math.Pi)/32
// 					cA := float32(math.Cos(float64(aa)))
// 					sA := float32(math.Sin(float64(aa)))
// 					x := rr*cA + d*sinA
// 					z := rr*sA - d*cosA
// 					ss = append(ss, Splat{
// 						Position: [3]float32{x, y, z},
// 						Color:    rgbSplat(r, g, b),
// 					})
// 				}
// 				_ = cosA
// 				_ = sinA
// 			}
// 		}
// 	}
// 	return ss
// }

// func writeSplats(dir, name string, splats []ply.Splat) error {
// 	p := &PLY{
// 		Header: Header{
// 			Format: Format{
// 				Encoding: "binary_little_endian",
// 				Version:  "1.0",
// 			},
// 		},
// 		Splats: splats,
// 	}

// 	path := filepath.Join(dir, name+".ply")
// 	f, err := os.Create(path)
// 	if err != nil {
// 		return fmt.Errorf("create %s: %w", path, err)
// 	}
// 	defer f.Close()

// 	if _, err := p.WriteTo(f); err != nil {
// 		return fmt.Errorf("write %s: %w", path, err)
// 	}
// 	if err := f.Close(); err != nil {
// 		return fmt.Errorf("close %s: %w", path, err)
// 	}

// 	fmt.Printf("wrote %s (%d splats)\n", path, len(splats))
// 	return nil
// }

// func writeAllDemos(dir string) error {
// 	if err := os.MkdirAll(dir, 0755); err != nil {
// 		return fmt.Errorf("mkdir %s: %w", dir, err)
// 	}

// 	scenes := []struct {
// 		name   string
// 		splats []ply.Splat
// 	}{
// 		{"cube", cube(30)},
// 		{"axes", axes(30)},
// 		{"rainbow_cube", rainbowCube(30)},
// 		{"hollow_cube", hollowCube(40)},
// 		{"sphere", sphere(15, 60)},
// 		{"helix", helix(6, 200, 8, 30)},
// 		{"torus", torus(10, 3, 120, 40)},
// 		{"random_cloud", randomCloud(20000, 15)},
// 		{"axes_with_hollow_cube", append(axes(20), hollowCube(30)...)},
// 		{"spiral_galaxy", spiralGalaxy(4, 2000, 20)},
// 		{"mobius_strip", mobiusStrip(200, 30, 10, 6)},
// 		{"wave", wave(80, 3, 0.4)},
// 		{"lorenz_attractor", lorenzAttractor(15000, 0.005)},
// 		{"menger_sponge", menger(3, 27)},
// 		{"heart", heart(60, 100, 8)},
// 		{"starburst", starburst(30, 100, 15)},
// 		{"trefoil_knot", trefoilKnot(400, 30, 0.8)},
// 		{"grid_planes", gridPlanes(20, 1)},
// 		{"noise_terrain", noiseTerrain(80, 4)},
// 		{"spiral_staircase", spiralStaircase(40, 3, 0.4, 2, 6)},
// 	}

// 	for _, s := range scenes {
// 		if err := writeSplats(dir, s.name, s.splats); err != nil {
// 			return err
// 		}
// 	}
// 	return nil
// }

// func rgbToSH(c float32) float32 {
// 	const shC0 = 0.28209479177387814
// 	return (c - 0.5) / shC0
// }

// func rgbSplat(r, g, b float32) [3]float32 {
// 	return [3]float32{rgbToSH(r), rgbToSH(g), rgbToSH(b)}
// }

// func hsvToRGB(h, s, v float32) (float32, float32, float32) {
// 	i := int(h * 6)
// 	f := h*6 - float32(i)
// 	p := v * (1 - s)
// 	q := v * (1 - f*s)
// 	t := v * (1 - (1-f)*s)
// 	switch i % 6 {
// 	case 0:
// 		return v, t, p
// 	case 1:
// 		return q, v, p
// 	case 2:
// 		return p, v, t
// 	case 3:
// 		return p, q, v
// 	case 4:
// 		return t, p, v
// 	default:
// 		return v, p, q
// 	}
// }
