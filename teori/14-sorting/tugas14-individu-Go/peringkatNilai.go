package main

import "fmt"

const NMAX = 100

type mahasiswa struct {
	nama  string
	uts   int
	uas   int
	tugas int
	akhir float64
}

type tabMhs [NMAX]mahasiswa

func hitungNilai(u, a, g int) float64 {
	return float64(3*u+4*a+3*g) / 10
}

func insertionSort(A *tabMhs, n int) {
	var i, j int
	var temp mahasiswa
	for i = 1; i < n; i++ {
		temp = A[i]
		j = i - 1
		for j >= 0 && (A[j].akhir < temp.akhir ||
			(A[j].akhir == temp.akhir && A[j].nama > temp.nama)) {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = temp
	}
}

func main() {
	var data tabMhs
	var n, i int

	fmt.Scan(&n)
	for i = 0; i < n; i++ {
		fmt.Scan(&data[i].nama, &data[i].uts, &data[i].uas, &data[i].tugas)
		data[i].akhir = hitungNilai(data[i].uts, data[i].uas, data[i].tugas)
	}

	insertionSort(&data, n)

	for i = 0; i < n; i++ {
		fmt.Println(data[i].nama, data[i].akhir)
	}
}
