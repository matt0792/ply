package ply

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"
)

type PLY struct {
	Header Header
	Splats Splats
}

func Parse(rd io.Reader) (*PLY, error) {
	reader := bufio.NewReader(rd)

	h := Header{
		Properties: []Property{},
	}

	firstLine, err := reader.ReadString('\n')
	if err != nil || strings.TrimSpace(firstLine) != "ply" {
		return nil, errors.New("not ply")
	}

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return nil, err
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
				return nil, err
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
			return nil, err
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
		return nil, fmt.Errorf("unsupported format encoding: %s", h.Format.Encoding)
	}

	for i := 0; i < h.VertexElement; i++ {
		_, err := io.ReadFull(reader, splatBuffer)
		if err != nil {
			return nil, err
		}

		splats[i] = parseSplat(splatBuffer, offsets, isLittleEndian)
	}

	return &PLY{
		Header: h,
		Splats: splats,
	}, nil
}

func StreamDownsample(rd io.Reader, n int, minOpacity float32) (*PLY, error) {
	reader := bufio.NewReader(rd)

	h := Header{
		Properties: []Property{},
	}

	firstLine, err := reader.ReadString('\n')
	if err != nil || strings.TrimSpace(firstLine) != "ply" {
		return nil, errors.New("not ply")
	}

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return nil, err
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
				return nil, err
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
			return nil, err
		}

		offsets[v.Name] = offsetType{offset: stride, typeName: v.Type}
		stride += size
	}

	var isLittleEndian bool
	if strings.Contains(h.Format.Encoding, "little_endian") {
		isLittleEndian = true
	} else if strings.Contains(h.Format.Encoding, "big_endian") {
		isLittleEndian = false
	} else {
		return nil, fmt.Errorf("unsupported format encoding: %s", h.Format.Encoding)
	}

	if n == 0 {
		n = h.VertexElement
	}
	if n > h.VertexElement {
		n = h.VertexElement
	}
	if n < 0 {
		n = 0
	}

	reservoir := make([]Splat, 0, n)
	splatBuffer := make([]byte, stride)

	kept := 0
	for i := 0; i < h.VertexElement; i++ {
		_, err := io.ReadFull(reader, splatBuffer)
		if err != nil {
			return nil, err
		}

		splat := parseSplat(splatBuffer, offsets, isLittleEndian)

		// opacity is stored as a logit
		opacity := 1 / (1 + float32(math.Exp(float64(-splat.Opacity))))
		if opacity < minOpacity {
			continue
		}
		kept++

		if len(reservoir) < n {
			reservoir = append(reservoir, splat)
			continue
		}

		j := rand.IntN(kept)
		if j < n {
			reservoir[j] = splat
		}
	}

	return &PLY{
		Header: Header{
			Format:        h.Format,
			VertexElement: len(reservoir),
			Properties:    h.Properties,
		},
		Splats: reservoir,
	}, nil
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

func (p *PLY) Downsample(n int) *PLY {
	if n >= len(p.Splats) {
		n = len(p.Splats)
	}
	if n < 0 {
		n = 0
	}

	src := make([]Splat, len(p.Splats))
	copy(src, p.Splats)

	for i := 0; i < n; i++ {
		j := i + rand.IntN(len(src)-i)
		src[i], src[j] = src[j], src[i]
	}

	return &PLY{
		Header: p.Header,
		Splats: src[:n],
	}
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

func sizeOf(plyType string) (int, error) {
	n, ok := plyTypeSize[plyType]
	if !ok {
		return 0, fmt.Errorf("plysplat: unknown or unsupported PLY type %q", plyType)
	}
	return n, nil
}
