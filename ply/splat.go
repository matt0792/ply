package ply

import (
	"encoding/binary"
	"math"
)

type Splat struct {
	Position [3]float32
	Scale    [3]float32
	Rotation [4]float32
	Color    [3]float32
	Opacity  float32
}

func parseSplat(b []byte, offsets map[string]offsetType, isLittleEndian bool) Splat {
	var s Splat

	getFloat := func(name string) float32 {
		prop, exists := offsets[name]
		if !exists {
			return 0.0
		}

		var bits uint32
		if isLittleEndian {
			bits = binary.LittleEndian.Uint32(b[prop.offset : prop.offset+4])
		} else {
			bits = binary.BigEndian.Uint32(b[prop.offset : prop.offset+4])
		}
		return math.Float32frombits(bits)
	}

	s.Position[0] = getFloat("x")
	s.Position[1] = getFloat("y")
	s.Position[2] = getFloat("z")

	s.Scale[0] = getFloat("scale_0")
	s.Scale[1] = getFloat("scale_1")
	s.Scale[2] = getFloat("scale_2")

	s.Rotation[0] = getFloat("rot_0")
	s.Rotation[1] = getFloat("rot_1")
	s.Rotation[2] = getFloat("rot_2")
	s.Rotation[3] = getFloat("rot_3")

	s.Color[0] = getFloat("f_dc_0")
	s.Color[1] = getFloat("f_dc_1")
	s.Color[2] = getFloat("f_dc_2")

	s.Opacity = getFloat("opacity")

	return s
}
