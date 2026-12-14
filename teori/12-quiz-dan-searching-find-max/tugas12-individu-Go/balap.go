package main

import "fmt"

type Pembalap struct {
	nama     string
	waktuLap float64
	topSpeed int
	pitStop  int
	poin     int
}

type tabPembalap [100]Pembalap

func bacaData(T *tabPembalap, n int) {
	var i int
	for i = 0; i < n; i++ {
		fmt.Scan(&T[i].nama, &T[i].waktuLap, &T[i].topSpeed, &T[i].pitStop, &T[i].poin)
	}
}

//blok func cari esktrim ini saya isi dari AI
func cariEkstrim(T tabPembalap, n int, namaMax, namaMin *string, tercepat *Pembalap) {
	var i, idxMax, idxMin, idxCepat int
	idxMax = 0
	idxMin = 0
	idxCepat = 0
	for i = 1; i < n; i++ {
		if T[i].topSpeed > T[idxMax].topSpeed { // strict ">" -> ambil yang paling awal
			idxMax = i
		}
		if T[i].topSpeed < T[idxMin].topSpeed { // strict "<" -> ambil yang paling awal
			idxMin = i
		}
		if T[i].waktuLap < T[idxCepat].waktuLap {
			idxCepat = i
		}
	}
	*namaMax = T[idxMax].nama
	*namaMin = T[idxMin].nama
	*tercepat = T[idxCepat]
}

func main() {
	var data tabPembalap
	var n int
	var namaMax, namaMin string
	var tercepat Pembalap

	fmt.Scan(&n)
	if n == 0 {
		fmt.Println("Data kosong")
	} else {
		bacaData(&data, n)
		cariEkstrim(data, n, &namaMax, &namaMin, &tercepat)
		fmt.Println(namaMax)
		fmt.Println(namaMin)
		fmt.Printf("%s %.2f %d %d %d\n", tercepat.nama, tercepat.waktuLap,
			tercepat.topSpeed, tercepat.pitStop, tercepat.poin)
	}
}