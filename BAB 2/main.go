package main

import (
	"fmt"
	"strings"
)

func tampilkanJudul() {
	fmt.Println("=== BELAJAR STRUKTUR DASAR GO ===")
	fmt.Println(strings.Repeat("-", 34))
}

func main() {
	tampilkanJudul()

	fmt.Println("Package : main")
	fmt.Println("Import  : fmt, strings")
	fmt.Println("Fungsi  : main() sebagai entry point")

	nama := "SantriKoding"
	topik := "Struktur Dasar Program Golang"

	fmt.Println()
	fmt.Println("Halo,", nama)
	fmt.Println("Topik :", topik)
	fmt.Printf("Jumlah karakter nama: %d\n", len(nama))
	fmt.Printf("Jumlah karakter topik: %d\n", len(topik))

	fmt.Println()
	fmt.Println("Program selesai dijalankan.")
}
