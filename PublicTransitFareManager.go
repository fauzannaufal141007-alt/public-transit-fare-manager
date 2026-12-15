package main

import "fmt"

func main() {
	var SaldoAwal, Saldo int
	var Biaya, TotalPengeluaran int
	var Pilihan, JumlahPerjalanan int
	var TambahSaldo, JarakTempuh int
	var Lanjutkan string

	TotalPengeluaran = 0
	JumlahPerjalanan = 0

	fmt.Print("Public Transit Fare Manager")
	fmt.Print("Masukkan Saldo Awal: Rp")
	fmt.Scan(&SaldoAwal)

	if SaldoAwal < 0 {
		fmt.Println("Saldo awal harus lebih dari 0!")
	}

	Saldo = SaldoAwal

	for {
		fmt.Println("MENU UTAMA")
		fmt.Println("1. Total Saldo")
		fmt.Println("2. Transportasi Umum")
		fmt.Println("3. Isi Saldo")
		fmt.Println("4. Total Pengeluaran dan Jumlah Perjalanan")
		fmt.Println("5. Keluar")

		fmt.Print("Pilih menu: ")
		fmt.Scan(&Pilihan)

		if Pilihan == 1 {
			fmt.Println("Total Saldo: Rp", Saldo)
		} else if Pilihan == 2 {
			fmt.Println("Pilih jenis transportasi:")
			fmt.Println("1. Transjakarta")
			fmt.Println("2. KRL")
			fmt.Println("3. MRT")
			fmt.Println("4. LRT")
			fmt.Println("5. Kembali ke menu utama")

			fmt.Print("Masukkan pilihan transportasi: ")
			fmt.Scan(&Pilihan)

			if Pilihan == 1 {
				Biaya = 3500
				fmt.Println("Total Biaya Transjakarta: Rp", Biaya)
				fmt.Print("Lanjutkan perjalanan? (y/n): ")
				fmt.Scan(&Lanjutkan)
				if Lanjutkan == "y" {
					if Saldo >= Biaya {
						Saldo -= Biaya
						TotalPengeluaran += Biaya
						JumlahPerjalanan++
						fmt.Print("Perjalanan berhasil dilakukan.")
					} else {
						fmt.Print("Saldo tidak mencukupi.")
					}
				}
			} else if Pilihan == 2 {
				fmt.Print("Masukkan jarak tempuh (dalam km): ")
				fmt.Scan(&JarakTempuh)
				if JarakTempuh <= 25 {
					Biaya = 3000
				} else if JarakTempuh <= 50 {
					Biaya = 5000
				} else {
					Biaya = 7000
				}
				fmt.Println("Total Biaya KRL: Rp", Biaya)
				fmt.Print("Lanjutkan perjalanan? (y/n): ")
				fmt.Scan(&Lanjutkan)
				if Lanjutkan == "y" {
					if Saldo >= Biaya {
						Saldo -= Biaya
						TotalPengeluaran += Biaya
						JumlahPerjalanan++
						fmt.Print("Perjalanan berhasil dilakukan.")
					} else {
						fmt.Print("Saldo tidak mencukupi.")
					}
				}
			} else if Pilihan == 3 {
				fmt.Print("Masukkan jarak tempuh (dalam km): ")
				fmt.Scan(&JarakTempuh)
				if JarakTempuh <= 25 {
					Biaya = 5000
				} else if JarakTempuh <= 50 {
					Biaya = 7000
				} else {
					Biaya = 14000
				}
				fmt.Println("Total Biaya MRT: Rp", Biaya)
				fmt.Print("Lanjutkan perjalanan? (y/n): ")
				fmt.Scan(&Lanjutkan)
				if Lanjutkan == "y" {
					if Saldo >= Biaya {
						Saldo -= Biaya
						TotalPengeluaran += Biaya
						JumlahPerjalanan++
						fmt.Println("Perjalanan berhasil dilakukan.")
					} else {
						fmt.Println("Saldo tidak mencukupi.")
					}
				}
			} else if Pilihan == 4 {
				fmt.Print("Masukkan jarak tempuh (dalam km): ")
				fmt.Scan(&JarakTempuh)
				if JarakTempuh <= 25 {
					Biaya = 6000
				} else if JarakTempuh <= 50 {
					Biaya = 9000
				} else {
					Biaya = 20000
				}
				fmt.Println("Total Biaya LRT: Rp", Biaya)
				fmt.Print("Lanjutkan perjalanan? (y/n): ")
				fmt.Scan(&Lanjutkan)
				if Lanjutkan == "y" {
					if Saldo >= Biaya {
						Saldo -= Biaya
						TotalPengeluaran += Biaya
						JumlahPerjalanan++
						fmt.Println("Perjalanan berhasil dilakukan.")
					} else {
						fmt.Println("Saldo tidak mencukupi.")
					}
				}
			}
		} else if Pilihan == 3 {
			fmt.Print("Masukkan jumlah saldo yang ingin ditambahkan: Rp")
			fmt.Scan(&TambahSaldo)
			if TambahSaldo > 0 {
				Saldo += TambahSaldo
				fmt.Println("Saldo berhasil ditambahkan. Total Saldo: Rp", Saldo)
			} else {
				fmt.Println("Jumlah saldo yang ditambahkan harus lebih dari 0!")
			}
		} else if Pilihan == 4 {
			fmt.Println("Total Pengeluaran: Rp", TotalPengeluaran)
			fmt.Println("Jumlah Perjalanan: ", JumlahPerjalanan)
		} else if Pilihan == 5 {
			fmt.Println("Terima kasih telah menggunakan Public Transit Fare Manager!")
			fmt.Println("Saldo akhir: Rp", Saldo)
			break
		}
	}
}
