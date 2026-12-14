package main

import "fmt"

const nMAX = 1000
const smtMAX = 14 // semester terbesar yang dicek (1..14)

type Wisudawan struct {
	nim      string
	nama     string
	eprt     float32
	semester int8
	ipk      float32
}

type tabWisudawan [nMAX]Wisudawan

// Format tiap baris: nim nama eprt semester ipk
func isiData(T *tabWisudawan, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].nim, &T[i].nama, &T[i].eprt, &T[i].semester, &T[i].ipk)
	}
}

// Mengembalikan indeks wisudawan dengan IPK tertinggi pada semester s.
// Mengembalikan -1 jika tidak ada wisudawan di semester tersebut.
// Jika IPK sama, yang muncul paling awal dipertahankan.
func cariIPKTertinggiSemester(T tabWisudawan, n int, s int8) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].semester == s {
			if idx == -1 || T[i].ipk > T[idx].ipk {
				idx = i
			}
		}
	}
	return idx
}

// Mengembalikan indeks wisudawan dengan EPRT tertinggi (n > 0).
func cariEPRTTertinggi(T tabWisudawan, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].eprt > T[idx].eprt {
			idx = i
		}
	}
	return idx
}

func main() {
	var data tabWisudawan
	var n int

	fmt.Print("Jumlah wisudawan: ")
	fmt.Scan(&n)
	if n <= 0 {
		fmt.Println("Data kosong")
		return
	}
	if n > nMAX {
		n = nMAX
	}

	fmt.Println("Masukkan data (nim nama eprt semester ipk):")
	isiData(&data, n)

	fmt.Println("\n=== IPK Tertinggi per Semester ===")
	for s := int8(1); s <= smtMAX; s++ {
		idx := cariIPKTertinggiSemester(data, n, s)
		if idx != -1 {
			fmt.Printf("Semester %d: %s (%s) IPK %.2f EPRT %.0f\n",
				s, data[idx].nama, data[idx].nim, data[idx].ipk, data[idx].eprt)
		}
	}

	fmt.Println("\n=== EPRT Tertinggi ===")
	idx := cariEPRTTertinggi(data, n)
	fmt.Printf("%s (%s) EPRT %.0f, Semester %d, IPK %.2f\n",
		data[idx].nama, data[idx].nim, data[idx].eprt, data[idx].semester, data[idx].ipk)
}