package main

import "fmt"

const NMAX int = 10

type kandidat struct {
	noUrut      int
	nama        string
	jumlahSuara int
}

type tabKandidat [NMAX]kandidat

func inputData(T *tabKandidat, n int) {
	var i int
	for i = 0; i < n; i++ {
		fmt.Scan(&T[i].noUrut, &T[i].nama)
		T[i].jumlahSuara = 0
	}
}

func hitungSuara(T *tabKandidat, n, m int) {
	var i, j, pilihan int
	for i = 0; i < m; i++ {
		fmt.Scan(&pilihan)
		for j = 0; j < n; j++ {
			if T[j].noUrut == pilihan {
				T[j].jumlahSuara = T[j].jumlahSuara + 1
			}
		}
	}
}

func hitungPersen(suara, total int) float64 {
	return float64(suara) / float64(total) * 100
}

func cariPemenang(T tabKandidat, n int) int {
	var i, idxMax int
	idxMax = 0
	for i = 1; i < n; i++ {
		if T[i].jumlahSuara > T[idxMax].jumlahSuara {
			idxMax = i
		}
	}
	return idxMax
}

func main() {
	var data tabKandidat
	var n, m, i, pemenang int

	fmt.Scan(&n, &m)
	inputData(&data, n)
	hitungSuara(&data, n, m)

	fmt.Println("Hasil Pemilihan Umum")
	for i = 0; i < n; i++ {
		fmt.Printf("%d %s: %d (%.2f %%)\n", data[i].noUrut, data[i].nama, data[i].jumlahSuara, hitungPersen(data[i].jumlahSuara, m))
	}

	pemenang = cariPemenang(data, n)
	fmt.Printf("RT selanjutnya adalah %s\n", data[pemenang].nama)
}