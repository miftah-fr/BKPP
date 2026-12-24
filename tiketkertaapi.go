package main

import "fmt"

func main() {
	var tujuan, kelas, periode, namaPenumpang, lanjut string
	var kodeRute, kodeKelas, kodePeriode, usia, jumlahTiket int
	var hargaDasar, tarifKelas, faktorUsia, faktorPeriode float64
	var hargaSatuan, subtotal, diskonPersen, totalBayar, uangBayar, kembalian float64
	var totalPendapatan float64
	var nomorTransaksi, totalTiketTerjual, i, j int
	var inputValid, isDiskonUsia, isPeriodePeak bool

	totalPendapatan = 0.0
	totalTiketTerjual = 0
	nomorTransaksi = 0
	lanjut = "y"

	fmt.Println("==========================================================")
	fmt.Println("   APLIKASI PENJUALAN TIKET KERETA API (TARIF DINAMIS)   ")
	fmt.Println("==========================================================")

	for lanjut == "y" || lanjut == "Y" {
		nomorTransaksi++
		fmt.Printf("\n--- Transaksi ke-%d ---\n", nomorTransaksi)

		inputValid = false
		for !inputValid {
			fmt.Println("Pilih Rute Keberangkatan:")
			fmt.Println("  1. Bandung - Jakarta      (Tarif dasar: Rp 120.000)")
			fmt.Println("  2. Bandung - Surabaya     (Tarif dasar: Rp 280.000)")
			fmt.Println("  3. Bandung - Yogyakarta   (Tarif dasar: Rp 210.000)")
			fmt.Print("Masukkan pilihan rute (1-3): ")
			fmt.Scan(&kodeRute)

			if kodeRute == 1 {
				tujuan = "Bandung - Jakarta"
				hargaDasar = 120000
				inputValid = true
			} else if kodeRute == 2 {
				tujuan = "Bandung - Surabaya"
				hargaDasar = 280000
				inputValid = true
			} else if kodeRute == 3 {
				tujuan = "Bandung - Yogyakarta"
				hargaDasar = 210000
				inputValid = true
			} else {
				fmt.Println("[Error] Pilihan rute tidak valid! Masukkan angka 1 sampai 3.")
			}
		}

		inputValid = false
		for !inputValid {
			fmt.Println("\nPilih Kelas Perjalanan:")
			fmt.Println("  1. Ekonomi   (x1.00)")
			fmt.Println("  2. Bisnis    (x1.35)")
			fmt.Println("  3. Eksekutif (x1.75)")
			fmt.Print("Masukkan pilihan kelas (1-3): ")
			fmt.Scan(&kodeKelas)

			if kodeKelas == 1 {
				kelas = "Ekonomi"
				tarifKelas = 1.00
				inputValid = true
			} else if kodeKelas == 2 {
				kelas = "Bisnis"
				tarifKelas = 1.35
				inputValid = true
			} else if kodeKelas == 3 {
				kelas = "Eksekutif"
				tarifKelas = 1.75
				inputValid = true
			} else {
				fmt.Println("[Error] Pilihan kelas tidak valid! Masukkan angka 1 sampai 3.")
			}
		}

		inputValid = false
		for !inputValid {
			fmt.Println("\nPilih Periode Keberangkatan:")
			fmt.Println("  1. Hari Biasa / Weekday  (Normal, x1.00)")
			fmt.Println("  2. Akhir Pekan / Weekend  (x1.15)")
			fmt.Println("  3. High Season / Libur Besar (x1.30)")
			fmt.Print("Masukkan pilihan periode (1-3): ")
			fmt.Scan(&kodePeriode)

			if kodePeriode == 1 {
				periode = "Hari Biasa (Weekday)"
				faktorPeriode = 1.00
				isPeriodePeak = false
				inputValid = true
			} else if kodePeriode == 2 {
				periode = "Akhir Pekan (Weekend)"
				faktorPeriode = 1.15
				isPeriodePeak = true
				inputValid = true
			} else if kodePeriode == 3 {
				periode = "High Season / Libur Besar"
				faktorPeriode = 1.30
				isPeriodePeak = true
				inputValid = true
			} else {
				fmt.Println("[Error] Pilihan periode tidak valid! Masukkan angka 1 sampai 3.")
			}
		}

		inputValid = false
		for !inputValid {
			fmt.Print("\nMasukkan jumlah tiket (minimal 1): ")
			fmt.Scan(&jumlahTiket)

			if jumlahTiket >= 1 {
				inputValid = true
			} else {
				fmt.Println("[Error] Jumlah tiket harus minimal 1!")
			}
		}

		subtotal = 0.0
		fmt.Println("\n--- Input Data Penumpang ---")
		for i = 1; i <= jumlahTiket; i++ {
			fmt.Printf("Nama penumpang ke-%d: ", i)
			fmt.Scan(&namaPenumpang)

			inputValid = false
			for !inputValid {
				fmt.Printf("Usia %s (tahun, 0-120): ", namaPenumpang)
				fmt.Scan(&usia)

				if usia >= 0 && usia <= 120 {
					inputValid = true
				} else {
					fmt.Println("[Error] Usia tidak valid! Masukkan angka antara 0 sampai 120.")
				}
			}

			isDiskonUsia = false
			if usia <= 3 {
				faktorUsia = 0.25
				isDiskonUsia = true
			} else if usia <= 12 {
				faktorUsia = 0.75
				isDiskonUsia = true
			} else if usia >= 60 {
				faktorUsia = 0.80
				isDiskonUsia = true
			} else {
				faktorUsia = 1.00
			}

			hargaSatuan = hargaDasar * tarifKelas * faktorPeriode * faktorUsia
			subtotal = subtotal + hargaSatuan

			if isDiskonUsia {
				fmt.Printf("  -> %s (%d th): Rp %.0f [Tarif khusus usia aktif]\n", namaPenumpang, usia, hargaSatuan)
			} else {
				fmt.Printf("  -> %s (%d th): Rp %.0f\n", namaPenumpang, usia, hargaSatuan)
			}
		}

		diskonPersen = 0.0
		if jumlahTiket >= 4 && !isPeriodePeak {
			diskonPersen = 0.10
		}

		totalBayar = subtotal - (subtotal * diskonPersen)

		fmt.Println("\n----------------------------------------------------------")
		fmt.Printf("Rute          : %s\n", tujuan)
		fmt.Printf("Kelas         : %s\n", kelas)
		fmt.Printf("Periode       : %s\n", periode)
		fmt.Printf("Jumlah Tiket  : %d\n", jumlahTiket)
		fmt.Printf("Subtotal      : Rp %.0f\n", subtotal)
		if diskonPersen > 0 {
			fmt.Printf("Diskon (%.0f%%) : -Rp %.0f\n", diskonPersen*100, subtotal*diskonPersen)
		}
		fmt.Printf("Total Bayar   : Rp %.0f\n", totalBayar)
		fmt.Println("----------------------------------------------------------")

		inputValid = false
		for !inputValid {
			fmt.Print("Masukkan jumlah uang pembayaran (Rp): ")
			fmt.Scan(&uangBayar)

			if uangBayar >= totalBayar {
				kembalian = uangBayar - totalBayar
				fmt.Printf("Pembayaran berhasil! Kembalian: Rp %.0f\n", kembalian)
				inputValid = true
			} else {
				fmt.Printf("[Error] Uang kurang Rp %.0f! Masukkan nominal yang cukup.\n", totalBayar-uangBayar)
			}
		}

		totalPendapatan = totalPendapatan + totalBayar
		totalTiketTerjual = totalTiketTerjual + jumlahTiket

		inputValid = false
		for !inputValid {
			fmt.Print("\nProses transaksi baru? (y/n): ")
			fmt.Scan(&lanjut)

			if lanjut == "y" || lanjut == "Y" || lanjut == "n" || lanjut == "N" {
				inputValid = true
			} else {
				fmt.Println("[Error] Masukkan hanya 'y' (ya) atau 'n' (tidak).")
			}
		}
	}

	fmt.Println("\n==========================================================")
	fmt.Println("               REKAPITULASI AKHIR PENJUALAN               ")
	fmt.Println("==========================================================")
	fmt.Printf("Total Transaksi Berhasil : %d\n", nomorTransaksi)
	fmt.Printf("Total Tiket Terjual      : %d\n", totalTiketTerjual)
	fmt.Printf("Total Pendapatan         : Rp %.0f\n", totalPendapatan)

	if nomorTransaksi > 0 {
		fmt.Println("\nGrafik Blok per Transaksi (1 blok [=] = 1 tiket):")
		for i = 1; i <= nomorTransaksi; i++ {
			fmt.Printf("Transaksi %d: ", i)
			for j = 1; j <= jumlahTiket; j++ {
				fmt.Print("[=]")
			}
			fmt.Println()
		}
	}

	fmt.Println("\nTerima kasih telah menggunakan aplikasi.")
}