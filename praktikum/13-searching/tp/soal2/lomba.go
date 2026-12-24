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