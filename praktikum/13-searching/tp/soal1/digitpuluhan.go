package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return x / 10 % 10
}

func idxPuluhanMax(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		p, q := puluhan(A[i]), puluhan(A[idx])
		if p > q || p == q && A[i] > A[idx] {
			idx = i
		}
	}
	return idx
}

func idxPuluhanMin(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		p, q := puluhan(A[i]), puluhan(A[idx])
		if p < q || p == q && A[i] < A[idx] {
			idx = i
		}
	}
	return idx
}

func main() {
	var A arrInt
	var n int
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
	fmt.Println("Digit puluhan terbesar:", A[idxPuluhanMax(A, n)])
	fmt.Println("Digit puluhan terkecil:", A[idxPuluhanMin(A, n)])
}