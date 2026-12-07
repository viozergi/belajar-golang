package main

import "fmt"

func main() {
	nilai := 85

	fmt.Println("=== IF ELSE ===")
	if nilai >= 90 {
		fmt.Println("Grade: A")
	} else if nilai >= 80 {
		fmt.Println("Grade: B")
	} else if nilai >= 70 {
		fmt.Println("Grade: C")
	} else {
		fmt.Println("Grade: D")
	}

	umur := 20
	punyaSIM := true

	fmt.Println("\n=== IF DENGAN KONDISI LOGIKA ===")
	if umur >= 17 && punyaSIM {
		fmt.Println("Boleh mengendarai kendaraan")
	} else {
		fmt.Println("Belum boleh mengendarai kendaraan")
	}

	if skor := 92; skor >= 90 {
		fmt.Println("Lulus dengan nilai sangat baik:", skor)
	} else {
		fmt.Println("Nilai perlu ditingkatkan:", skor)
	}

	hari := "Senin"

	fmt.Println("\n=== SWITCH DASAR ===")
	switch hari {
	case "Senin":
		fmt.Println("Awal minggu, semangat belajar")
	case "Sabtu", "Minggu":
		fmt.Println("Akhir pekan, waktu istirahat")
	default:
		fmt.Println("Hari biasa")
	}

	jam := 14

	fmt.Println("\n=== SWITCH TANPA EKSPRESI ===")
	switch {
	case jam >= 5 && jam < 12:
		fmt.Println("Selamat pagi")
	case jam >= 12 && jam < 15:
		fmt.Println("Selamat siang")
	case jam >= 15 && jam < 18:
		fmt.Println("Selamat sore")
	default:
		fmt.Println("Selamat malam")
	}

	fmt.Println("\n=== FOR LOOP DASAR ===")
	for i := 1; i <= 5; i++ {
		fmt.Println("Perulangan ke:", i)
	}

	fmt.Println("\n=== FOR SEPERTI WHILE ===")
	hitung := 1
	for hitung <= 3 {
		fmt.Println("Hitung:", hitung)
		hitung++
	}

	fmt.Println("\n=== FOR DENGAN BREAK DAN CONTINUE ===")
	for i := 1; i <= 10; i++ {
		if i%2 == 0 {
			continue
		}
		if i > 7 {
			break
		}
		fmt.Println("Angka ganjil:", i)
	}

	fmt.Println("\n=== FOR RANGE SLICE ===")
	angka := []int{10, 20, 30, 40}
	total := 0
	for index, value := range angka {
		fmt.Println("Index:", index, "Value:", value)
		total += value
	}
	fmt.Println("Total:", total)

	fmt.Println("\n=== FOR RANGE MAP ===")
	nilaiMap := map[string]int{
		"Andi": 90,
		"Budi": 85,
		"Citra": 88,
	}
	for nama, skorMap := range nilaiMap {
		fmt.Println(nama, ":", skorMap)
	}
}
