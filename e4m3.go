package main

import "math"

func encode8(x float32) byte {
	sign := byte(math.Float32bits(x) >> 31) << 7
	x = abs(x)
	if x >= 448 {
		return sign | 126
	}
	lo, hi := byte(0), byte(126)
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		if decode8(mid) <= x {
			lo = mid
		} else {
			hi = mid
		}
	}
	mid := (decode8(lo) + decode8(hi)) / 2
	if x > mid || x == mid && hi%2 == 0 {
		return sign | hi
	}
	return sign | lo
}

func decode8(code byte) float32 {
	exp := int(code>>3 & 15)
	mant := int(code & 7)
	if exp == 15 && mant == 7 {
		return float32(math.NaN())
	}
	x := float32(mant) / 512
	if exp != 0 {
		x = float32(math.Ldexp(float64(8+mant), exp-10))
	}
	if code&128 != 0 {
		return -x
	}
	return x
}
