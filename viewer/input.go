package viewer

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

type updateWrapper struct {
	ebiten.Game
	fn func() error
}

func (uw *updateWrapper) Update() error {
	if err := uw.fn(); err != nil {
		return err
	}

	return uw.Game.Update()
}

func WrapESC(g ebiten.Game) ebiten.Game {
	return &updateWrapper{
		Game: g,
		fn: func() error {
			if ebiten.IsKeyPressed(ebiten.KeyEscape) {
				return ebiten.Termination
			}

			return nil
		},
	}
}

type CameraController interface {
	Update(screenW, screenH int)
	Camera() Camera
}

type OrbitController struct {
	cam        *OrbitCamera
	isDragging bool
	lastMX     int
	lastMY     int
}

func NewOrbitController(cam *OrbitCamera) *OrbitController {
	return &OrbitController{cam: cam}
}

func (c *OrbitController) Camera() Camera { return c.cam }

func (c *OrbitController) Update(screenW, screenH int) {
	halfW := float32(screenW) / 2
	halfH := float32(screenH) / 2

	_, wheelY := ebiten.Wheel()
	if wheelY != 0 {
		mx, my := ebiten.CursorPosition()
		worldX := (float32(mx) - c.cam.PanX - halfW) / c.cam.Zoom
		worldY := (float32(my) - c.cam.PanY - halfH) / c.cam.Zoom
		c.cam.Zoom *= float32(math.Pow(1.1, wheelY))
		c.cam.PanX = float32(mx) - worldX*c.cam.Zoom - halfW
		c.cam.PanY = float32(my) - worldY*c.cam.Zoom - halfH
	}

	if ebiten.IsKeyPressed(ebiten.KeyA) {
		c.cam.PanX += 5
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) {
		c.cam.PanX -= 5
	}
	if ebiten.IsKeyPressed(ebiten.KeyW) {
		c.cam.PanY += 5
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) {
		c.cam.PanY -= 5
	}

	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		mx, my := ebiten.CursorPosition()
		if !c.isDragging {
			c.isDragging = true
			c.lastMX, c.lastMY = mx, my
		} else {
			dx := mx - c.lastMX
			dy := my - c.lastMY
			const sensitivity = 0.007
			c.cam.RotY += float32(dx) * sensitivity
			c.cam.RotX -= float32(dy) * sensitivity
			c.lastMX, c.lastMY = mx, my
		}
	} else {
		c.isDragging = false
	}
}

type FPSController struct {
	cam    *FPSCamera
	lastMX int
	lastMY int
	seeded bool
}

func NewFPSController(cam *FPSCamera) *FPSController {
	return &FPSController{cam: cam}
}

func (c *FPSController) Camera() Camera { return c.cam }

func (c *FPSController) Update(screenW, screenH int) {
	_ = screenW
	_ = screenH

	mx, my := ebiten.CursorPosition()
	if !c.seeded {
		c.lastMX, c.lastMY = mx, my
		c.seeded = true
	}
	dx := mx - c.lastMX
	dy := my - c.lastMY
	c.lastMX, c.lastMY = mx, my

	const lookSensitivity = 0.003
	c.cam.Yaw -= float32(dx) * lookSensitivity
	c.cam.Pitch += float32(dy) * lookSensitivity

	const pitchLimit = float32(math.Pi/2) - 0.01
	if c.cam.Pitch > pitchLimit {
		c.cam.Pitch = pitchLimit
	}
	if c.cam.Pitch < -pitchLimit {
		c.cam.Pitch = -pitchLimit
	}

	speed := float32(0.05)
	if ebiten.IsKeyPressed(ebiten.KeyShift) {
		speed *= 6
	}
	if ebiten.IsKeyPressed(ebiten.KeyN) {
		speed *= 30
	}

	sinYaw := float32(math.Sin(float64(c.cam.Yaw)))
	cosYaw := float32(math.Cos(float64(c.cam.Yaw)))
	fwdX, fwdZ := -sinYaw, -cosYaw
	rightX, rightZ := cosYaw, -sinYaw

	if ebiten.IsKeyPressed(ebiten.KeyW) {
		c.cam.Pos.X += fwdX * speed
		c.cam.Pos.Z += fwdZ * speed
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) {
		c.cam.Pos.X -= fwdX * speed
		c.cam.Pos.Z -= fwdZ * speed
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) {
		c.cam.Pos.X += rightX * speed
		c.cam.Pos.Z += rightZ * speed
	}
	if ebiten.IsKeyPressed(ebiten.KeyA) {
		c.cam.Pos.X -= rightX * speed
		c.cam.Pos.Z -= rightZ * speed
	}
	if ebiten.IsKeyPressed(ebiten.KeySpace) {
		c.cam.Pos.Y -= speed
	}
	if ebiten.IsKeyPressed(ebiten.KeyControl) {
		c.cam.Pos.Y += speed
	}
}

func (c *FPSController) Reseed() { c.seeded = false }
