# BAB 13 - Interface

## Tujuan
Mempelajari penggunaan interface di Go untuk membuat kode yang lebih fleksibel dan modular.

## Materi
- **Interface dasar**: mendefinisikan kontrak method yang harus dipenuhi oleh sebuah tipe.
- **Implementasi implisit**: struct otomatis memenuhi interface jika method-nya sesuai.
- **Interface sebagai parameter**: fungsi dapat menerima berbagai tipe yang memenuhi interface yang sama.
- **Slice of interface**: menyimpan beberapa tipe berbeda dalam satu slice berbasis interface.
- **Interface kosong (`interface{}`)**: menerima nilai dengan tipe apa pun.
- **Type switch**: mengecek tipe data asli dari nilai interface kosong.

## File
- `main.go` - Contoh interface `BisaBerjalan`, implementasi pada struct `Manusia` dan `Robot`, interface kosong, dan type switch.

## Cara Menjalankan
```bash
go run main.go
```

## Hasil Pembelajaran
- Memahami cara kerja interface di Go tanpa deklarasi implements eksplisit.
- Menggunakan interface untuk membuat fungsi yang lebih umum dan reusable.
- Mengolah data bertipe interface kosong dengan type switch.
