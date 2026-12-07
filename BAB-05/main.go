package main

import "fmt"

func main() {
	const nama = "Luffy"
	const umur = 19
	const belajarGo = true

	fmt.Println("=== KONSTANTA TANPA TIPE ===")
	fmt.Println("Nama:", nama)
	fmt.Println("Umur:", umur)
	fmt.Println("Belajar Go:", belajarGo)

	const tinggi float64 = 170.5
	const phi float32 = 3.14
	const huruf byte = 'G'

	fmt.Println("\n=== KONSTANTA DENGAN TIPE ===")
	fmt.Printf("tinggi: %.1f (tipe %T)\n", tinggi, tinggi)
	fmt.Printf("phi: %.2f (tipe %T)\n", phi, phi)
	fmt.Printf("huruf: %c (tipe %T)\n", huruf, huruf)

	const (
		negara   = "Indonesia"
		kota     = "Pekalongan"
		tahun    = 2026
		isActive = true
	)

	fmt.Println("\n=== GROUPED CONSTANT ===")
	fmt.Println("Negara:", negara)
	fmt.Println("Kota:", kota)
	fmt.Println("Tahun:", tahun)
	fmt.Println("Aktif:", isActive)

	const (
		senin = iota + 1
		selasa
		rabu
		kamis
		jumat
		sabtu
		minggu
	)

	fmt.Println("\n=== IOTA (HARI) ===")
	fmt.Println("Senin:", senin)
	fmt.Println("Selasa:", selasa)
	fmt.Println("Rabu:", rabu)
	fmt.Println("Kamis:", kamis)
	fmt.Println("Jumat:", jumat)
	fmt.Println("Sabtu:", sabtu)
	fmt.Println("Minggu:", minggu)

	const (
		_  = iota
		KB = 1 << (10 * iota)
		MB
		GB
	)

	fmt.Println("\n=== IOTA UNTUK UKURAN DATA ===")
	fmt.Println("KB:", KB)
	fmt.Println("MB:", MB)
	fmt.Println("GB:", GB)

	const (
		StatusPending = "PENDING"
		StatusProses  = "PROSES"
		StatusSelesai = "SELESAI"
	)

	const (
		nilaiTugas    = 80
		nilaiUTS      = 85
		nilaiUAS      = 90
		jumlahMapel   = 3
		nilaiMaksimum = 100
	)

	totalNilai := nilaiTugas + nilaiUTS + nilaiUAS
	rataRata := float64(totalNilai) / jumlahMapel
	persentase := (rataRata / nilaiMaksimum) * 100

	fmt.Println("\n=== KONSTANTA DALAM PERHITUNGAN ===")
	fmt.Println("Status:", StatusProses)
	fmt.Println("Total nilai:", totalNilai)
	fmt.Printf("Rata-rata: %.2f\n", rataRata)
	fmt.Printf("Persentase: %.2f%%\n", persentase)
}
