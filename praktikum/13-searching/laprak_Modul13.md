# <h1 align="center">Laporan Praktikum Modul [12] - [searching]</h1>
<p align="center">[Paschalis Rolland Setianto Nugroho] - [109092600011]</p>

## Dasar Teori

### A. [deskripsi searching]
Searching (pencarian) adalah proses menemukan data tertentu di dalam sekumpulan data, misalnya array. Pada sequential search, elemen diperiksa satu per satu dari awal sampai data ditemukan atau seluruh elemen habis, sehingga data tidak perlu terurut. Binary search membagi dua ruang pencarian berulang kali, tetapi mensyaratkan data terurut. Pencarian nilai ekstrem (terkecil atau terbesar) dilakukan dengan menelusuri seluruh elemen dan menyimpan indeks elemen yang paling memenuhi syarat.

## Guided

### 1. [minmax.go]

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
```
#### Deskripsi
Program Go ini membaca N bilangan bulat ke dalam array, lalu mencari nilai terkecil dan terbesar beserta indeksnya, serta nilai terkecil kedua dan terbesar kedua dengan menelusuri array tanpa mengurutkannya. Jika nilai kedua tidak ada, program menampilkan "tidak ada".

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

func idxGanjilMin(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].NomorKursi%2 != 0 && (idx == -1 || T[i].NomorKursi < T[idx].NomorKursi) {
			idx = i
		}
	}
	return idx
}

func idxGenapMax(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].NomorKursi%2 == 0 && (idx == -1 || T[i].NomorKursi > T[idx].NomorKursi) {
			idx = i
		}
	}
	return idx
}

func cetakPenonton(p Penonton) {
	fmt.Printf("ID: %d | Nama: %s | Kursi: %d\n", p.ID, p.Nama, p.NomorKursi)
}

func main() {
	var T arrPenonton
	var n int
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].NomorKursi)
	}

	fmt.Println("=== KURSI GANJIL (NOMOR TERKECIL) ===")
	if i := idxGanjilMin(T, n); i != -1 {
		cetakPenonton(T[i])
	} else {
		fmt.Println("Tidak ada penonton kursi ganjil")
	}

	fmt.Println("=== KURSI GENAP (NOMOR TERBESAR) ===")
	if i := idxGenapMax(T, n); i != -1 {
		cetakPenonton(T[i])
	} else {
		fmt.Println("Tidak ada penonton kursi genap")
	}
}
```
##### output

https://github.com/rollanpake-d/alpro-11-01/blob/7989128e9fd94a421ba36cbc6a596b8779afd5a3/praktikum/13-searching/unguided/image.png

#### Deskripsi
Program Go ini membaca data penonton (ID, nama, nomor kursi), lalu mencari penonton kursi ganjil bernomor terkecil dan penonton kursi genap bernomor terbesar. Indeks bernilai -1 menandakan tidak ada penonton yang memenuhi syarat.

<!-- Duplikasi blok "### [nama_soal]" sesuai jumlah folder soal di dalam unguided -->
### 1. "penonton.go"

## Kesimpulan
Praktikum ini mengenalkan konsep searching pada array, khususnya pencarian nilai ekstrem dengan penelusuran berurutan. Melalui program minmax dan penonton, dipelajari cara mencari nilai terkecil, terbesar, dan data yang memenuhi syarat tertentu tanpa mengurutkan data, dengan subprogram agar kode lebih terstruktur.

## Referensi
1. Modul 13_Searching - sumber: Modul Informatics lab,Telkom University.