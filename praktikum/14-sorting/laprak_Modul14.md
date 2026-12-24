# <h1 align="center">Laporan Praktikum Modul [14] - [sorting]</h1>
<p align="center">[Paschalis Rolland Setianto Nugroho] - [109092600011]</p>

## Dasar Teori

### A. [deskripsi sorting]
Sorting (pengurutan) adalah proses menyusun data dalam array berdasarkan kriteria tertentu, secara ascending (menaik) atau descending (menurun). Selection sort mencari elemen ekstrem pada bagian yang belum terurut, lalu menukarnya ke posisi yang sesuai. Insertion sort mengambil elemen satu per satu dan menyisipkannya ke posisi yang tepat pada bagian yang sudah terurut. Data yang terurut memungkinkan pencarian dengan binary search, yang membagi dua ruang pencarian berulang kali.

## Guided

### 1. [urutcari.go]

```go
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
```
#### Deskripsi
Program Go ini membaca N bilangan bulat ke dalam array, lalu mengurutkannya secara ascending menggunakan insertion sort. Setelah itu, program mencari Q bilangan dengan binary search dan menampilkan indeks ditemukannya serta banyaknya langkah pencarian, atau keterangan tidak ditemukan.

## Unguided

### 1. [penonton.go]

```go
package main

import "fmt"

const NMAX = 100

type Penonton struct {
	ID, NomorKursi int
	Nama           string
}

type arrPenonton [NMAX]Penonton

func selectionSortKursi(T *arrPenonton, n int) {
	for i := 0; i < n-1; i++ {
		min := i
		for j := i + 1; j < n; j++ {
			if T[j].NomorKursi < T[min].NomorKursi {
				min = j
			}
		}
		T[i], T[min] = T[min], T[i]
	}
}

func cariKursi(T arrPenonton, n, k int) int {
	kiri, kanan := 0, n-1
	for kiri <= kanan {
		tengah := (kiri + kanan) / 2
		if T[tengah].NomorKursi == k {
			return tengah
		} else if T[tengah].NomorKursi < k {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return -1
}

func main() {
	var T arrPenonton
	var n, q, k int
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].NomorKursi)
	}

	selectionSortKursi(&T, n)
	fmt.Println("=== DAFTAR PENONTON (URUT NOMOR KURSI) ===")
	for i := 0; i < n; i++ {
		fmt.Printf("Kursi %d: %s (ID %d)\n", T[i].NomorKursi, T[i].Nama, T[i].ID)
	}

	fmt.Println("=== HASIL PENCARIAN ===")
	fmt.Scan(&q)
	for i := 0; i < q; i++ {
		fmt.Scan(&k)
		if idx := cariKursi(T, n, k); idx != -1 {
			fmt.Printf("Kursi %d ditempati %s\n", k, T[idx].Nama)
		} else {
			fmt.Printf("Kursi %d kosong\n", k)
		}
	}
}
```
##### output

https://github.com/rollanpake-d/alpro-11-01/blob/14c40055071b707ec3e927f2b5989cb5fafac880/praktikum/14-sorting/unguided/image.png

#### Deskripsi
Program Go ini membaca data penonton (ID, nama, nomor kursi), lalu mengurutkannya berdasarkan nomor kursi secara ascending menggunakan selection sort. Program menampilkan daftar terurut, kemudian memeriksa kursi yang ditanyakan dengan binary search, apakah ditempati atau kosong.

<!-- Duplikasi blok "### [nama_soal]" sesuai jumlah folder soal di dalam unguided -->
### 1. "penonton.go"

## Kesimpulan
Praktikum ini mengenalkan konsep sorting pada array menggunakan insertion sort dan selection sort. Melalui program urutcari dan penonton, dipelajari cara mengurutkan data bertipe dasar maupun struct, lalu memanfaatkan data terurut untuk pencarian dengan binary search, dengan subprogram agar kode lebih terstruktur.

## Referensi
1. Modul 14_Sorting - sumber: Modul Informatics lab,Telkom University.
2. Modul algoritma pemrograman Universitas Indonesia