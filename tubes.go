package main

import "fmt"

// fungsi
func main() {
	var harga, diskon float64
	var potongan, hargaAkhir float64
	var totalHargaAwal, totalPotongan, totalAkhir float64
	var ulang string

	ulang = "y"

	for ulang == "y" {
		fmt.Println("=== PENGHITUNG DISKON BELANJA ===")

		// Input harga
		fmt.Print("Masukkan harga awal: ")
		fmt.Scan(&harga)
		if harga < 0 {
			fmt.Println("Error: Harga tidak boleh negatif.")
			continue
		}

		// Input diskon
		fmt.Print("Masukkan prosentase diskon (%): ")
		fmt.Scan(&diskon)
		if diskon < 0 || diskon > 100 {
			fmt.Println("Error: Diskon harus 0 - 100%.")
			continue
		}

		// Hitung
		potongan = harga * (diskon / 100)
		hargaAkhir = harga - potongan

		// Tambah ke total
		totalHargaAwal += harga
		totalPotongan += potongan
		totalAkhir += hargaAkhir

		// Output
		fmt.Println("---------------------------")
		fmt.Println("Harga awal     :", harga)
		fmt.Println("Diskon (%)     :", diskon)
		fmt.Println("Potongan harga :", potongan)
		fmt.Println("Harga akhir    :", hargaAkhir)
		fmt.Println("---------------------------")

		// Input ulang
		fmt.Print("Hitung lagi? (y/n): ")
		fmt.Scan(&ulang)
	}

	// Tampilkan total akhir
	fmt.Println("\n=== RINGKASAN TOTAL BELANJA ===")
	fmt.Println("Total harga awal     :", totalHargaAwal)
	fmt.Println("Total potongan harga :", totalPotongan)
	fmt.Println("Total harga akhir    :", totalAkhir)
	fmt.Println("===============================")
	fmt.Println("Program selesai. Terima kasih!")

}
