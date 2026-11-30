package main

import "fmt"

type date struct {
	tanggal int
	bulan string
	tahun int
}

func main () {
	var tgl date // var adalah keyword, tgl adalah nama variabel, date adalah tipe data bentukan
	tgl.tanggal = 10
	fmt.Scan(&tgl.bulan, &tgl.tahun)
	tgl.tanggal += 10
	fmt.Println(tgl.tanggal, tgl.bulan, tgl.tahun)
}