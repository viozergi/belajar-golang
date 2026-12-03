package main

import "fmt"

func main() {

	// 1. KONSTANTA TANPA TIPE DATA
	const nama = "Luffy"
	const umur = 19

	fmt.Println("Nama:", nama)
	fmt.Println("Umur:", umur)

	// 2. KONSTANTA DENGAN TIPE DATA
	const tinggi float64 = 170.5

	fmt.Println("Tinggi:", tinggi)

	// 3. MULTIPLE CONSTANT DECLARATION
	const (
		negara = "East blue"
		kota   = "Foosha"
		tahun  = 2026
	)

	fmt.Println("Negara:", negara)
	fmt.Println("Kota:", kota)
	fmt.Println("Tahun:", tahun)

	// 4. MENGGUNAKAN IOTA
	const (
		senin = iota
		selasa
		rabu
		kamis
	)
	fmt.Println("Senin:", senin)
	fmt.Println("Selasa:", selasa)
	fmt.Println("Rabu:", rabu)
	fmt.Println("Kamis:", kamis)
}
