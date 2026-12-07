package main

import "fmt"

func main() {

	// 1. MEMBUAT VARIABEL
	angka1 := 20
	angka2 := 6

	// 2. OPERATOR ARITMATIKA
	tambah := angka1 + angka2
	kurang := angka1 - angka2
	kali := angka1 * angka2
	bagi := angka1 / angka2
	sisa := angka1 % angka2

	// 3. MENAMPILKAN HASIL
	fmt.Println("Penjumlahan:", tambah)
	fmt.Println("Pengurangan:", kurang)
	fmt.Println("Perkalian:", kali)
	fmt.Println("Pembagian:", bagi)
	fmt.Println("Sisa Pembagian:", sisa)

	//2. operator perbandingan
	x := 5
	y := 7
	fmt.Println(x < y)  // true
	fmt.Println(x == y) // false
	//3. operator logika
}
