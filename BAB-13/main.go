package main

import "fmt"

type BisaBerjalan interface {
	Jalan()
}

type Manusia struct {
	Nama string
}

type Robot struct {
	Kode string
}

func (m Manusia) Jalan() {
	fmt.Println(m.Nama, "sedang berjalan")
}

func (r Robot) Jalan() {
	fmt.Println("Robot", r.Kode, "berjalan otomatis")
}

func Gerakkan(b BisaBerjalan) {
	b.Jalan()
}

func CetakData(data interface{}) {
	fmt.Println("Data:", data)
}

func CekTipe(data interface{}) {
	switch v := data.(type) {
	case string:
		fmt.Println("Tipe string:", v)
	case int:
		fmt.Println("Tipe int:", v)
	case bool:
		fmt.Println("Tipe bool:", v)
	case Manusia:
		fmt.Println("Tipe Manusia:", v.Nama)
	default:
		fmt.Println("Tipe tidak dikenali")
	}
}

func main() {
	m := Manusia{Nama: "Andi"}
	r := Robot{Kode: "RX-01"}

	fmt.Println("=== INTERFACE ===")
	Gerakkan(m)
	Gerakkan(r)

	fmt.Println("\n=== SLICE OF INTERFACE ===")
	daftar := []BisaBerjalan{
		Manusia{Nama: "Budi"},
		Robot{Kode: "RX-02"},
		Manusia{Nama: "Citra"},
	}

	for _, item := range daftar {
		Gerakkan(item)
	}

	fmt.Println("\n=== INTERFACE KOSONG ===")
	CetakData("Belajar Golang")
	CetakData(2026)
	CetakData(true)

	fmt.Println("\n=== TYPE SWITCH ===")
	CekTipe("Halo")
	CekTipe(100)
	CekTipe(m)
	CekTipe(3.14)
}
