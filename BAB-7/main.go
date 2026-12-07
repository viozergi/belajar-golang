package main

import "fmt"

func main() {

	fmt.Println("=== IF ELSE ===")

	nilai := 85

	if nilai >= 90 {
		fmt.Println("Nilai A")
	} else if nilai >= 80 {
		fmt.Println("Nilai B")
	} else {
		fmt.Println("Nilai C atau di bawahnya")
	}

	fmt.Println("\n=== SWITCH ===")

	hari := "Senin"

	switch hari {
	case "Senin":
		fmt.Println("Awal minggu")
	case "Sabtu", "Minggu":
		fmt.Println("Weekend!")
	default:
		fmt.Println("Hari biasa")
	}

	fmt.Println("\n=== FOR LOOP ===")

	for i := 0; i < 5; i++ {
		fmt.Println(i)
	}

	fmt.Println("\n=== FOR TANPA KONDISI ===")

	hitung := 1

	for {
		fmt.Println("Perulangan ke:", hitung)

		hitung++

		if hitung > 3 {
			break
		}
	}

	fmt.Println("\n=== FOR RANGE ===")

	angka := []int{1, 2, 3, 4}

	for index, value := range angka {
		fmt.Println("Index:", index, "Value:", value)
	}

}
