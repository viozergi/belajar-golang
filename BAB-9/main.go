package main

import "fmt"

func ubahTanpaPointer(x int) {
	x = 100
}

func ubahDenganPointer(x *int) {
	*x = 100
}

func main() {
	angka := 10
	ptr := &angka

	fmt.Println("=== POINTER DASAR ===")
	fmt.Println("Nilai angka:", angka)
	fmt.Println("Alamat angka:", &angka)
	fmt.Println("Nilai pointer ptr:", ptr)
	fmt.Println("Nilai melalui pointer:", *ptr)

	fmt.Println("\n=== UBAH NILAI TANPA POINTER ===")
	nilaiA := 10
	ubahTanpaPointer(nilaiA)
	fmt.Println("Nilai setelah fungsi tanpa pointer:", nilaiA)

	fmt.Println("\n=== UBAH NILAI DENGAN POINTER ===")
	nilaiB := 10
	ubahDenganPointer(&nilaiB)
	fmt.Println("Nilai setelah fungsi dengan pointer:", nilaiB)

	fmt.Println("\n=== POINTER DENGAN NEW ===")
	angkaBaru := new(int)
	*angkaBaru = 50
	fmt.Println("Nilai angkaBaru:", *angkaBaru)
	fmt.Println("Alamat angkaBaru:", angkaBaru)
}
