package main

import "fmt"

func main() {
	var umur int = 18
	var jumlahSiswa uint = 30
	var suhu int16 = -10
	var populasi int64 = 2750000000

	fmt.Println("=== INTEGER ===")
	fmt.Printf("umur: %d (tipe %T)\n", umur, umur)
	fmt.Printf("jumlahSiswa: %d (tipe %T)\n", jumlahSiswa, jumlahSiswa)
	fmt.Printf("suhu: %d (tipe %T)\n", suhu, suhu)
	fmt.Printf("populasi: %d (tipe %T)\n", populasi, populasi)

	var tinggi float64 = 170.5
	var berat float32 = 65.25
	phi := 3.14159

	fmt.Println("\n=== FLOAT ===")
	fmt.Printf("tinggi: %.2f (tipe %T)\n", tinggi, tinggi)
	fmt.Printf("berat: %.2f (tipe %T)\n", berat, berat)
	fmt.Printf("phi: %.5f (tipe %T)\n", phi, phi)

	var nama string = "Zoro"
	kota := "Wano Kuni"
	sapaan := "Halo, " + nama + " dari " + kota

	fmt.Println("\n=== STRING ===")
	fmt.Println("nama:", nama)
	fmt.Println("kota:", kota)
	fmt.Println("sapaan:", sapaan)
	fmt.Println("panjang nama:", len(nama))
	fmt.Println("panjang kota:", len(kota))

	var belajar bool = true
	var lulus bool = false
	nilai := 85

	fmt.Println("\n=== BOOLEAN ===")
	fmt.Println("belajar:", belajar)
	fmt.Println("lulus:", lulus)
	fmt.Println("nilai > 75:", nilai > 75)
	fmt.Println("nilai == 100:", nilai == 100)

	var huruf byte = 'A'
	var simbol rune = '日'

	fmt.Println("\n=== BYTE DAN RUNE ===")
	fmt.Printf("huruf: %c (nilai %d, tipe %T)\n", huruf, huruf, huruf)
	fmt.Printf("simbol: %c (unicode %U, tipe %T)\n", simbol, simbol, simbol)

	var angkaDefault int
	var desimalDefault float64
	var teksDefault string
	var statusDefault bool

	fmt.Println("\n=== ZERO VALUE ===")
	fmt.Println("int:", angkaDefault)
	fmt.Println("float64:", desimalDefault)
	fmt.Println("string:", teksDefault)
	fmt.Println("bool:", statusDefault)

	var nilaiInt int = 100
	var nilaiFloat float64 = float64(nilaiInt)
	var nilaiKembali int = int(tinggi)
	var nilaiString string = fmt.Sprintf("Nilai saya %d", nilaiInt)

	fmt.Println("\n=== KONVERSI TIPE DATA ===")
	fmt.Printf("nilaiInt: %d (tipe %T)\n", nilaiInt, nilaiInt)
	fmt.Printf("nilaiFloat: %.2f (tipe %T)\n", nilaiFloat, nilaiFloat)
	fmt.Printf("tinggi awal: %.2f -> nilaiKembali: %d (tipe %T)\n", tinggi, nilaiKembali, nilaiKembali)
	fmt.Println("nilaiString:", nilaiString)

	total := float64(nilaiInt) + tinggi
	rataRata := total / 2

	fmt.Println("\n=== OPERASI DENGAN TIPE YANG SESUAI ===")
	fmt.Printf("total: %.2f\n", total)
	fmt.Printf("rata-rata: %.2f\n", rataRata)
}
