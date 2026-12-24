package main

import "fmt"

const MAX = 9999

type arrInt [MAX]int

func inputData(A *arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func printData(A arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Print(A[i], " ")
	}
	fmt.Println()
}

func idxMin(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] < A[idx] {
			idx = i
		}
	}
	return idx
}

func idxMax(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] > A[idx] {
			idx = i
		}
	}
	return idx
}

func keduaTerkecil(A arrInt, n, min int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] > min && (!*ada || A[i] < *nilai) {
			*ada, *nilai = true, A[i]
		}
	}
}

func keduaTerbesar(A arrInt, n, maks int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] < maks && (!*ada || A[i] > *nilai) {
			*ada, *nilai = true, A[i]
		}
	}
}

func cetakKedua(label string, ada bool, nilai int) {
	if ada {
		fmt.Println(label, nilai)
	} else {
		fmt.Println(label, "tidak ada")
	}
}

func main() {
	var A arrInt
	var n, nilai int
	var ada bool

	fmt.Scan(&n)
	inputData(&A, n)
	fmt.Println("Data:")
	printData(A, n)

	min, maks := idxMin(A, n), idxMax(A, n)
	fmt.Printf("Nilai terkecil: %d (indeks ke-%d)\n", A[min], min)
	fmt.Printf("Nilai terbesar: %d (indeks ke-%d)\n", A[maks], maks)

	keduaTerkecil(A, n, A[min], &ada, &nilai)
	cetakKedua("Terkecil kedua:", ada, nilai)
	keduaTerbesar(A, n, A[maks], &ada, &nilai)
	cetakKedua("Terbesar kedua:", ada, nilai)
}