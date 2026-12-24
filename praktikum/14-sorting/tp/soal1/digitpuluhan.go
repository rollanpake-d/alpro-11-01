package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return x / 10 % 10
}

func insertionSortPuluhan(A *arrInt, n int) {
	for i := 1; i < n; i++ {
		temp, j := A[i], i
		for j > 0 && (puluhan(A[j-1]) > puluhan(temp) || puluhan(A[j-1]) == puluhan(temp) && A[j-1] > temp) {
			A[j] = A[j-1]
			j--
		}
		A[j] = temp
	}
}

func cariPuluhan(A arrInt, n, d int) {
	ada := false
	fmt.Printf("Bilangan dengan digit puluhan %d: ", d)
	for i := 0; i < n; i++ {
		if puluhan(A[i]) == d {
			fmt.Print(A[i], " ")
			ada = true
		}
	}
	if !ada {
		fmt.Print("tidak ada")
	}
	fmt.Println()
}

func main() {
	var A arrInt
	var n, d int
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
	fmt.Scan(&d)

	insertionSortPuluhan(&A, n)
	fmt.Print("Data setelah sorting: ")
	for i := 0; i < n; i++ {
		fmt.Print(A[i], " ")
	}
	fmt.Println()
	cariPuluhan(A, n, d)
}