package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"strconv"
)

func fail(message string) {
	fmt.Fprintln(os.Stderr, message)
	os.Exit(2)
}

func main() {
	if len(os.Args) < 2 || os.Args[1] != "compare" && os.Args[1] != "sweep-block" {
		fail("usage: fp4-lab compare|sweep-block [flags]")
	}
	cmd := os.Args[1]
	flags := flag.NewFlagSet(cmd, flag.ExitOnError)
	dist := flags.String("dist", "mixed", "mixed, normal or outliers")
	n := flags.Int("n", 1<<20, "number of weights")
	seed := flags.Int64("seed", 1, "random seed")
	scale := flags.String("scale", "e4m3", "custom scale: e4m3, pow2 or float32")
	block := 16
	if cmd == "compare" {
		flags.IntVar(&block, "block", 16, "custom block size")
	}
	flags.Parse(os.Args[2:])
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
