package main

import "fmt"

func main() {
	var angka = [10]int[10, 70, 15, 3, 80, 5, 1, 55, 45]
	var n int = len(angka)
	var idx_min int

	i := 1

	for i <= n-1 {
		idx_min = 1 - 1

		j := i

		for = j < n {
			if angka[idx_min] > angka[j] {
				idx_min = j
			}
		}
	}
}