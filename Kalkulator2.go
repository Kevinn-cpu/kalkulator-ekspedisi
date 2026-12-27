package main

import "fmt"

func main() {
	var pengirim, penerima, jenisLayanan, ulang string
	var menu, pilihan, totalPaket int
	var berat, jarak, tarifPerKg, tarifPerKm, totalOngkir, biayaAsuransi float64
	var pakaiAsuransi bool

	ulang = "y"
	totalPaket = 0
	tarifPerKm = 1500 // Tarif jarak Rp1.500 per km

	for ulang == "y" || ulang == "Y" {
		fmt.Println("\n=== KALKULATOR ONGKOS KIRIM PAKET ===")
		fmt.Println("1. Lihat Daftar Tarif")
		fmt.Println("2. Hitung Ongkir Paket")
		fmt.Println("3. Keluar")
		fmt.Print("Pilih Menu (1-3): ")
		fmt.Scan(&menu)

		if menu == 1 {
			// Menu untuk melihat daftar tarif
			fmt.Println("\n--- DAFTAR TARIF PENGIRIMAN ---")
			fmt.Println("1. Reguler  : Rp10.000 / kg")
			fmt.Println("2. Kilat    : Rp18.000 / kg")
			fmt.Println("3. Kargo    : Rp7.000  / kg")
			fmt.Println("-------------------------------")
			fmt.Println("Info Tambahan:")
			fmt.Println("- Tarif jarak: Rp1.500 / km")
			fmt.Println("- Diskon 15% untuk paket > 5 kg (berlaku pada total ongkir)")
			fmt.Println("- Biaya asuransi: Rp5.000 (opsional)")

		} else if menu == 2 {
			// --- MENU 2: HITUNG ONGKIR PAKET ---
			fmt.Println("\n--- HITUNG ONGKIR ---")
			fmt.Print("Nama Pengirim (satu kata): ")
			fmt.Scan(&pengirim)

			fmt.Print("Nama Penerima (satu kata): ")
			fmt.Scan(&penerima)

			fmt.Print("Pilih Layanan (1: Reguler, 2: Kilat, 3: Kargo): ")
			fmt.Scan(&pilihan)

			// Validasi pilihan menu layanan
			if pilihan == 1 || pilihan == 2 || pilihan == 3 {
				if pilihan == 1 {
					jenisLayanan = "Reguler"
					tarifPerKg = 10000
				} else if pilihan == 2 {
					jenisLayanan = "Kilat"
					tarifPerKg = 18000
				} else {
					jenisLayanan = "Kargo"
					tarifPerKg = 7000
				}

				fmt.Print("Masukkan berat paket (kg): ")
				fmt.Scan(&berat)

				// Validasi berat paket
				if berat > 0 {
					fmt.Print("Masukkan jarak pengiriman (km): ")
					fmt.Scan(&jarak)

					// Validasi jarak pengiriman
					if jarak > 0 {
						fmt.Print("Gunakan asuransi pengiriman? (true/false): ")
						fmt.Scan(&pakaiAsuransi)

						// Hitung ongkir dasar (berat + jarak) & diskon berat > 5 kg
						totalOngkir = (berat * tarifPerKg) + (jarak * tarifPerKm)
						if berat > 5 {
							totalOngkir = totalOngkir * 0.85
							fmt.Println("Info: Paket > 5 kg mendapat diskon ongkir 15%.")
						}

						// Hitung tambahan asuransi
						if pakaiAsuransi == true {
							biayaAsuransi = 5000
							totalOngkir = totalOngkir + biayaAsuransi
						} else {
							biayaAsuransi = 0
						}

						fmt.Println("\nPengirim:", pengirim, "-> Penerima:", penerima)
						fmt.Println("Layanan:", jenisLayanan, "| Berat:", berat, "kg | Jarak:", jarak, "km")
						fmt.Printf("Total Ongkir: Rp %.0f\n", totalOngkir)

						totalPaket = totalPaket + 1
						fmt.Print("\nKembali ke menu utama? (y/n): ")
						fmt.Scan(&ulang)

					} else {
						fmt.Println("Error: Jarak pengiriman harus lebih dari 0 km!")
					}
				} else {
					fmt.Println("Error: Berat paket harus lebih dari 0 kg!")
				}
			} else {
				fmt.Println("Error: Pilihan layan3an tidak tersedia! Silakan ulangi.")
			}

		} else if menu == 3 {
			// Mengubah nilai ulang agar perulangan berhenti tanpa break
			ulang = "n"
		} else {
			fmt.Println("Error: Pilihan menu tidak tersedia! Silakan ulangi.")
		}
	}

	fmt.Println("\nTotal paket yang diproses:", totalPaket)
	fmt.Println("Program selesai.")

}
