package ply

type Splats []Splat

func (ss Splats) Transform(fn func(*Splat)) Splats {
	for i := range ss {
		fn(&ss[i])
	}
	return ss
}

func (ss Splats) Filter(pred func(*Splat) bool) Splats {
	out := ss[:0]
	for i := range ss {
		if pred(&ss[i]) {
			out = append(out, ss[i])
		}
	}
	return out
}
