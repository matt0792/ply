package viewer

import "math"

// renderer calls Prepare once per frame to get a Projector holding all values constant across the frame
type Camera interface {
	Prepare(screenW, screenH int) Projector
}

// Projector holds a frames worth of precomputed camera state
type Projector interface {
	Project(p Vec3) (screenX, screenY int, depth float32, visible bool)
	ProjectCov(p Vec3, cov cov3) (angle, radiusA, radiusB float32)
}

type OrbitCamera struct {
	RotX, RotY float32
	Zoom       float32
	PanX, PanY float32
}

type orbitProjector struct {
	cosY, sinY, cosX, sinX float32
	zoom, panX, panY       float32
	halfW, halfH           float32
}

func (c *OrbitCamera) Prepare(screenW, screenH int) Projector {
	return &orbitProjector{
		cosY:  float32(math.Cos(float64(c.RotY))),
		sinY:  float32(math.Sin(float64(c.RotY))),
		cosX:  float32(math.Cos(float64(c.RotX))),
		sinX:  float32(math.Sin(float64(c.RotX))),
		zoom:  c.Zoom,
		panX:  c.PanX,
		panY:  c.PanY,
		halfW: float32(screenW) / 2,
		halfH: float32(screenH) / 2,
	}
}

func (o *orbitProjector) Project(p Vec3) (int, int, float32, bool) {
	rx, ry, rz := rotatePoint(p.X, p.Y, p.Z, o.cosX, o.sinX, o.cosY, o.sinY)
	return int(rx*o.zoom + o.panX + o.halfW),
		int(ry*o.zoom + o.panY + o.halfH),
		rz, true
}

func (o *orbitProjector) ProjectCov(_ Vec3, cov cov3) (float32, float32, float32) {
	// V = Rx * Ry, same composition as rotatePoint, but as a matrix
	// so we can apply it to a matrix instead of a single point.
	v00, v01, v02 := o.cosY, float32(0), o.sinY
	v10, v11, v12 := o.sinX*o.sinY, o.cosX, -o.sinX*o.cosY
	// v20, v21, v22 := o.cosX*-o.sinY, -o.sinX, o.cosX*o.cosY

	// Sigma_view = V * Sigma_world * V^T — only need the top-left 2x2,
	// since only rx, ry ever reach the screen.
	// (row i of V) . Sigma . (row j of V)
	rowDotSigma := func(a0, a1, a2 float32) (float32, float32, float32) {
		x := a0*cov.M00 + a1*cov.M10 + a2*cov.M20
		y := a0*cov.M01 + a1*cov.M11 + a2*cov.M21
		z := a0*cov.M02 + a1*cov.M12 + a2*cov.M22
		return x, y, z
	}
	r0x, r0y, r0z := rowDotSigma(v00, v01, v02)
	r1x, r1y, r1z := rowDotSigma(v10, v11, v12)

	a := r0x*v00 + r0y*v01 + r0z*v02 // Sigma_screen[0][0]
	b := r0x*v10 + r0y*v11 + r0z*v12 // Sigma_screen[0][1] == [1][0]
	c := r1x*v10 + r1y*v11 + r1z*v12 // Sigma_screen[1][1]

	zoom2 := o.zoom * o.zoom
	a, b, c = a*zoom2, b*zoom2, c*zoom2

	// eigen-decompose the 2x2 symmetric matrix [[a,b],[b,c]]
	trace := a + c
	det := a*c - b*b
	disc := float32(math.Sqrt(float64(trace*trace/4 - det)))
	lambda1 := trace/2 + disc
	lambda2 := trace/2 - disc
	if lambda2 < 0 {
		lambda2 = 0 // clamp numerical noise
	}

	angle := float32(math.Atan2(float64(lambda1-a), float64(b)))
	const sigmaExtent = 3 // how many std-devs the drawn ellipse covers
	radiusA := sigmaExtent * float32(math.Sqrt(float64(lambda1)))
	radiusB := sigmaExtent * float32(math.Sqrt(float64(lambda2)))
	return angle, radiusA, radiusB
}

type FPSCamera struct {
	Pos        Vec3
	Yaw, Pitch float32 // radians
	FOV        float32 // vertical, radians
	NearPlane  float32
}

type fpsProjector struct {
	posX, posY, posZ   float32
	sinYaw, cosYaw     float32
	sinPitch, cosPitch float32
	focal              float32
	negNearPlane       float32
	halfW, halfH       int
}

func (c *FPSCamera) Prepare(screenW, screenH int) Projector {
	return &fpsProjector{
		posX:         c.Pos.X,
		posY:         c.Pos.Y,
		posZ:         c.Pos.Z,
		sinYaw:       float32(math.Sin(float64(c.Yaw))),
		cosYaw:       float32(math.Cos(float64(c.Yaw))),
		sinPitch:     float32(math.Sin(float64(c.Pitch))),
		cosPitch:     float32(math.Cos(float64(c.Pitch))),
		focal:        float32(screenH) / (2 * float32(math.Tan(float64(c.FOV)/2))),
		negNearPlane: -c.NearPlane,
		halfW:        screenW / 2,
		halfH:        screenH / 2,
	}
}

func (f *fpsProjector) Project(p Vec3) (int, int, float32, bool) {
	tx := p.X - f.posX
	ty := p.Y - f.posY
	tz := p.Z - f.posZ

	x1 := tx*f.cosYaw - tz*f.sinYaw
	z1 := tx*f.sinYaw + tz*f.cosYaw
	y1 := ty

	y2 := y1*f.cosPitch + z1*f.sinPitch
	z2 := -y1*f.sinPitch + z1*f.cosPitch
	x2 := x1

	if z2 >= f.negNearPlane {
		return 0, 0, 0, false
	}

	invZ := 1.0 / -z2
	scale := f.focal * invZ
	sx := x2 * scale
	sy := y2 * scale

	return int(sx) + f.halfW, int(sy) + f.halfH, z2, true
}

func (f *fpsProjector) ProjectCov(p Vec3, cov cov3) (float32, float32, float32) {
	tx := p.X - f.posX
	ty := p.Y - f.posY
	tz := p.Z - f.posZ

	x1 := tx*f.cosYaw - tz*f.sinYaw
	z1 := tx*f.sinYaw + tz*f.cosYaw
	y1 := ty

	y2 := y1*f.cosPitch + z1*f.sinPitch
	z2 := -y1*f.sinPitch + z1*f.cosPitch
	x2 := x1

	if z2 >= f.negNearPlane {
		return 0, 0, 0
	}

	// W = Rx(pitch) * Ry(yaw): same composition Project() applies to a point,
	// written out as a matrix so it can be applied to Sigma instead.
	w00, w01, w02 := f.cosYaw, float32(0), -f.sinYaw
	w10, w11, w12 := f.sinYaw*f.sinPitch, f.cosPitch, f.cosYaw*f.sinPitch
	w20, w21, w22 := f.sinYaw*f.cosPitch, -f.sinPitch, f.cosYaw*f.cosPitch

	rowDotSigma := func(a0, a1, a2 float32) (float32, float32, float32) {
		x := a0*cov.M00 + a1*cov.M10 + a2*cov.M20
		y := a0*cov.M01 + a1*cov.M11 + a2*cov.M21
		z := a0*cov.M02 + a1*cov.M12 + a2*cov.M22
		return x, y, z
	}
	r0x, r0y, r0z := rowDotSigma(w00, w01, w02)
	r1x, r1y, r1z := rowDotSigma(w10, w11, w12)
	r2x, r2y, r2z := rowDotSigma(w20, w21, w22)

	// Sigma_view = W * Sigma_world * W^T. Unlike the orthographic orbit camera,
	// we need the full 3x3 here — the perspective Jacobian below mixes all
	// three view-space axes, not just the two that reach the screen.
	s00 := r0x*w00 + r0y*w01 + r0z*w02
	s01 := r0x*w10 + r0y*w11 + r0z*w12
	s02 := r0x*w20 + r0y*w21 + r0z*w22
	s11 := r1x*w10 + r1y*w11 + r1z*w12
	s12 := r1x*w20 + r1y*w21 + r1z*w22
	s22 := r2x*w20 + r2y*w21 + r2z*w22

	// Jacobian of the perspective divide, linearized at this splat's own
	// view-space position — this is what makes covariance splatting under
	// perspective position-dependent, unlike the orthographic orbit case.
	invZ := 1.0 / -z2
	j0 := f.focal * invZ             // d(sx)/d(x2) == d(sy)/d(y2)
	jx := f.focal * x2 * invZ * invZ // d(sx)/d(z2)
	jy := f.focal * y2 * invZ * invZ // d(sy)/d(z2)

	a := j0*j0*s00 + 2*j0*jx*s02 + jx*jx*s22
	c := j0*j0*s11 + 2*j0*jy*s12 + jy*jy*s22
	b := j0*j0*s01 + j0*jx*s12 + j0*jy*s02 + jx*jy*s22

	// eigen-decompose the 2x2 symmetric matrix [[a,b],[b,c]] — identical to
	// the orbit camera's ellipse extraction from here down.
	trace := a + c
	det := a*c - b*b
	disc := float32(math.Sqrt(float64(trace*trace/4 - det)))
	lambda1 := trace/2 + disc
	lambda2 := trace/2 - disc
	if lambda2 < 0 {
		lambda2 = 0
	}

	angle := float32(math.Atan2(float64(lambda1-a), float64(b)))
	const sigmaExtent = 3
	radiusA := sigmaExtent * float32(math.Sqrt(float64(lambda1)))
	radiusB := sigmaExtent * float32(math.Sqrt(float64(lambda2)))
	return angle, radiusA, radiusB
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
