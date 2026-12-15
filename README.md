# Public Transit Fare Manager

### Pada proyek ini, kami membuat TransumFare (Public Transit Fare Manager), aplikasi berbasis antarmuka teks (CLI) dengan bahasa Go untuk mengelola saldo dan menghitung tarif transportasi umum—mulai dari Transjakarta, KRL, MRT, hingga LRT. Melalui menu interaktif berbasis perulangan dan percabangan, pengguna dapat mengisi saldo, mengecek sisa saldo, mencatat perjalanan berdasarkan jarak tempuh, serta memantau total pengeluaran dan jumlah perjalanan. Program ini juga dilengkapi validasi saldo awal, nominal top-up, serta pengecekan kecukupan saldo sebelum transaksi diproses agar alur program berjalan aman.











### Flow Chart TransumFare
<img width="1282" height="1600" alt="Gambar Flow chart " src="https://github.com/user-attachments/assets/4c108f3e-a3c5-40dc-a79b-3802791d7b02" />














### Pseudocode TransumFare
#### Program PublicTransitFareManager
#### Kamus
	Saldo_Awal, Saldo : int
	Biaya, Total_Pengeluaran : int
	Pilihan, Jumlah_Perjalanan : int
	Tambah_Saldo, Jarak_Tempuh : int
	Lanjutkan : string
#### Algoritma
	Total_Pengeluaran : 0
	Jumlah_Perjalanan : 0

	Output("Public Transit Fare Manager")
	Output("Masukkan Saldo Awal : Rp")
	Input(Saldo_Awal)

	If Saldo_Awal < 0 then
		Output("Saldo harus lebih dari 0!")
	Endif

	Saldo <- Saldo_Awal

	While true do
		Output("Menu Utama")
		Output("1. Total Saldo")
		Output("2. Transportasi Umum")
		Output("3. Isi Saldo")
		Output("4. Total Pengeluaran dan Jumlah Perjalanan")
		Output("5. Keluar"

		Output("Pilih Menu")
		Input(Pilihan)

		If Pilihan = 1 then
			Output("Total Saldo: Rp", Saldo)

		Else if Pilihan = 2 then
			Output("Pilih jenis transportasi")
			Output("1. Transjakarta")
			Output("2. KRL")
			Output("3. MRT")
			Output("4. LRT")
			Output("5. Kembali ke menu Utama")

			Output("Masukkan pilihan transportasi:")
			Input(Pilihan)

			If Pilihan = 1 then
				Biaya <- 3500
				Output("Total Biaya Transjakarta: Rp", Biaya)
				Output("Lanjutkan perjalanan? (y/n)")
				Input(Lanjutkan)
				If Lanjutkan =  "y" then
					If Saldo >= Biaya then
						Saldo <- Saldo - Biaya
						Total_Pengeluaran <- Total_Pengeluaran + Biaya
						Jumlah_Perjalanan <- Jumlah_Perjalanan + 1
						Output("Perjalanan berhasil dilakukan.")
					Else 
						Output("Saldo tidak mencukupi.")
					Endif
				Endif

			If Pilihan = 2 then
				Output("Masukkan jarak tempuh (dalam km): ")
                		Input(JarakTempuh)
                		If JarakTempuh <= 25 then
                    			Biaya ← 3000
                		Else If JarakTempuh <= 50 then
                    			Biaya ← 5000
                		Else
                    			Biaya ← 7000
                		Endif
                		Output("Total Biaya KRL: Rp", Biaya)
                		Output("Lanjutkan perjalanan? (y/n): ")
                		Input(Lanjutkan)
                		If Lanjutkan = "y" then
                    			If Saldo >= Biaya then
                        			Saldo ← Saldo - Biaya
                        			Total_Pengeluaran ← Total_Pengeluaran + Biaya
                        			Jumlah_Perjalanan ← Jumlah_Perjalanan + 1
                        			Output("Perjalanan berhasil dilakukan.")
                    			Else
                        			Output("Saldo tidak mencukupi.")
                    			Endif
                		Endif

			Else If Pilihan = 3 THEN
                		Output("Masukkan jarak tempuh (dalam km): ")
                		Input(JarakTempuh)
                		If JarakTempuh <= 25 THEN
                    			Biaya ← 5000
                		Else If JarakTempuh <= 50 THEN
                    			Biaya ← 7000
                		Else
                    			Biaya ← 14000
				Endif
				Output("Total Biaya MRT: Rp", Biaya)
				Output("Lanjutkan perjalanan? (y/n): ")
				Input(Lanjutkan)
				If Lanjutkan = "y" THEN
					If Saldo >= Biaya THEN
						Saldo ← Saldo - Biaya
						Total_Pengeluaran ← Total_Pengeluaran + Biaya
						Jumlah_Perjalanan ← Jumlah_Perjalanan + 1
						Output("Perjalanan berhasil dilakukan.")
					Else
						Output("Saldo tidak mencukupi.")
					Endif
				Endif

			Else If Pilihan = 4 THEN
				Output("Masukkan jarak tempuh (dalam km): ")
				Input(JarakTempuh)
				If JarakTempuh <= 25 THEN
					Biaya ← 6000
				Else If JarakTempuh <= 50 THEN
					Biaya ← 9000
				Else
					Biaya ← 20000
				Endif
				Output("Total Biaya LRT: Rp", Biaya)
				Output("Lanjutkan perjalanan? (y/n): ")
				Input(Lanjutkan)
				If Lanjutkan = "y" THEN
					If Saldo >= Biaya THEN
						Saldo ← Saldo - Biaya
						Total_Pengeluaran ← Total_Pengeluaran + Biaya
						Jumlah_Perjalanan ← Jumlah_Perjalanan + 1
						Output("Perjalanan berhasil dilakukan.")
					Else
						Output("Saldo tidak mencukupi.")
					Endif
				Endif
			Endif

		Else If Pilihan = 3 THEN
			Output("Masukkan jumlah saldo yang ingin ditambahkan: Rp")
			Input(Tambah_Saldo)
			If Tambah_Saldo > 0 THEN
				Saldo ← Saldo + TambahSaldo
				Output("Saldo berhasil ditambahkan. Total Saldo: Rp", Saldo)
			Else
				Output("Jumlah saldo yang ditambahkan harus lebih dari 0!")
			Endif

		Else If Pilihan = 4 THEN
			Output("Total Pengeluaran: Rp", Total_Pengeluaran)
			Output("Jumlah Perjalanan: ", Jumlah_Perjalanan)

		Else If Pilihan = 5 THEN
			Output("Terima kasih telah menggunakan Public Transit Fare Manager!")
			Output("Saldo akhir: Rp", Saldo)
			Break
		Endif
	Endwhile
#### Endprogram
