package main

import "math"

type format struct {
	name  string
	block int
	scale string
}

var formats = []format{
	{"single", 0, "float32"},
	{"mxfp4", 32, "pow2"},
	{"nvfp4", 16, "e4m3"},
	{"fp8", 0, "float32"},
}

func (f format) bits(n int64) int64 {
	if f.name == "fp8" {
		return 8*n + 32
	}
	if f.block == 0 {
		return 4*n + 32
	}
	blocks := (n-1)/int64(f.block) + 1
	switch f.scale {
	case "float32":
		return 4*n + 32*blocks
	case "pow2":
		return 4*n + 8*blocks
	default:
		return 4*n + 8*blocks + 32
	}
}

func peak(w []float32) float32 {
	var p float32
	for _, x := range w {
		p = max(p, abs(x))
	}
	return p
}

func (f format) global(w []float32) float32 {
	switch {
	case f.name == "fp8":
		return peak(w) / 448
	case f.block == 0:
		return peak(w) / 6
	case f.scale == "e4m3":
		return peak(w) / (448 * 6)
	default:
		return 1
	}
}

func (f format) local(w []float32, global float32) float32 {
	if f.block == 0 {
		return 1
	}
	s := peak(w) / 6
	if s == 0 || global == 0 {
		return 0
	}
	switch f.scale {
	case "pow2":
		return float32(math.Exp2(math.Ceil(math.Log2(float64(s)))))
	case "e4m3":
		return decode8(encode8(s / global))
	default:
		return s
	}
}

func (f format) round(x, local, global float32) (byte, float32) {
	if local == 0 || global == 0 {
		return 0, 0
	}
	if f.name == "fp8" {
		code := encode8(x / global)
		return code, decode8(code) * global
	}
	code := encode(x / (local * global))
	return code, decode(code) * local * global
}
