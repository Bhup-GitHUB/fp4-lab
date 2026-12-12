package main

import (
	"math"
	"math/rand"
)

const cols = 256

func weights(dist string, n int, seed int64) ([]float32, []float64) {
	r := rand.New(rand.NewSource(seed))
	w := make([]float32, n)
	std := 0.02
	for i := range w {
		if dist == "mixed" && i%cols == 0 {
			std = 0.0005 * math.Pow(1000, r.Float64())
		}
		x := std * r.NormFloat64()
		if dist == "outliers" && r.Float64() < 0.01 {
			x *= 50
		}
		w[i] = float32(x)
	}
	input := make([]float64, cols)
	for i := range input {
		input[i] = r.NormFloat64()
	}
	return w, input
}
