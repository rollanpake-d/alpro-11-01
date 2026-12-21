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

func main() {
	var data tabInt
	var n, i int
	var jarak, minJarak, idx int

	fmt.Scan(&n)
	for i = 0; i < n; i++ {
		fmt.Scan(&data[i])
	}

	insertionSort(&data, n)

	minJarak = data[1] - data[0]
	idx = 0
	for i = 1; i < n-1; i++ {
		jarak = data[i+1] - data[i]
		
		if jarak < minJarak {
			minJarak = jarak
			idx = i
		}
	}

	fmt.Println(data[idx], data[idx+1], minJarak)
}
