package main

import "fmt"

func main() {
	var menu, pilihan, nama, layanan, historiPesanan string
	var berat, harga, total, totalSemua float64
	var jumlahPesanan, banyak int
	var valid bool

	jumlahPesanan = 0
	totalSemua = 0
	historiPesanan = ""
	menu = "-1"

	for menu != "0" {
		fmt.Println()
		fmt.Println("=== SISTEM LAUNDRY SEDERHANA ===")
		fmt.Println("1. Tambah Pesanan")
		fmt.Println("2. Lihat Semua Histori Pesanan")
		fmt.Println("3. Rekap Pendapatan")
		fmt.Println("0. Keluar")
		fmt.Print("Pilih menu: ")
		menu = ""
		fmt.Scanln(&menu)

		if menu == "1" {
			valid = false
			for !valid {
				fmt.Print("Banyak pesanan yang ingin dimasukkan: ")
				banyak = 0
				fmt.Scanln(&banyak)

				if banyak > 0 {
					valid = true
				} else {
					fmt.Println("Error: jumlah harus lebih dari 0.")
				}
			}

			for i := 1; i <= banyak; i++ {
				fmt.Println("--- Input Pesanan ke-", i, "---")

				valid = false
				for !valid {
					fmt.Print("Nama pelanggan: ")
					nama = ""
					fmt.Scanln(&nama)

					if nama != "" {
						valid = true
					} else {
						fmt.Println("Error: nama tidak boleh kosong.")
					}
				}

				fmt.Println("1. Cuci Komplit (Rp8000/kg)")
				fmt.Println("2. Cuci Lipat (Rp6000/kg)")
				fmt.Println("3. Setrika Saja (Rp5000/kg)")

				valid = false
				for !valid {
					fmt.Print("Pilih layanan (1-3): ")
					pilihan = ""
					fmt.Scanln(&pilihan)

					if pilihan == "1" {
						layanan = "Cuci Komplit"
						harga = 8000
						valid = true
					} else if pilihan == "2" {
						layanan = "Cuci Lipat"
						harga = 6000
						valid = true
					} else if pilihan == "3" {
						layanan = "Setrika Saja"
						harga = 5000
						valid = true
					} else {
						fmt.Println("Error: pilihan layanan tidak valid.")
					}
				}

				valid = false
				for !valid {
					fmt.Print("Berat cucian (kg): ")
					berat = 0
					fmt.Scanln(&berat)

					if berat > 0 {
						valid = true
					} else {
						fmt.Println("Error: berat harus lebih dari 0.")
					}
				}

				total = berat * harga
				jumlahPesanan = jumlahPesanan + 1
				totalSemua = totalSemua + total
				historiPesanan = historiPesanan + nama + " (" + layanan + ") | "

				fmt.Println("Pesanan berhasil ditambahkan. Total: Rp", total)
			}

		} else if menu == "2" {
			if jumlahPesanan == 0 {
				fmt.Println("Belum ada pesanan.")
			} else {
				fmt.Println("--- SEMUA HISTORI PESANAN ---")
				fmt.Println(historiPesanan)
			}

		} else if menu == "3" {
			fmt.Println("--- REKAP PENDAPATAN ---")
			fmt.Println("Jumlah pesanan:", jumlahPesanan)
			fmt.Println("Total seluruh pendapatan: Rp", totalSemua)

		} else if menu == "0" {
			fmt.Println("Program selesai.")

		} else {
			menu = "-1"
			fmt.Println("Error: menu tidak valid.")
		}
	}
}