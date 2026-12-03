package main

import "fmt"

func main() {

	// 1. MEMBUAT VARIABEL DENGAN VAR
	var nama string = "Zoro"
	var umur int = 18

	fmt.Println("Nama:", nama)
	fmt.Println("Umur:", umur)

	// 2. TYPE INFERENCE
	var kota = "Wano Kuni"
	fmt.Println("Kota:", kota)

	// 3. SHORT DECLARATION
	jurusan := "Rekayasa Perangkat Lunak"
	fmt.Println("Jurusan:", jurusan)

	// 4. MENGUBAH NILAI VARIABEL
	umur = 20
	fmt.Println("Umur setelah diubah:", umur)

	// 5. MULTIPLE DECLARATION
	a, b, c := 10, 20, 30

	fmt.Println("Angka A:", a)
	fmt.Println("Angka B:", b)
	fmt.Println("Angka C:", c)

	// 6. OPERASI MATEMATIKA DENGAN VARIABEL

	angka1 := 100
	angka2 := 50

	hasilTambah := angka1 + angka2
	hasilKurang := angka1 - angka2
	hasilKali := angka1 * angka2
	hasilBagi := angka1 / angka2

	fmt.Println("Penjumlahan:", hasilTambah)
	fmt.Println("Pengurangan:", hasilKurang)
	fmt.Println("Perkalian:", hasilKali)
	fmt.Println("Pembagian:", hasilBagi)
}
