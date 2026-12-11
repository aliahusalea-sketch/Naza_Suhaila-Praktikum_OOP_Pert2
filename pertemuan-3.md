# Pertemuan 3: interface, polimorfisme, dan unit test

Di pertemuan 2, makanan tidak bisa dikirim ke fungsi yang meminta `Menu`. Jalan keluarnya adalah interface: fungsi tidak meminta tipe tertentu, tetapi "apa pun yang punya method ini". Di Go, sebuah tipe memenuhi interface secara otomatis, tanpa kata `implements`.

Lanjutan kasus: pesanan sekarang bisa dibayar dengan tunai atau QRIS.

## Langkah A: rancang interface-nya, tanpa kode

```
Saya mahasiswa yang sedang belajar OOP memakai Go. Jangan tulis kode dulu.

Pesanan kantin bisa dibayar dengan tunai (ada uang yang diserahkan dan kembalian)
atau QRIS (ada saldo, tidak ada kembalian). Nanti akan ada metode pembayaran lain.

1. Rancang satu interface `MetodeBayar` sekecil mungkin. Jelaskan kenapa tiap method perlu ada.
2. Sebutkan struct yang memenuhi interface itu beserta field masing-masing.
3. Jelaskan bagaimana Go mengetahui sebuah struct memenuhi interface,
   dan apa bedanya dengan `implements` di Java.
```

## Langkah B: minta kodenya

```
Tulis kodenya dengan batasan:
- Lanjutkan kode saya di bawah. Tetap Go 1.27, standard library saja, module `praktikum`.
- Interface `MetodeBayar` serta struct `Tunai` dan `QRIS` berada di package `kantin`,
  masing-masing struct di file sendiri.
- Pesanan punya satu method untuk membayar yang menerima `MetodeBayar`.
  Method itu tidak boleh memeriksa jenis pembayaran dengan `if` atau `switch`.
- Pembayaran yang gagal mengembalikan `error`.
- `main.go` menunjukkan satu pembayaran tunai berhasil, satu tunai gagal karena uang kurang,
  dan satu QRIS berhasil.

[tempel kode Anda di sini]
```

```bash
docker compose run --rm app go run .
```

## Langkah C: uji sifat interface (tanpa AI, kecuali nomor 3)

1. Cari di seluruh kode: di baris mana tertulis bahwa `Tunai` memenuhi `MetodeBayar`? Catat jawaban Anda.
2. Ubah nama salah satu method milik `QRIS`, misalnya dengan menambah satu huruf, lalu jalankan. Catat pesan error dan di file mana error itu muncul. Kembalikan seperti semula.
3. Tambahkan metode pembayaran ketiga di file baru: `Voucher`, yang punya nilai, ditolak kalau nilainya kurang dari total, dan tidak memberi kembalian. Boleh memakai AI, dengan satu syarat: file yang sudah ada tidak boleh berubah, kecuali `main.go`. Periksa sendiri apakah syarat itu terpenuhi.

## Langkah D: test dari skenario bahasa biasa

Tulis sendiri, tanpa AI, minimal enam skenario dalam tabel seperti ini. Paling sedikit dua di antaranya harus skenario yang ditolak.

| Skenario | Masukan | Hasil yang diharapkan |
|---|---|---|
| Tunai lebih | total 15.000, uang 20.000 | berhasil, kembalian 5.000 |
| Tunai kurang | total 15.000, uang 10.000 | ditolak |

Lalu minta AI mengubahnya menjadi test:

```
Ubah skenario di bawah ini menjadi table-driven test memakai package `testing` saja.
- Satu baris tabel untuk tiap skenario, dan nama subtest memakai nama skenarionya.
- File test berada di folder `kantin/`.
- Jangan ubah kode selain file test. Kalau ada test yang gagal, laporkan saja, jangan diperbaiki.

[tempel tabel skenario dan kode Anda di sini]
```

```bash
docker compose run --rm app go test ./... -v
```

Terakhir, rusak satu aturan dengan sengaja di kode (bukan di test), misalnya hapus pemeriksaan uang kurang. Jalankan test lagi dan catat test mana yang gagal. Kembalikan kodenya.

## Pertanyaan yang harus bisa Anda jawab

- Di baris mana tertulis bahwa `Tunai` memenuhi `MetodeBayar`?
- Saat menambah `Voucher`, file mana yang berubah dan mana yang tidak? Kenapa itu penting?
- Kalau semua test lulus, apa yang sudah terbukti dan apa yang belum?
- Skenario apa yang belum Anda uji?

## Yang dikumpulkan

- Kode yang berjalan, termasuk `Voucher`.
- Tabel skenario yang Anda tulis sendiri.
- Output `go test ./... -v` dengan semua test lulus.
- Catatan langkah C nomor 1 dan 2, serta test mana yang gagal saat aturan dirusak.
- Semua prompt yang Anda pakai.
