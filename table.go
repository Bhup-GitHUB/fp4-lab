package main

import "fmt"

func header(label string) {
	fmt.Printf("%-12s %6s %11s %8s %11s %8s %8s\n", label, "bits/w", "mse", "snr(dB)", "max abs", "zeroed", "matvec")
}

func printRow(label string, m metrics) {
	fmt.Printf("%-12s %6.3f %11.4e %8.2f %11.4e %7.2f%% %7.2f%%\n",
		label, m.bits, m.mse, m.snr, m.maxErr, 100*m.zeroed, 100*m.matvec)
}
