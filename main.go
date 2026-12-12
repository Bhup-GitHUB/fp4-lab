package main

import (
	"bytes"
	"flag"
	"fmt"
	"math"
	"os"
	"strconv"
)

func fail(message string) {
	fmt.Fprintln(os.Stderr, message)
	os.Exit(2)
}

func main() {
	const usage = "usage: fp4-lab compare|sweep-block|show|size [flags]"
	if len(os.Args) < 2 {
		fail(usage)
	}
	cmd := os.Args[1]
	flags := flag.NewFlagSet(cmd, flag.ExitOnError)
	var value float64
	switch cmd {
	case "size":
		params := flags.Float64("params", 671e9, "number of parameters")
		flags.Parse(os.Args[2:])
		if flags.NArg() != 0 || *params < 1 || *params >= 1<<59 || math.Trunc(*params) != *params {
			fail("expected a positive integer parameter count below 2^59")
		}
		size(int64(*params))
		return
	case "show":
		flags.Float64Var(&value, "value", 0.0137, "first weight")
	case "compare", "sweep-block":
	case "-h", "--help":
		fmt.Println(usage)
		return
	default:
		fail(usage)
	}
	dist := flags.String("dist", "mixed", "mixed, normal or outliers")
	n := flags.Int("n", 1<<20, "number of weights")
	seed := flags.Int64("seed", 1, "random seed")
	scale := flags.String("scale", "e4m3", "custom scale: e4m3, pow2 or float32")
	block := 16
	if cmd != "sweep-block" {
		flags.IntVar(&block, "block", 16, "custom block size")
	}
	flags.Parse(os.Args[2:])
	if math.IsNaN(value) || math.Abs(value) > math.MaxFloat32 {
		fail("expected a finite float32 value")
	}
	if flags.NArg() != 0 {
		fail("unexpected argument: " + flags.Arg(0))
	}
	if *n <= 0 || block <= 0 {
		fail("n and block must be positive")
	}
	if *dist != "mixed" && *dist != "normal" && *dist != "outliers" {
		fail("unknown distribution: " + *dist)
	}
	if *scale != "e4m3" && *scale != "pow2" && *scale != "float32" {
		fail("unknown scale: " + *scale)
	}
	w, input := weights(*dist, *n, *seed)
	if cmd == "sweep-block" {
		sweep(w, input, *scale)
		return
	}
	rows := formats
	if block != 16 || *scale != "e4m3" {
		rows = append(rows, format{fmt.Sprintf("%s/%d", *scale, block), block, *scale})
	}
	if cmd == "show" {
		w[0] = float32(value)
		show(rows, w)
		return
	}
	header("format")
	for _, f := range rows {
		printRow(f.name, measure(f, w, input))
	}
}

func sweep(w []float32, input []float64, scale string) {
	var csv bytes.Buffer
	fmt.Fprintln(&csv, "block,bits_per_weight,mse,snr_db,max_abs,zeroed_fraction,matvec_relative_error")
	header("block")
	for _, size := range []int{4, 8, 16, 32, 64, 128, 0} {
		f := format{strconv.Itoa(size), size, scale}
		if size == 0 {
			f = format{"whole", 0, "float32"}
		}
		m := measure(f, w, input)
		printRow(f.name, m)
		fmt.Fprintf(&csv, "%s,%g,%g,%g,%g,%g,%g\n", f.name, m.bits, m.mse, m.snr, m.maxErr, m.zeroed, m.matvec)
	}
	if err := os.WriteFile("block.csv", csv.Bytes(), 0644); err != nil {
		fail(err.Error())
	}
}

func show(rows []format, w []float32) {
	fmt.Printf("weight[0] = %g\n", w[0])
	fmt.Printf("%-12s %8s %13s %13s %13s %13s\n", "format", "code", "block scale", "global scale", "decoded", "abs error")
	for _, f := range rows {
		global := f.global(w)
		local := f.local(w[:min(f.block, len(w))], global)
		code, q := f.round(w[0], local, global)
		bits := fmt.Sprintf("%04b", code)
		if f.name == "fp8" {
			bits = fmt.Sprintf("%08b", code)
		}
		fmt.Printf("%-12s %8s %13.7g %13.7g %13.7g %13.7g\n", f.name, bits, local, global, q, abs(q-w[0]))
	}
}

func size(n int64) {
	fmt.Printf("%-8s %18s %12s\n", "format", "bytes", "GB")
	for _, name := range []string{"fp16", "fp8", "mxfp4", "nvfp4"} {
		bytes := 2 * n
		for _, f := range formats {
			if f.name == name {
				bytes = (f.bits(n) + 7) / 8
			}
		}
		fmt.Printf("%-8s %18d %12.3f\n", name, bytes, float64(bytes)/1e9)
	}
}
