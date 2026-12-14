package main

import "fmt"

const NMAX = 100

type Monster struct {
	nama    string
	hp      int
	attack  int
	defense int
	speed   int
}

type tabMonster [NMAX]Monster

func isiData(T *tabMonster, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].nama, &T[i].hp, &T[i].attack, &T[i].defense, &T[i].speed)
	}
}

//blok proses ini saya isi dari AI 
func proses(T tabMonster, n int, x string) (namaMax, namaMin string, hasil Monster, ditemukan bool) {
	idxMax, idxMin := 0, 0
	for i := 1; i < n; i++ {
		if T[i].hp > T[idxMax].hp {
			idxMax = i
		}
		if T[i].hp < T[idxMin].hp {
			idxMin = i
		}
	}

	i := 0
	for i < n && T[i].nama != x {
		i++
	}
	if i < n {
		ditemukan = true
		hasil = T[i]
	}
	return T[idxMax].nama, T[idxMin].nama, hasil, ditemukan
}

func main() {
	var data tabMonster
	var n int
	var x string

	fmt.Scan(&n)
	isiData(&data, n)
	fmt.Scan(&x)

	if n == 0 {
		fmt.Println("Monster tidak ditemukan")
		return
	}

	namaMax, namaMin, m, ada := proses(data, n, x)
	fmt.Println(namaMax)
	fmt.Println(namaMin)
	if ada {
		fmt.Println(m.nama, m.hp, m.attack, m.defense, m.speed)
	} else {
		fmt.Println("Monster tidak ditemukan")
	}
}