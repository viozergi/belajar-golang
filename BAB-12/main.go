package main

import "fmt"

type Mahasiswa struct {
	Nama    string
	Jurusan string
	Umur    int
}

func (m Mahasiswa) Perkenalan() {
	fmt.Printf("Halo, nama saya %s, jurusan %s, umur %d tahun.\n", m.Nama, m.Jurusan, m.Umur)
}

func (m Mahasiswa) TahunLahir(tahunSekarang int) int {
	return tahunSekarang - m.Umur
}

func (m Mahasiswa) UbahNamaValue(nama string) {
	m.Nama = nama
	fmt.Println("Nama di dalam method value receiver:", m.Nama)
}

func (m *Mahasiswa) UbahNamaPointer(nama string) {
	m.Nama = nama
}

func (m *Mahasiswa) TambahUmur(tahun int) {
	m.Umur += tahun
}

func main() {
	mhs := Mahasiswa{Nama: "Adit", Jurusan: "Teknik Informatika", Umur: 21}

	fmt.Println("=== METHOD SEDERHANA ===")
	mhs.Perkenalan()

	fmt.Println("\n=== METHOD DENGAN RETURN VALUE ===")
	tahunLahir := mhs.TahunLahir(2026)
	fmt.Println("Tahun lahir:", tahunLahir)

	fmt.Println("\n=== VALUE RECEIVER ===")
	fmt.Println("Sebelum:", mhs.Nama)
	mhs.UbahNamaValue("Bima")
	fmt.Println("Sesudah:", mhs.Nama)

	fmt.Println("\n=== POINTER RECEIVER ===")
	fmt.Println("Sebelum:", mhs.Nama, "| Umur:", mhs.Umur)
	mhs.UbahNamaPointer("Santi")
	mhs.TambahUmur(1)
	fmt.Println("Sesudah:", mhs.Nama, "| Umur:", mhs.Umur)

	fmt.Println("\n=== DATA AKHIR ===")
	mhs.Perkenalan()
}
