package main

import "fmt"

func main() {

	// 1. INTEGER (ANGKA BULAT)
	var umur int = 18
	fmt.Println("Umur:", umur)

	// 2. FLOAT (ANGKA DESIMAL)
	var tinggi float64 = 170.5
	fmt.Println("Tinggi:", tinggi)

	// 3. STRING (TEKS)
	var nama string = "Zoro"
	fmt.Println("Nama:", nama)

	// 4. BOOLEAN (TRUE / FALSE)
	var belajar bool = true
	fmt.Println("Sedang belajar Go:", belajar)

	// 5. ZERO VALUE
	var angka int
	var desimal float64
	var teks string
	var status bool

	fmt.Println("Zero Value Integer:", angka)
	fmt.Println("Zero Value Float:", desimal)
	fmt.Println("Zero Value String:", teks)
	fmt.Println("Zero Value Boolean:", status)

	// 6. KONVERSI TIPE DATA
	var nilai int = 100
	var hasil float64 = float64(nilai)

	fmt.Println("Nilai awal:", nilai)
	fmt.Println("Setelah konversi:", hasil)
}
