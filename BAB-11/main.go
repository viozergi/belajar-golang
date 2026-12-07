package main

import "fmt"

type Alamat struct {
	Kota    string
	Jalan   string
	KodePos string
}

type Mahasiswa struct {
	Nama   string
	Umur   int
	Aktif  bool
	Alamat Alamat
	Hobi   []string
}

func buatMahasiswa(nama string, umur int, aktif bool, kota, jalan, kodePos string, hobi []string) Mahasiswa {
	return Mahasiswa{
		Nama:  nama,
		Umur:  umur,
		Aktif: aktif,
		Alamat: Alamat{
			Kota:    kota,
			Jalan:   jalan,
			KodePos: kodePos,
		},
		Hobi: hobi,
	}
}

func ubahUmur(m *Mahasiswa, umurBaru int) {
	m.Umur = umurBaru
}

func tambahHobi(m *Mahasiswa, hobi string) {
	m.Hobi = append(m.Hobi, hobi)
}

func tampilkanMahasiswa(m Mahasiswa) {
	status := "Tidak aktif"
	if m.Aktif {
		status = "Aktif"
	}

	fmt.Println("Nama:", m.Nama)
	fmt.Println("Umur:", m.Umur)
	fmt.Println("Status:", status)
	fmt.Println("Alamat:", m.Alamat.Jalan+", "+m.Alamat.Kota, m.Alamat.KodePos)
	fmt.Println("Hobi:", m.Hobi)
}

func main() {
	var kosong Mahasiswa

	fmt.Println("=== ZERO VALUE STRUCT ===")
	fmt.Println("Nama:", kosong.Nama)
	fmt.Println("Umur:", kosong.Umur)
	fmt.Println("Aktif:", kosong.Aktif)
	fmt.Println("Alamat:", kosong.Alamat)
	fmt.Println("Hobi:", kosong.Hobi)

	var mhs1 Mahasiswa
	mhs1.Nama = "Budi"
	mhs1.Umur = 20
	mhs1.Aktif = true
	mhs1.Alamat = Alamat{Kota: "Jakarta", Jalan: "Jl. Mawar", KodePos: "10110"}
	mhs1.Hobi = []string{"Membaca", "Coding"}

	fmt.Println("\n=== STRUCT DASAR ===")
	tampilkanMahasiswa(mhs1)

	mhs2 := Mahasiswa{
		Nama:  "Ani",
		Umur:  22,
		Aktif: false,
		Alamat: Alamat{
			Kota:    "Bandung",
			Jalan:   "Jl. Merdeka",
			KodePos: "40111",
		},
		Hobi: []string{"Menulis"},
	}

	fmt.Println("\n=== STRUCT LITERAL ===")
	fmt.Println("Nama:", mhs2.Nama)
	fmt.Println("Kota:", mhs2.Alamat.Kota)

	fmt.Println("\n=== POINTER KE STRUCT ===")
	fmt.Println("Sebelum:", mhs2.Nama, "| Umur:", mhs2.Umur, "| Hobi:", mhs2.Hobi)
	ubahUmur(&mhs2, 25)
	tambahHobi(&mhs2, "Traveling")
	fmt.Println("Sesudah:", mhs2.Nama, "| Umur:", mhs2.Umur, "| Hobi:", mhs2.Hobi)

	fmt.Println("\n=== SLICE OF STRUCT ===")
	daftarMahasiswa := []Mahasiswa{
		buatMahasiswa("Citra", 21, true, "Surabaya", "Jl. Pahlawan", "60111", []string{"Desain", "Fotografi"}),
		buatMahasiswa("Doni", 23, true, "Yogyakarta", "Jl. Malioboro", "55111", []string{"Musik"}),
		buatMahasiswa("Eka", 19, false, "Semarang", "Jl. Pemuda", "50132", []string{"Olahraga", "Game"}),
	}

	for i, mhs := range daftarMahasiswa {
		fmt.Println("\nMahasiswa ke-", i+1)
		tampilkanMahasiswa(mhs)
	}

	fmt.Println("\n=== ANONYMOUS STRUCT ===")
	mataKuliah := struct {
		Kode string
		Nama string
		SKS  int
	}{
		Kode: "IF101",
		Nama: "Pemrograman Dasar",
		SKS:  3,
	}
	fmt.Println(mataKuliah.Kode, "-", mataKuliah.Nama, "(", mataKuliah.SKS, "SKS)")
}
