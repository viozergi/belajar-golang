package main

import "fmt"

func main() {
	var nama string = "Zoro"
	var umur int = 18
	var tinggi float64 = 170.5
	var aktif bool = true

	fmt.Println("=== DEKLARASI DENGAN VAR ===")
	fmt.Println("Nama:", nama)
	fmt.Println("Umur:", umur)
	fmt.Println("Tinggi:", tinggi)
	fmt.Println("Aktif:", aktif)

	var kota = "Wano Kuni"
	var tahun = 2026
	var suhu = 36.5

	fmt.Println("\n=== TYPE INFERENCE ===")
	fmt.Printf("kota: %s (tipe %T)\n", kota, kota)
	fmt.Printf("tahun: %d (tipe %T)\n", tahun, tahun)
	fmt.Printf("suhu: %.1f (tipe %T)\n", suhu, suhu)

	jurusan := "Rekayasa Perangkat Lunak"
	semester := 4
	ipk := 3.85

	fmt.Println("\n=== SHORT DECLARATION ===")
	fmt.Println("Jurusan:", jurusan)
	fmt.Println("Semester:", semester)
	fmt.Println("IPK:", ipk)

	umur = 20
	semester = 5
	ipk = 3.9

	fmt.Println("\n=== REASSIGNMENT ===")
	fmt.Println("Umur baru:", umur)
	fmt.Println("Semester baru:", semester)
	fmt.Println("IPK baru:", ipk)

	var (
		negara    = "Indonesia"
		provinsi  = "Jawa Tengah"
		kodePos   = 51111
		terdaftar = true
	)

	fmt.Println("\n=== GROUPED VAR DECLARATION ===")
	fmt.Println("Negara:", negara)
	fmt.Println("Provinsi:", provinsi)
	fmt.Println("Kode Pos:", kodePos)
	fmt.Println("Terdaftar:", terdaftar)

	a, b, c := 10, 20, 30
	namaDepan, namaBelakang := "Roronoa", "Zoro"
	x, y := 15, 4

	fmt.Println("\n=== MULTIPLE DECLARATION ===")
	fmt.Println("a:", a, "b:", b, "c:", c)
	fmt.Println("Nama lengkap:", namaDepan, namaBelakang)
	fmt.Println("x:", x, "y:", y)

	x, y = y, x
	fmt.Println("Setelah swap -> x:", x, "y:", y)

	angka1 := 100
	angka2 := 50
	hasilTambah := angka1 + angka2
	hasilKurang := angka1 - angka2
	hasilKali := angka1 * angka2
	hasilBagi := angka1 / angka2
	hasilModulus := angka1 % 30

	fmt.Println("\n=== OPERASI ARITMATIKA ===")
	fmt.Println("Penjumlahan:", hasilTambah)
	fmt.Println("Pengurangan:", hasilKurang)
	fmt.Println("Perkalian:", hasilKali)
	fmt.Println("Pembagian:", hasilBagi)
	fmt.Println("Modulus:", hasilModulus)

	totalNilai := 85 + 90 + 88
	rataRata := float64(totalNilai) / 3

	fmt.Println("\n=== PENGGUNAAN VARIABEL DALAM PERHITUNGAN ===")
	fmt.Println("Total nilai:", totalNilai)
	fmt.Printf("Rata-rata: %.2f\n", rataRata)
}
