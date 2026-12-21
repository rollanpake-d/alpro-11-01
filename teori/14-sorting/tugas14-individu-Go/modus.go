package main

import "fmt"

const NMAX = 1000

type tabInt [NMAX]int

func insertionSort(A *tabInt, n int) {
	var i, j, temp int
	for i = 1; i < n; i++ {
		temp = A[i]
		j = i - 1
		for j >= 0 && A[j] > temp {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = temp
	}
}

func cariModus(A tabInt, n int) int {
	var i, frek, maxFrek, modus int
	modus = A[0]
	maxFrek = 1
	frek = 1
	for i = 1; i < n; i++ {
		if A[i] == A[i-1] {
			frek++
		} else {
			frek = 1
		}
	
		if frek > maxFrek {
			maxFrek = frek
			modus = A[i]
		}
	}
	return modus
}

func main() {
	var data tabInt
	var n, i int

	fmt.Scan(&n)
	for i = 0; i < n; i++ {
		fmt.Scan(&data[i])
	}

	insertionSort(&data, n)
	fmt.Println(cariModus(data, n))
}
