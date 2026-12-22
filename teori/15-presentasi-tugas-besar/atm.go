package main

import "fmt"

const NMAX = 100

type Transaksi struct {
	jenis    string
	nominal  int
	rekening string
	tanggal  int 
}

type TabTransaksi [NMAX]Transaksi

func inputTanggal(ket string) int {
	var hari, bulan, tahun int

	for {
		fmt.Println(ket + ":")
		fmt.Print("  Tanggal (1-31): ")
		fmt.Scan(&hari)
		fmt.Print("  Bulan (1-12): ")
		fmt.Scan(&bulan)
		fmt.Print("  Tahun: ")
		fmt.Scan(&tahun)

		if hari >= 1 && hari <= 31 && bulan >= 1 && bulan <= 12 && tahun >= 1 {
			return tahun*10000 + bulan*100 + hari
		}
		fmt.Println("Tanggal tidak valid, coba lagi.")
	}
}

func formatTanggal(t int) string {
	return fmt.Sprintf("%02d-%02d-%04d", t%100, (t/100)%100, t/10000)
}

func catat(T *TabTransaksi, n *int, jenis string, nominal int, rekening string, tanggal int) {
	if *n < NMAX {
		T[*n].jenis = jenis
		T[*n].nominal = nominal
		T[*n].rekening = rekening
		T[*n].tanggal = tanggal
		(*n)++
	}
}

func tampilSatu(T TabTransaksi, i int) {
	fmt.Printf("%d. %s | Rp %d | %s\n",
		i+1, T[i].jenis, T[i].nominal, formatTanggal(T[i].tanggal))

	if T[i].rekening != "" {
		fmt.Println("   Rekening tujuan:", T[i].rekening)
	}
}

func tampil(T TabTransaksi, n int) {
	if n == 0 {
		fmt.Println("Belum ada transaksi.")
		return
	}

	for i := 0; i < n; i++ {
		tampilSatu(T, i)
	}
}

func cariJenis(T TabTransaksi, n int, jenis string) {
	ketemu := false
	fmt.Println("\nHasil pencarian:")

	for i := 0; i < n; i++ {
		if T[i].jenis == jenis {
			tampilSatu(T, i)
			ketemu = true
		}
	}

	if !ketemu {
		fmt.Println("Transaksi tidak ditemukan.")
	}
}

func cariPeriode(T TabTransaksi, n int, dari int, sampai int) {
	ketemu := false
	fmt.Printf("\nTransaksi dari %s sampai %s:\n",
		formatTanggal(dari), formatTanggal(sampai))

	for i := 0; i < n; i++ {
		if T[i].tanggal >= dari && T[i].tanggal <= sampai {
			tampilSatu(T, i)
			ketemu = true
		}
	}

	if !ketemu {
		fmt.Println("Tidak ada transaksi pada periode tersebut.")
	}
}

func main() {
	var pin string
	var percobaan int
	var saldo int = 10000000
	var pilihan int
	var jumlah int
	var login bool

	var T TabTransaksi
	var n int

	for percobaan < 3 && !login {
		fmt.Print("Masukkan PIN ATM: ")
		fmt.Scan(&pin)

		if pin == "1234" {
			login = true
			fmt.Println("Login berhasil!")
		} else {
			percobaan++
			fmt.Println("PIN salah. Silakan coba lagi.")
		}
	}

	if !login {
		fmt.Println("ATM terblokir. Program selesai.")
		return
	}

	for pilihan != 8 {
		fmt.Println("\n===== MENU ATM =====")
		fmt.Println("1. Lihat Saldo")
		fmt.Println("2. Tarik Uang")
		fmt.Println("3. Setor Tunai")
		fmt.Println("4. Transfer Uang")
		fmt.Println("5. Mutasi Rekening")
		fmt.Println("6. Filter Jenis Transaksi")
		fmt.Println("7. Periode Transaksi")
		fmt.Println("8. Keluar")
		fmt.Print("Pilih: ")
		fmt.Scan(&pilihan)

		switch pilihan {
		case 1:
			fmt.Printf("Saldo Anda: Rp %d\n", saldo)

		case 2:
			fmt.Print("Masukkan jumlah uang yang ingin ditarik: Rp ")
			fmt.Scan(&jumlah)

			if jumlah <= 0 {
				fmt.Println("Jumlah penarikan harus lebih dari 0.")
			} else if jumlah <= saldo {
				tgl := inputTanggal("Tanggal transaksi")
				saldo -= jumlah
				fmt.Printf("Berhasil menarik uang sebesar Rp %d\n", jumlah)
				fmt.Printf("Saldo tersisa: Rp %d\n", saldo)
				catat(&T, &n, "Tarik tunai", jumlah, "", tgl)
			} else {
				fmt.Println("Saldo tidak mencukupi.")
			}

		case 3:
			fmt.Print("Masukkan jumlah uang yang ingin disetor: Rp ")
			fmt.Scan(&jumlah)

			if jumlah <= 0 {
				fmt.Println("Jumlah setoran harus lebih dari 0.")
			} else {
				tgl := inputTanggal("Tanggal transaksi")
				saldo += jumlah
				fmt.Printf("Setor tunai berhasil sebesar Rp %d\n", jumlah)
				fmt.Printf("Saldo sekarang: Rp %d\n", saldo)
				catat(&T, &n, "Setor tunai", jumlah, "", tgl)
			}

		case 4:
			var rekening string

			fmt.Print("Masukkan nomor rekening tujuan: ")
			fmt.Scan(&rekening)

			fmt.Print("Masukkan jumlah uang yang ingin ditransfer: Rp ")
			fmt.Scan(&jumlah)

			if jumlah <= 0 {
				fmt.Println("Jumlah transfer harus lebih dari 0.")
			} else if jumlah <= saldo {
				tgl := inputTanggal("Tanggal transaksi")
				saldo -= jumlah
				fmt.Println("Transfer berhasil!")
				fmt.Println("Nomor rekening tujuan:", rekening)
				fmt.Printf("Jumlah transfer: Rp %d\n", jumlah)
				fmt.Printf("Saldo tersisa: Rp %d\n", saldo)
				catat(&T, &n, "Transfer", jumlah, rekening, tgl)
			} else {
				fmt.Println("Saldo tidak mencukupi.")
			}

		case 5:
			fmt.Println("\n===== MUTASI REKENING =====")
			tampil(T, n)
			fmt.Printf("Saldo akhir: Rp %d\n", saldo)
			fmt.Println("===========================")

		case 6:
			var jenis int

			fmt.Println("\n===== FILTER JENIS TRANSAKSI =====")
			fmt.Println("1. Tarik tunai")
			fmt.Println("2. Setor tunai")
			fmt.Println("3. Transfer")
			fmt.Print("Pilih jenis transaksi: ")
			fmt.Scan(&jenis)

			switch jenis {
			case 1:
				cariJenis(T, n, "Tarik tunai")
			case 2:
				cariJenis(T, n, "Setor tunai")
			case 3:
				cariJenis(T, n, "Transfer")
			default:
				fmt.Println("Pilihan tidak valid.")
			}

		case 7:
			fmt.Println("\n===== PERIODE TRANSAKSI =====")
			dari := inputTanggal("Dari tanggal")
			sampai := inputTanggal("Sampai tanggal")

			if dari > sampai {
				fmt.Println("Tanggal awal tidak boleh lebih besar dari tanggal akhir.")
			} else {
				cariPeriode(T, n, dari, sampai)
			}

		case 8:
			fmt.Println("Keluar dari sistem. Terima kasih!")

		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}