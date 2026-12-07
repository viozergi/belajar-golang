# BAB 11 - Struct

## Tujuan
Mempelajari penggunaan `struct` di Go untuk mengelompokkan data yang saling berhubungan dalam satu tipe data.

## Materi
- **Struct dasar**: mendefinisikan `struct` dan field-nya.
- **Nested struct**: struct di dalam struct (`Alamat` pada `Mahasiswa`).
- **Zero value struct**: nilai default saat struct belum diisi.
- **Struct literal**: membuat dan mengisi struct secara langsung.
- **Pointer ke struct**: mengubah data struct melalui fungsi.
- **Slice of struct**: menyimpan banyak data struct dalam slice.
- **Anonymous struct**: struct tanpa nama tipe.

## File
- `main.go` - Contoh penggunaan struct dasar, nested struct, pointer, slice of struct, dan anonymous struct.

## Cara Menjalankan
```bash
go run main.go
```

## Hasil Pembelajaran
- Membuat tipe data sendiri dengan `struct`.
- Mengakses dan mengubah field struct, termasuk nested field.
- Memahami efek perubahan data saat menggunakan pointer ke struct.
- Mengelola kumpulan data object dengan slice of struct.
