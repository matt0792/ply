package viewer

import "math"

// renderer calls Prepare once per frame to get a Projector holding all values constant across the frame
type Camera interface {
	Prepare(screenW, screenH int) Projector
}

// Projector holds a frames worth of precomputed camera state
type Projector interface {
	Project(p Vec3) (screenX, screenY int, depth float32, radiusScale float32, visible bool)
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

func (o *orbitProjector) Project(p Vec3) (int, int, float32, float32, bool) {
	rx, ry, rz := rotatePoint(p.X, p.Y, p.Z, o.cosX, o.sinX, o.cosY, o.sinY)
	return int(rx*o.zoom + o.panX + o.halfW),
		int(ry*o.zoom + o.panY + o.halfH),
		rz, o.zoom, true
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

	if z2 >= f.negNearPlane {
		return 0, 0, 0, 0, false
	}

	invZ := 1.0 / -z2
	scale := f.focal * invZ
	sx := x2 * scale
	sy := y2 * scale

	return int(sx) + f.halfW, int(sy) + f.halfH, z2, scale, true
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
