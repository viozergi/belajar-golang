# BAB 12 - Method

## Tujuan
Mempelajari penggunaan method di Go untuk memberikan perilaku (fungsi) pada tipe data struct.

## Materi
- **Method dasar**: fungsi yang menempel pada struct dengan receiver.
- **Method dengan return value**: method yang mengembalikan nilai.
- **Value receiver**: perubahan data hanya berlaku pada salinan, tidak mengubah data asli.
- **Pointer receiver**: perubahan data langsung memengaruhi struct asli.

## File
- `main.go` - Contoh method perkenalan, perhitungan tahun lahir, serta perbedaan value receiver dan pointer receiver.

## Cara Menjalankan
```bash
go run main.go
```

## Hasil Pembelajaran
- Memahami cara mendefinisikan method pada struct.
- Menggunakan method dengan parameter dan return value.
- Membedakan efek value receiver dan pointer receiver pada data struct.
