package main

import "fmt"

type balok struct {
	p int
	l int
	t int 
	volume int
	luas int
}

func hitungLuasBalok(b balok) int {
	return 2 * (b.p*b.l + b.p*b.t + b.l*b.t)
}

func hitungVolumeBalok(b balok) int {
	return b.p * b.l * b.t
}

func main () {
	var b balok
	fmt.Println("Masukkan panjang balok: ")
	fmt.Scanln(&b.p)
	fmt.Println("Masukkan lebar balok: ")
	fmt.Scanln(&b.l)
	fmt.Println("Masukkan tinggi balok: ")
	fmt.Scanln(&b.t)
	fmt.Println("Luas balok adalah: ", hitungLuasBalok(b))
	fmt.Println("Volume balok adalah: ", hitungVolumeBalok(b))
}