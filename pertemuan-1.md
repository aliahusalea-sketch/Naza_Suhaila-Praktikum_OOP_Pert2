# Pertemuan 1: struct, method, dan enkapsulasi

Go tidak punya class. Padanannya adalah struct (data), method (perilaku), dan fungsi `New...` (pembuat objek). Hari ini Anda tidak dinilai dari menulis kode, tetapi dari memahami dan menguji kode yang ditulis AI.

Studi kasus: kasir kantin kampus.

## Langkah A: modelkan dulu, tanpa kode

Tempel prompt ini ke AI yang Anda pakai:

```
Saya mahasiswa yang sedang belajar OOP memakai Go. Jangan tulis kode dulu.

Kasus: kasir kantin kampus. Kantin menjual beberapa menu dengan harga dan stok.
Pembeli memesan satu atau lebih menu dengan jumlah tertentu. Stok berkurang saat
pesanan dibuat, dan pesanan ditolak kalau stok tidak cukup.

Tugas Anda:
1. Sebutkan struct yang dibutuhkan, beserta field dan method masing-masing.
2. Untuk tiap field, tentukan exported atau unexported, dan beri alasannya dalam satu kalimat.
3. Sebutkan aturan yang harus selalu benar (misalnya stok tidak boleh negatif)
   dan method mana yang menjaganya.
```

Baca jawabannya. Tandai bagian yang tidak Anda setujui atau tidak Anda pahami, lalu tanyakan lagi ke AI sampai jelas.

## Langkah B: minta kodenya

```
Sekarang tulis kodenya dengan batasan berikut:
- Go 1.27, hanya standard library.
- Nama module di go.mod adalah `praktikum`.
- Semua struct berada di package `kantin` (folder `kantin/`), terpisah dari `main.go`.
- Semua field unexported; data hanya boleh berubah lewat method.
- Setiap struct dibuat lewat fungsi `New...` yang menolak data tidak valid dengan mengembalikan `error`.
- `main.go` menunjukkan satu pesanan berhasil dan satu pesanan ditolak.
Jelaskan untuk tiap method kenapa memakai pointer receiver atau value receiver.
```

Simpan kodenya ke folder ini, lalu jalankan:

```bash
docker compose run --rm app go run .
```

## Langkah C: coba rusak datanya (tanpa AI)

1. Di `main.go`, coba ubah stok sebuah menu secara langsung tanpa lewat method, misalnya `m.stok = -5`. Nama field bisa berbeda, sesuaikan dengan kode Anda. Jalankan, lalu catat pesan error yang muncul.
2. Salin definisi struct menu beserta method-nya ke `main.go` (package `main`), lalu ulangi percobaan nomor 1 terhadap salinan itu. Catat apa yang terjadi sekarang.
3. Kembalikan kode ke keadaan semula.

## Pertanyaan yang harus bisa Anda jawab

- Kenapa field ini ditulis dengan huruf kecil?
- Kenapa method ini memakai pointer receiver? Apa yang terjadi kalau diganti value receiver?
- Apa gunanya fungsi `New...`, dan apa yang dikembalikannya kalau datanya tidak valid?
- Dari langkah C: enkapsulasi di Go berlaku per struct atau per package?

## Yang dikumpulkan

- Kode yang berjalan dengan `docker compose run --rm app go run .`
- Daftar struct dari langkah A yang sudah Anda periksa, dengan alasan exported/unexported tiap field.
- Catatan langkah C: pesan error dari percobaan 1, hasil percobaan 2, dan penjelasan satu paragraf.
- Semua prompt yang Anda pakai.
