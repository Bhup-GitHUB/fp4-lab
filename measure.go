package main

import "math"

type metrics struct {
	bits, mse, snr, maxErr, zeroed, matvec float64
}

func measure(f format, w []float32, input []float64) metrics {
	global := f.global(w)
	block := f.block
	if block == 0 {
		block = len(w)
	}
	var local float32
	var signal, noise, worst, nonzero, lost float64
	var y, yq, output, residual float64
	for i, x := range w {
		if i%block == 0 {
			local = f.local(w[i:i+min(block, len(w)-i)], global)
		}
		_, q := f.round(x, local, global)
		d := float64(x) - float64(q)
		signal += float64(x) * float64(x)
		noise += d * d
		worst = max(worst, math.Abs(d))
		if x != 0 {
			nonzero++
			if q == 0 {
				lost++
			}
		}

		v := input[i%cols]
		y += float64(x) * v
		yq += float64(q) * v
		if (i+1)%cols == 0 || i == len(w)-1 {
			output += y * y
			residual += (y - yq) * (y - yq)
			y, yq = 0, 0
		}
	}
	n := float64(len(w))
	return metrics{
		bits:   float64(f.bits(int64(len(w)))) / n,
		mse:    noise / n,
		snr:    10 * math.Log10(signal/noise),
		maxErr: worst,
		zeroed: lost / max(nonzero, 1),
		matvec: math.Sqrt(residual / output),
	}
}
