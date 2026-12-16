package main

import "fmt"

const NMAX int = 1000

type tabArray [NMAX]int

func hitungMean(A tabArray, n int) float64 {
	var total int
	var i int
	total = 0
	for i = 0; i < n; i++ {
		total = total + A[i]
	}
	return float64(total) / float64(n)
}

func insertionSort(A *tabArray, n int) {
	var i, j, temp int
	for i = 1; i < n; i++ {
		temp = A[i]
		j = i - 1
		for j >= 0 && A[j] > temp {
			A[j+1] = A[j]
			j = j - 1
		}
		A[j+1] = temp
	}
}

func cariMedian(A tabArray, n int) float64 {
	if n%2 == 1 {
		return float64(A[n/2])
	}
	return float64(A[n/2-1]+A[n/2]) / 2.0
}

func main() {
	var data tabArray
	var n, i int

	fmt.Scan(&n)
	for i = 0; i < n; i++ {
		fmt.Scan(&data[i])
	}

	mean := hitungMean(data, n)
	insertionSort(&data, n)
	median := cariMedian(data, n)

	fmt.Printf("Mean : %.2f\n", mean)
	fmt.Printf("Median : %.2f\n", median)
}