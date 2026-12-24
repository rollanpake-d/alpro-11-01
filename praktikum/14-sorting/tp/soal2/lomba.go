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