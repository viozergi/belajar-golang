package main

import "fmt"

func sapa() {
	fmt.Println("Halo dari fungsi!")
}

func halo(nama string) {
	fmt.Println("Halo", nama)
}

func tambah(a, b int) {
	fmt.Println("Hasil tambah:", a+b)
}

func kali(a, b int) int {
	return a * b
}

func hitung(a, b int) (int, int) {
	return a + b, a * b
}

func bagi(a, b int) (hasil int) {
	hasil = a / b
	return
}

func main() {
	fmt.Println("=== FUNGSI SEDERHANA ===")
	sapa()

	fmt.Println("\n=== FUNGSI DENGAN PARAMETER ===")
	halo("Golang")
	tambah(10, 5)

	fmt.Println("\n=== FUNGSI DENGAN RETURN VALUE ===")
	hasilKali := kali(3, 4)
	fmt.Println("Hasil kali:", hasilKali)

	fmt.Println("\n=== MULTIPLE RETURN VALUE ===")
	jumlah, perkalian := hitung(2, 5)
	fmt.Println("Jumlah:", jumlah)
	fmt.Println("Perkalian:", perkalian)

	fmt.Println("\n=== NAMED RETURN VALUE ===")
	hasilBagi := bagi(10, 2)
	fmt.Println("Hasil bagi:", hasilBagi)

	fmt.Println("\n=== FUNCTION AS VALUE ===")
	salam := func(nama string) {
		fmt.Println("Hai", nama)
	}
	salam("Zoro")
}
