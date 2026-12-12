package main

import "math"

var e2m1 = [...]float32{0, 0.5, 1, 1.5, 2, 3, 4, 6}

func encode(x float32) byte {
	sign := byte(math.Float32bits(x) >> 31) << 3
	x = abs(x)
	for i := byte(0); i < 7; i++ {
		mid := (e2m1[i] + e2m1[i+1]) / 2
		if x < mid || x == mid && i%2 == 0 {
			return sign | i
		}
	}
	return sign | 7
}

func decode(code byte) float32 {
	x := e2m1[code&7]
	if code&8 != 0 {
		return -x
	}
	return x
}

func abs(x float32) float32 {
	return float32(math.Abs(float64(x)))
}
