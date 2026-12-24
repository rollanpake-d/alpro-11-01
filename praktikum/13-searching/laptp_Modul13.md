# <h1 align="center">Tugas Pendahuluan Modul [13] - [13-searching]</h1>
<p align="center">[Paschalis Rolland Setianto Nugroho] - [109092600011]</p>

### 1. pelamar.go
```go
package main

import "fmt"

const NMAX = 100

type applicant struct {
	id, name     string
	testGrade    float64
	testDuration int
}

type applicants [NMAX]applicant

func salinLolos(A applicants, n int, batas float64, B *applicants, m *int) {
	*m = 0
	for i := 0; i < n; i++ {
		if A[i].testGrade >= batas {
			B[*m] = A[i]
			*m++
		}
	}
}

func rataDurasi(B applicants, m int) float64 {
	total := 0
	for i := 0; i < m; i++ {
		total += B[i].testDuration
	}
	return float64(total) / float64(m)
}

func main() {
	var A, B applicants
	var n, m int
	var batas float64

	// baca data sampai "END"
	for {
		var id string
		fmt.Scan(&id)
		if id == "END" {
			break
		}
		fmt.Scan(&A[n].name, &A[n].testGrade, &A[n].testDuration)
		A[n].id = id
		n++
	}
	fmt.Scan(&batas)

	salinLolos(A, n, batas, &B, &m)

	fmt.Println("Data awal:")
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %.1f %d\n", A[i].id, A[i].name, A[i].testGrade, A[i].testDuration)
	}

	if m == 0 {
		fmt.Println("Tidak ada pelamar yang lolos")
		return
	}

	fmt.Printf("Pelamar lolos (nilai >= %.1f):\n", batas)
	for i := 0; i < m; i++ {
		fmt.Printf("%s %s %.1f %d\n", B[i].id, B[i].name, B[i].testGrade, B[i].testDuration)
	}
	fmt.Println("Jumlah pelamar lolos:", m)
	fmt.Printf("Rata-rata durasi: %.2f menit\n", rataDurasi(B, m))
}
```

##### Output
https://github.com/rollanpake-d/alpro-11-01/blob/1ad54b792d2acc9ff4b19c21b2799161cf901e60/praktikum/12-array/tp/soal1_pelamar/image.png

#### Deskripsi
Program ini membaca data pelamar (ID, nama, nilai tes, dan durasi tes) hingga kata "END", lalu menyalin pelamar yang nilainya memenuhi batas ke array baru. Program menampilkan data awal, daftar pelamar lolos, jumlahnya, serta rata-rata durasi tes mereka.

### 2. nama.go

```go
package main

import "fmt"

const NMAX = 9999

type arrString [NMAX]string

func bacaData(A *arrString, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func cetakData(A arrString, n int) {
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(A[i])
	}
	fmt.Println(".")
}

func sisipData(A *arrString, n *int, p int, x string) {
	for i := *n; i >= p; i-- {
		A[i] = A[i-1]
	}
	A[p-1] = x
	*n = *n + 1
}

func hapusData(A *arrString, n *int, q int) {
	for i := q - 1; i < *n-1; i++ {
		A[i] = A[i+1]
	}
	*n = *n - 1
}

func main() {
	var A arrString
	var n, p, q int
	var x string

	fmt.Scan(&n)
	bacaData(&A, n)
	fmt.Scan(&p, &x)
	fmt.Scan(&q)

	fmt.Print("Data awal: ")
	cetakData(A, n)

	sisipData(&A, &n, p, x)
	fmt.Print("Setelah penyisipan: ")
	cetakData(A, n)

	hapusData(&A, &n, q)
	fmt.Print("Setelah penghapusan: ")
	cetakData(A, n)
}
```

##### Output
https://github.com/rollanpake-d/alpro-11-01/blob/1ad54b792d2acc9ff4b19c21b2799161cf901e60/praktikum/12-array/tp/soal2_nama/image.png

#### Deskripsi
Program ini menyimpan sejumlah nama dalam array, lalu menyisipkan satu nama baru pada posisi p dengan menggeser elemen ke kanan, dan menghapus nama pada posisi q dengan menggeser elemen ke kiri. Isi array ditampilkan sebelum perubahan serta setelah setiap operasi.

## Kesimpulan
Kedua program menerapkan array untuk mengelola sekumpulan data dengan bantuan subprogram. Program pelamar menggunakan array bertipe struct untuk menyaring data dan menghitung rata-rata, sedangkan program nama mempraktikkan penyisipan dan penghapusan elemen dengan cara menggeser isi array.