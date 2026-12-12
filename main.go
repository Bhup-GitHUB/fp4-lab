package main

import (
	"flag"
	"fmt"
	"os"
)

func fail(message string) {
	fmt.Fprintln(os.Stderr, message)
	os.Exit(2)
}

func main() {
	if len(os.Args) < 2 || os.Args[1] != "compare" {
		fail("usage: fp4-lab compare [flags]")
	}
	cmd := os.Args[1]
	flags := flag.NewFlagSet(cmd, flag.ExitOnError)
	dist := flags.String("dist", "mixed", "mixed, normal or outliers")
	n := flags.Int("n", 1<<20, "number of weights")
	seed := flags.Int64("seed", 1, "random seed")
	scale := flags.String("scale", "e4m3", "custom scale: e4m3, pow2 or float32")
	block := flags.Int("block", 16, "custom block size")
	flags.Parse(os.Args[2:])
	if flags.NArg() != 0 {
		fail("unexpected argument: " + flags.Arg(0))
	}
	if *n <= 0 || *block <= 0 {
		fail("n and block must be positive")
	}
	if *dist != "mixed" && *dist != "normal" && *dist != "outliers" {
		fail("unknown distribution: " + *dist)
	}
	if *scale != "e4m3" && *scale != "pow2" && *scale != "float32" {
		fail("unknown scale: " + *scale)
	}
	w, input := weights(*dist, *n, *seed)
	rows := formats
	if *block != 16 || *scale != "e4m3" {
		rows = append(rows, format{fmt.Sprintf("%s/%d", *scale, *block), *block, *scale})
	}
	header("format")
	for _, f := range rows {
		printRow(f.name, measure(f, w, input))
	}
}
