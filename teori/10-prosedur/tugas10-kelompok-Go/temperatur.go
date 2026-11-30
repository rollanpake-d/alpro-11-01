package main

import "fmt"

func konversiSuhu(c float64) {
	r := (4.0 / 5.0) * c
	f := (9.0/5.0)*c + 32.0
	k := c + 273.15
	fmt.Printf("%gR %gF %gK\n", r, f, k)
}

func main() {
	var c float64
	fmt.Scan(&c)
	konversiSuhu(c)
}