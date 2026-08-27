package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

type PLY struct {
	Header Header
	Splats []Splat
}

func (p *PLY) WriteTo(w io.Writer) (int64, error) {
	bw := bufio.NewWriter(w)
	cw := &countingWriter{w: bw}

	// header
	fmt.Fprintf(cw, "ply\n")
	fmt.Fprintf(cw, "format binary_little_endian %s\n", p.Header.Format.Version)
	fmt.Fprintf(cw, "element vertex %d\n", len(p.Splats))
	fmt.Fprintf(cw, "property float x\n")
	fmt.Fprintf(cw, "property float y\n")
	fmt.Fprintf(cw, "property float z\n")
	fmt.Fprintf(cw, "property float rot_0\n")
	fmt.Fprintf(cw, "property float rot_1\n")
	fmt.Fprintf(cw, "property float rot_2\n")
	fmt.Fprintf(cw, "property float rot_3\n")
	fmt.Fprintf(cw, "property float scale_0\n")
	fmt.Fprintf(cw, "property float scale_1\n")
	fmt.Fprintf(cw, "property float scale_2\n")
	fmt.Fprintf(cw, "property float opacity\n")
	fmt.Fprintf(cw, "property float f_dc_0\n")
	fmt.Fprintf(cw, "property float f_dc_1\n")
	fmt.Fprintf(cw, "property float f_dc_2\n")
	fmt.Fprintf(cw, "end_header\n")

	// data
	for _, s := range p.Splats {
		if err := binary.Write(cw, binary.LittleEndian, s.Position); err != nil {
			return cw.n, err
		}
		if err := binary.Write(cw, binary.LittleEndian, s.Rotation); err != nil {
			return cw.n, err
		}
		if err := binary.Write(cw, binary.LittleEndian, s.Scale); err != nil {
			return cw.n, err
		}
		if err := binary.Write(cw, binary.LittleEndian, s.Opacity); err != nil {
			return cw.n, err
		}
		if err := binary.Write(cw, binary.LittleEndian, s.Color); err != nil {
			return cw.n, err
		}
	}

	if err := bw.Flush(); err != nil {
		return cw.n, err
	}
	return cw.n, nil
}

type countingWriter struct {
	w io.Writer
	n int64
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}

func (p *PLY) Bytes() ([]byte, error) {
	var buf bytes.Buffer
	_, err := p.WriteTo(&buf)
	return buf.Bytes(), err
}

func float32ToBytes(f float32) []byte {
	bits := math.Float32bits(f)

	buf := make([]byte, 8)

	binary.LittleEndian.PutUint32(buf, bits)
	return buf
}

type offsetType struct {
	offset   int
	typeName string
}

type Format struct {
	Encoding string
	Version  string
}

type Property struct {
	Type string
	Name string
}

type Header struct {
	Format        Format
	VertexElement int
	Properties    []Property
}

type Splat struct {
	Position [3]float32
	Scale    [3]float32
	Rotation [4]float32
	Color    [3]float32
	Opacity  float32
}

func parse(fileName string) (*PLY, error) {
	h := Header{}
	h.Properties = []Property{}

	file, err := os.Open(fileName)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	reader := bufio.NewReader(file)

	firstLine, err := reader.ReadString('\n')
	if err != nil || strings.TrimSpace(firstLine) != "ply" {
		log.Fatal("not ply")
	}

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			log.Fatal(err)
		}

		line = strings.TrimSpace(line)
		if line == "end_header" || len(line) == 0 {
			break
		}

		parts := strings.Fields(line)
		switch parts[0] {
		case "format":
			h.Format = Format{
				Encoding: parts[1],
				Version:  parts[2],
			}
		case "element":
			num, err := strconv.Atoi(parts[2])
			if err != nil {
				log.Fatal(err)
			}
			h.VertexElement = num
		case "property":
			h.Properties = append(h.Properties, Property{
				Type: parts[1],
				Name: parts[2],
			})
		}
	}

	stride := 0
	offsets := map[string]offsetType{}

	for _, v := range h.Properties {
		size, err := sizeOf(v.Type)
		if err != nil {
			log.Fatal(err)
		}

		offsets[v.Name] = offsetType{offset: stride, typeName: v.Type}
		stride += size
	}

	splats := make([]Splat, h.VertexElement)
	splatBuffer := make([]byte, stride)

	var isLittleEndian bool
	if strings.Contains(h.Format.Encoding, "little_endian") {
		isLittleEndian = true
	} else if strings.Contains(h.Format.Encoding, "big_endian") {
		isLittleEndian = false
	} else {
		log.Fatalf("unsupported format encoding: %s", h.Format.Encoding)
	}

	for i := 0; i < h.VertexElement; i++ {
		_, err := io.ReadFull(reader, splatBuffer)
		if err != nil {
			log.Fatal(err)
		}

		splats[i] = parseSplat(splatBuffer, offsets, isLittleEndian)
	}

	return &PLY{
		Header: h,
		Splats: splats,
	}, nil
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

var plyTypeSize = map[string]int{
	"char":    1,
	"int8":    1,
	"uchar":   1,
	"uint8":   1,
	"short":   2,
	"int16":   2,
	"ushort":  2,
	"uint16":  2,
	"int":     4,
	"int32":   4,
	"uint":    4,
	"uint32":  4,
	"float":   4,
	"float32": 4,
	"double":  8,
	"float64": 8,
}

// sizeOf returns the byte size of a PLY scalar type, or an error if the type is unknown
func sizeOf(plyType string) (int, error) {
	n, ok := plyTypeSize[plyType]
	if !ok {
		return 0, fmt.Errorf("plysplat: unknown or unsupported PLY type %q", plyType)
	}
	return n, nil
}
