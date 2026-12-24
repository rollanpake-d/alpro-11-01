# <h1 align="center">Tugas Pendahuluan Modul [14] - [14-sorting]</h1>
<p align="center">[Paschalis Rolland Setianto Nugroho] - [109092600011]</p>

### 1. digitpuluhan.go
```go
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
```

##### Output
https://github.com/rollanpake-d/alpro-11-01/blob/bbefda8b8bf675b16bc24d134016efd5670b9a36/praktikum/14-sorting/tp/soal1/image.png

#### Deskripsi
Program ini membaca N bilangan bulat positif ke dalam array, lalu mengurutkannya dengan insertion sort berdasarkan digit puluhan secara ascending (nilai bilangan jika digitnya sama). Setelah itu, sequential search menampilkan semua bilangan berdigit puluhan D atau "tidak ada".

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

func selectionSortPeserta(T *TabPeserta, n int) {
	for i := 0; i < n-1; i++ {
		idx := i
		for j := i + 1; j < n; j++ {
			if T[j].nilai > T[idx].nilai || T[j].nilai == T[idx].nilai && T[j].durasi < T[idx].durasi {
				idx = j
			}
		}
		T[i], T[idx] = T[idx], T[i]
	}
}

func cariID(T TabPeserta, n int, id string) int {
	for i := 0; i < n; i++ {
		if T[i].id == id {
			return i
		}
	}
	return -1
}

func main() {
	var T TabPeserta
	var n int
	var id string
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
	}
	fmt.Scan(&id)

	selectionSortPeserta(&T, n)
	fmt.Println("Data setelah diurutkan:")
	for i := 0; i < n; i++ {
		fmt.Println(T[i].id, T[i].nama, T[i].nilai, T[i].durasi)
	}

	if i := cariID(T, n, id); i != -1 {
		fmt.Printf("Peserta %s (%s) berada di peringkat ke-%d\n", id, T[i].nama, i+1)
	} else {
		fmt.Printf("Peserta dengan ID %s tidak ditemukan\n", id)
	}
}
```

##### Output
https://github.com/rollanpake-d/alpro-11-01/blob/bbefda8b8bf675b16bc24d134016efd5670b9a36/praktikum/14-sorting/tp/soal2/image.png

#### Deskripsi
Program ini membaca data peserta lomba (ID, nama, nilai, durasi), lalu mengurutkannya dengan selection sort berdasarkan nilai secara descending (durasi tercepat jika nilainya sama). Peringkat peserta kemudian dicari berdasarkan ID menggunakan sequential search.

## Kesimpulan
Kedua program menerapkan pengurutan dan pencarian data pada array. Insertion sort dan selection sort digunakan untuk mengurutkan data berdasarkan kriteria utama dan kriteria tambahan, sedangkan sequential search digunakan untuk menemukan data tertentu. Penggunaan subprogram membuat kode lebih terstruktur serta mudah dipahami.