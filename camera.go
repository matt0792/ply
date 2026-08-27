package main

import "math"

// Camera is the interface both modes satisfy. The renderer calls Prepare
// once per frame to get a Projector holding all values constant across the
// frame, then calls Project on that Projector for every splat.
type Camera interface {
	Prepare() Projector
}

// Projector holds a frame's worth of precomputed camera state so the
// per-splat call is as cheap as possible.
type Projector interface {
	Project(p Vec3) (screenX, screenY int, depth float32, radiusScale float32, visible bool)
}

// OrbitCamera rotates the world around the origin and projects orthographically.
type OrbitCamera struct {
	RotX, RotY float32
	Zoom       float32
	PanX, PanY float32
}

type orbitProjector struct {
	cosY, sinY, cosX, sinX float32
	zoom, panX, panY       float32
}

func (c *OrbitCamera) Prepare() Projector {
	return &orbitProjector{
		cosY: float32(math.Cos(float64(c.RotY))),
		sinY: float32(math.Sin(float64(c.RotY))),
		cosX: float32(math.Cos(float64(c.RotX))),
		sinX: float32(math.Sin(float64(c.RotX))),
		zoom: c.Zoom,
		panX: c.PanX,
		panY: c.PanY,
	}
}

func (o *orbitProjector) Project(p Vec3) (int, int, float32, float32, bool) {
	rx, ry, rz := rotatePoint(p.X, p.Y, p.Z, o.cosX, o.sinX, o.cosY, o.sinY)
	return int(rx*o.zoom + o.panX + screenWidth/2),
		int(ry*o.zoom + o.panY + screenHeight/2),
		rz, 1.0, true
}

// FPSCamera has a position in the world and looks along yaw/pitch.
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
}

func (c *FPSCamera) Prepare() Projector {
	return &fpsProjector{
		posX:         c.Pos.X,
		posY:         c.Pos.Y,
		posZ:         c.Pos.Z,
		sinYaw:       float32(math.Sin(float64(c.Yaw))),
		cosYaw:       float32(math.Cos(float64(c.Yaw))),
		sinPitch:     float32(math.Sin(float64(c.Pitch))),
		cosPitch:     float32(math.Cos(float64(c.Pitch))),
		focal:        float32(screenHeight) / (2 * float32(math.Tan(float64(c.FOV)/2))),
		negNearPlane: -c.NearPlane,
	}
}

func (f *fpsProjector) Project(p Vec3) (int, int, float32, float32, bool) {
	tx := p.X - f.posX
	ty := p.Y - f.posY
	tz := p.Z - f.posZ

	x1 := tx*f.cosYaw - tz*f.sinYaw
	z1 := tx*f.sinYaw + tz*f.cosYaw
	y1 := ty

	y2 := y1*f.cosPitch + z1*f.sinPitch
	z2 := -y1*f.sinPitch + z1*f.cosPitch
	x2 := x1

	// Camera looks toward -Z; anything with z2 >= -nearPlane is behind or too close.
	if z2 >= f.negNearPlane {
		return 0, 0, 0, 0, false
	}

	invZ := 1.0 / -z2
	scale := f.focal * invZ
	sx := x2 * scale
	sy := y2 * scale

	// depth: z2 is negative for visible points; more negative = farther.
	// Ascending z2 order = far to near.
	return int(sx) + screenWidth/2, int(sy) + screenHeight/2, z2, scale / 100, true
}
