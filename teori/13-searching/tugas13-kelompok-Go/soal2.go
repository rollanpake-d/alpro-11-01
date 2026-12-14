package main

import "fmt"

const NMAX = 100

type TabInt [NMAX]int

func main() {
	var A, B, Hasil TabInt
	var n, m, k int
	var ketemu bool

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}

	fmt.Scan(&m)
	for i := 0; i < m; i++ {
		fmt.Scan(&B[i])
	}

	k = 0

	for i := 0; i < n; i++ {
		ketemu = false

		for j := 0; j < m; j++ {
			if A[i] == B[j] {
				ketemu = true
			}
		}

		if ketemu {
			Hasil[k] = A[i]
			k++
		}
	}

	fmt.Print("[")
	for i := 0; i < k; i++ {
		fmt.Print(Hasil[i])
		if i < k-1 {
			fmt.Print(", ")
		}
	}
	fmt.Println("]")
}