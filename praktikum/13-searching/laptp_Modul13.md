# <h1 align="center">Tugas Pendahuluan Modul [13] - [13-searching]</h1>
<p align="center">[Paschalis Rolland Setianto Nugroho] - [109092600011]</p>

### 1. digitpuluhan.go
```go
package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return x / 10 % 10
}

func idxPuluhanMax(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		p, q := puluhan(A[i]), puluhan(A[idx])
		if p > q || p == q && A[i] > A[idx] {
			idx = i
		}
	}
	return idx
}

func idxPuluhanMin(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		p, q := puluhan(A[i]), puluhan(A[idx])
		if p < q || p == q && A[i] < A[idx] {
			idx = i
		}
	}
	return idx
}

func main() {
	var A arrInt
	var n int
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
	fmt.Println("Digit puluhan terbesar:", A[idxPuluhanMax(A, n)])
	fmt.Println("Digit puluhan terkecil:", A[idxPuluhanMin(A, n)])
}
```

##### Output
https://github.com/rollanpake-d/alpro-11-01/blob/7989128e9fd94a421ba36cbc6a596b8779afd5a3/praktikum/13-searching/tp/soal1/image.png

#### Deskripsi
Program ini membaca N bilangan bulat positif ke dalam array, lalu mencari bilangan dengan digit puluhan terbesar dan terkecil. Jika digit puluhannya sama, dipilih bilangan paling besar untuk kategori terbesar dan paling kecil untuk kategori terkecil.

### 2. lomba.go

```go
package main

import "fmt"

const NMAX = 100

type Peserta struct {
	id, nama      string
	nilai, durasi int
}

type TabPeserta [NMAX]Peserta

func idxTerbaik(T TabPeserta, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].nilai > T[idx].nilai || T[i].nilai == T[idx].nilai && T[i].durasi < T[idx].durasi {
			idx = i
		}
	}
	return idx
}

func idxTerendah(T TabPeserta, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].nilai < T[idx].nilai || T[i].nilai == T[idx].nilai && T[i].durasi > T[idx].durasi {
			idx = i
		}
	}
	return idx
}

func diAtasRata(T TabPeserta, n int) int {
	total, jumlah := 0, 0
	for i := 0; i < n; i++ {
		total += T[i].nilai
	}
	rata := float64(total) / float64(n)
	for i := 0; i < n; i++ {
		if float64(T[i].nilai) > rata {
			jumlah++
		}
	}
	return jumlah
}

func cetak(p Peserta) {
	fmt.Println(p.id, p.nama, p.nilai, p.durasi)
}

func main() {
	var T TabPeserta
	var n int
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
	}
	fmt.Println("Peserta terbaik:")
	cetak(T[idxTerbaik(T, n)])
	fmt.Println("Peserta dengan nilai terendah:")
	cetak(T[idxTerendah(T, n)])
	fmt.Println("Jumlah peserta di atas rata-rata:", diAtasRata(T, n))
}
```

##### Output
https://github.com/rollanpake-d/alpro-11-01/blob/7989128e9fd94a421ba36cbc6a596b8779afd5a3/praktikum/13-searching/tp/soal2/image.png

#### Deskripsi
Program ini membaca data peserta lomba (ID, nama, nilai, durasi), lalu mencari peserta terbaik (nilai tertinggi, durasi tercepat jika seri) dan peserta bernilai terendah (durasi terlama jika seri). Program juga menghitung jumlah peserta dengan nilai di atas rata-rata.

## Kesimpulan
Kedua program menerapkan konsep searching pada array, yaitu pencarian nilai ekstrem dengan menelusuri elemen satu per satu dan menyimpan indeksnya, tanpa mengurutkan data. Kriteria tambahan digunakan saat terdapat nilai yang sama, dan subprogram membuat kode lebih terstruktur serta mudah dipahami.