package main

import "fmt"

func main() {
	angka1 := 20
	angka2 := 6

	fmt.Println("=== OPERATOR ARITMATIKA ===")
	fmt.Println("angka1:", angka1)
	fmt.Println("angka2:", angka2)
	fmt.Println("Penjumlahan:", angka1+angka2)
	fmt.Println("Pengurangan:", angka1-angka2)
	fmt.Println("Perkalian:", angka1*angka2)
	fmt.Println("Pembagian:", angka1/angka2)
	fmt.Println("Modulus:", angka1%angka2)

	hasilFloat := float64(angka1) / float64(angka2)
	fmt.Printf("Pembagian desimal: %.2f\n", hasilFloat)

	x := 5
	y := 7
	namaA := "andi"
	namaB := "budi"

	fmt.Println("\n=== OPERATOR PERBANDINGAN ===")
	fmt.Println("x == y:", x == y)
	fmt.Println("x != y:", x != y)
	fmt.Println("x < y:", x < y)
	fmt.Println("x <= y:", x <= y)
	fmt.Println("x > y:", x > y)
	fmt.Println("x >= y:", x >= y)
	fmt.Println("namaA == namaB:", namaA == namaB)

	nilai := 85
	lulus := nilai >= 75
	punyaTugas := true
	sudahAbsen := false

	fmt.Println("\n=== OPERATOR LOGIKA ===")
	fmt.Println("nilai:", nilai)
	fmt.Println("lulus:", lulus)
	fmt.Println("lulus && punyaTugas:", lulus && punyaTugas)
	fmt.Println("lulus && !punyaTugas:", lulus && !punyaTugas)
	fmt.Println("sudahAbsen || punyaTugas:", sudahAbsen || punyaTugas)
	fmt.Println("!sudahAbsen:", !sudahAbsen)

	angka := 10
	fmt.Println("\n=== OPERATOR ASSIGNMENT ===")
	fmt.Println("Nilai awal:", angka)
	angka += 5
	fmt.Println("Setelah += 5:", angka)
	angka -= 3
	fmt.Println("Setelah -= 3:", angka)
	angka *= 2
	fmt.Println("Setelah *= 2:", angka)
	angka /= 4
	fmt.Println("Setelah /= 4:", angka)
	angka %= 2
	fmt.Println("Setelah %= 2:", angka)

	counter := 1
	fmt.Println("\n=== INCREMENT DAN DECREMENT ===")
	fmt.Println("Counter awal:", counter)
	counter++
	fmt.Println("Setelah increment:", counter)
	counter++
	fmt.Println("Setelah increment lagi:", counter)
	counter--
	fmt.Println("Setelah decrement:", counter)

	harga := 15000
	jumlah := 3
	punyaMember := true
	totalBelanja := harga * jumlah
	diskon := 0

	if totalBelanja >= 40000 && punyaMember {
		diskon = 5000
	}

	totalBayar := totalBelanja - diskon
	dapatPoin := totalBayar >= 30000 || punyaMember

	fmt.Println("\n=== CONTOH KASUS SEDERHANA ===")
	fmt.Println("Harga:", harga)
	fmt.Println("Jumlah:", jumlah)
	fmt.Println("Total belanja:", totalBelanja)
	fmt.Println("Diskon:", diskon)
	fmt.Println("Total bayar:", totalBayar)
	fmt.Println("Dapat poin:", dapatPoin)
}
