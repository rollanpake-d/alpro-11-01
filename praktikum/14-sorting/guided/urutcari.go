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

func insertionSortAsc(A *arrInt, n int) {
	for i := 1; i < n; i++ {
		temp, j := A[i], i
		for j > 0 && A[j-1] > temp {
			A[j] = A[j-1]
			j--
		}
		A[j] = temp
	}
}

func binarySearch(A arrInt, n, x int, langkah *int) int {
	kiri, kanan := 0, n-1
	*langkah = 0
	for kiri <= kanan {
		tengah := (kiri + kanan) / 2
		*langkah++
		if A[tengah] == x {
			return tengah
		} else if A[tengah] < x {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return -1
}

func main() {
	var A arrInt
	var n, q, x, langkah int

	fmt.Scan(&n)
	inputData(&A, n)
	insertionSortAsc(&A, n)
	fmt.Print("Data terurut: ")
	printData(A, n)

	fmt.Scan(&q)
	for i := 0; i < q; i++ {
		fmt.Scan(&x)
		idx := binarySearch(A, n, x, &langkah)
		if idx != -1 {
			fmt.Printf("%d ditemukan pada indeks ke-%d (%d langkah)\n", x, idx, langkah)
		} else {
			fmt.Printf("%d tidak ditemukan (%d langkah)\n", x, langkah)
		}
	}
}