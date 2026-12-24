# <h1 align="center">Laporan Praktikum Modul [12] - [searching]</h1>
<p align="center">[Paschalis Rolland Setianto Nugroho] - [109092600011]</p>

## Dasar Teori

### A. [deskripsi searching]
Array adalah struktur data yang menyimpan sejumlah elemen bertipe sama dengan ukuran tetap, di mana setiap elemen diakses melalui indeks yang dimulai dari 0. Elemen array dapat berupa tipe dasar maupun tipe bentukan (struct). Karena ukurannya tetap, banyaknya elemen yang terisi biasanya dicatat dalam variabel terpisah (n). Operasi umum pada array antara lain pengisian, penelusuran, pencarian nilai ekstrem, penjumlahan, pembalikan, dan penghapusan elemen dengan menggeser elemen setelahnya ke kiri.

## Guided

### 1. [curah.go]

```go
package main

import "fmt"

const NMAX int = 9999

type arrReal [NMAX]float64

// Procedure bacaData(in/out A : arrReal, in n : integer)
func bacaData(A *arrReal, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

// Procedure cetakData(in A : arrReal, in n : integer)
func cetakData(A arrReal, n int) {
	for i := 0; i < n; i++ {
		if i == n-1 {
			fmt.Printf("%.1f.\n", A[i])
		} else {
			fmt.Printf("%.1f, ", A[i])
		}
	}
}

// Procedure cariMaksMin(in A : arrReal, in n : integer, out iMaks, iMin : integer)
func cariMaksMin(A arrReal, n int, iMaks, iMin *int) {
	*iMaks = 0
	*iMin = 0
	for i := 1; i < n; i++ {
		// Menggunakan > dan < (bukan >= atau <=) agar jika ada nilai sama, indeks pertama yang diambil
		if A[i] > A[*iMaks] {
			*iMaks = i
		}
		if A[i] < A[*iMin] {
			*iMin = i
		}
	}
}

// Function rataRata(A : arrReal, n : integer) -> real
func rataRata(A arrReal, n int) float64 {
	var total float64 = 0
	for i := 0; i < n; i++ {
		total += A[i]
	}
	return total / float64(n)
}

// Procedure balikData(in/out A : arrReal, in n : integer)
func balikData(A *arrReal, n int) {
	var temp float64
	for i := 0; i < n/2; i++ {
		temp = A[i]
		A[i] = A[n-1-i]
		A[n-1-i] = temp
	}
}

func main() {
	var data arrReal
	var n, iMaks, iMin int

	// Baca banyaknya data N
	fmt.Scan(&n)

	// Validasi batas N sesuai soal (1 <= N <= 9999)
	if n >= 1 && n <= NMAX {
		// 1. Baca N data curah hujan
		bacaData(&data, n)

		// 2. Cetak data awal
		fmt.Print("Data awal: ")
		cetakData(data, n)

		// 3. Cari dan cetak nilai tertinggi & terendah beserta posisinya (indeks + 1)
		cariMaksMin(data, n, &iMaks, &iMin)
		fmt.Printf("Tertinggi: %.1f (data ke-%d)\n", data[iMaks], iMaks+1)
		fmt.Printf("Terendah: %.1f (data ke-%d)\n", data[iMin], iMin+1)

		// 4. Hitung dan cetak rata-rata (2 angka di belakang koma)
		fmt.Printf("Rata-rata: %.2f\n", rataRata(data, n))

		// 5. Balik urutan elemen tanpa array bantuan dan cetak hasilnya
		balikData(&data, n)
		fmt.Print("Data setelah dibalik: ")
		cetakData(data, n)
	}
}

```
#### Deskripsi
Program Go ini mengolah data curah hujan yang disimpan dalam array bertipe float64 dengan kapasitas maksimum 9999. Program membaca N data, menampilkannya, mencari nilai tertinggi dan terendah beserta posisinya, menghitung rata-rata, lalu membalik urutan elemen tanpa array bantuan.

## Unguided

### 1. [perpustakaan.go]

```go
package main

import "fmt"

const NMAX = 100

type book struct {
	code, title     string
	borrowed, pages int
}

type books [NMAX]book

func bacaData(T *books, n *int) {
	var code string
	*n = 0
	fmt.Scan(&code)
	for code != "SELESAI" && *n < NMAX {
		T[*n].code = code
		fmt.Scan(&T[*n].title, &T[*n].borrowed, &T[*n].pages)
		*n++
		fmt.Scan(&code)
	}
}

func cetakData(T books, n int) {
	for i := 0; i < n; i++ {
		fmt.Println(T[i].code, T[i].title, T[i].borrowed, T[i].pages)
	}
}

func hapusBuku(T *books, n *int, x int) {
	i := 0
	for i < *n {
		if T[i].borrowed < x {
			for j := i; j < *n-1; j++ {
				T[j] = T[j+1]
			}
			*n--
		} else {
			i++
		}
	}
}

func totalPinjam(T books, n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].borrowed
	}
	return total
}

func idxFavorit(T books, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].borrowed > T[idx].borrowed || T[i].borrowed == T[idx].borrowed && T[i].pages < T[idx].pages {
			idx = i
		}
	}
	return idx
}

func main() {
	var T books
	var n, x int
	bacaData(&T, &n)
	fmt.Scan(&x)

	fmt.Println("Data awal:")
	cetakData(T, n)
	hapusBuku(&T, &n, x)
	fmt.Printf("Data setelah penghapusan (peminjaman >= %d):\n", x)
	if n == 0 {
		fmt.Println("Tidak ada buku tersisa")
		return
	}
	cetakData(T, n)
	fmt.Println("Total peminjaman:", totalPinjam(T, n))
	fmt.Println("Buku paling sering dipinjam:")
	i := idxFavorit(T, n)
	fmt.Println(T[i].code, T[i].title, T[i].borrowed, T[i].pages)
}
```
##### output

https://github.com/rollanpake-d/alpro-11-01/blob/64ee5bb6caa3aa114dcdb36fa72365a7629463b6/praktikum/12-array/unguided/image.png

#### Deskripsi
Program Go ini mengelola data buku perpustakaan menggunakan subprogram: membaca data, menghapus buku dengan peminjaman di bawah batas X, kemudian menampilkan sisa buku, total peminjaman, serta buku yang paling diminati.

<!-- Duplikasi blok "### [nama_soal]" sesuai jumlah folder soal di dalam unguided -->
### 1. "perpustakaan.go"

## Kesimpulan
Praktikum ini mengenalkan penggunaan array untuk menyimpan dan mengolah sekumpulan data bertipe sama, baik tipe dasar (float64) maupun struct. Melalui program curah hujan dan perpustakaan, dipelajari cara mengisi, menelusuri, mencari nilai ekstrem, membalik, serta menghapus elemen array, dengan subprogram agar kode lebih terstruktur dan mudah dipahami.

## Referensi
1. Modul 11_Prosedur - sumber: Modul Informatics lab,Telkom University.