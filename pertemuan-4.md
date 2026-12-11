# Pertemuan 4: review, refactoring, dan demo

Tiga pertemuan terakhir Anda meminta AI menulis kode. Hari ini Anda menjadi reviewer: membaca kode yang buruk, membuktikan masalahnya dengan test, memperbaikinya, lalu mempertanggungjawabkan hasilnya.

Bahan: folder `kasir-buruk/`. Kodenya sengaja ditulis buruk dan mengandung bug sungguhan.

## Langkah A: baca sendiri dulu (tanpa AI)

```bash
docker compose run --rm app go run ./kasir-buruk
```

Bandingkan output-nya dengan isi `main()`. Tulis minimal tiga masalah yang Anda temukan sendiri. Sebagai panduan, periksa empat hal:

- Siapa saja yang bisa mengubah data?
- Berapa banyak tugas yang dikerjakan satu fungsi?
- Apa yang harus diubah kalau ada metode pembayaran baru?
- Bagaimana pemanggil tahu bahwa sebuah transaksi gagal?

## Langkah B: minta review dari AI

```
Anda reviewer senior Go. Review kode di bawah ini. Jangan tulis perbaikannya dulu.
Untuk tiap masalah, sebutkan: barisnya, kenapa bermasalah, dan prinsip mana yang dilanggar
(enkapsulasi, satu tanggung jawab, polimorfisme lewat interface, atau penanganan error).
Urutkan dari yang paling berbahaya. Pisahkan bug (hasilnya salah) dari masalah desain.

[tempel isi kasir-buruk/main.go di sini]
```

Bandingkan dengan daftar Anda: mana yang hanya Anda temukan, mana yang hanya AI temukan, dan adakah temuan AI yang menurut Anda keliru?

## Langkah C: buktikan bug dengan test

```
Tulis test untuk kode ini di `kasir-buruk/main_test.go`, memakai package `testing` saja.
- Untuk perilaku yang sudah benar, tulis test yang lulus.
- Untuk tiap bug, tulis test yang menggambarkan perilaku yang seharusnya.
  Test ini memang harus gagal sekarang.
- Jangan ubah `main.go`.
```

```bash
docker compose run --rm app go test ./kasir-buruk -v
```

Catat test mana yang gagal. Test yang gagal itulah bukti bahwa bug-nya nyata.

## Langkah D: perbaiki bertahap

```
Refactor kode ini ke folder baru `kasir-rapi/` dengan batasan:
- Go 1.27, standard library saja, module `praktikum`. Folder `kasir-buruk/` jangan diubah.
- Field unexported, dan struct dibuat lewat fungsi `New...`.
- Metode pembayaran memakai interface, tanpa `if` atau `switch` pada nama metode.
- Kegagalan dikembalikan sebagai `error`, bukan dicetak.
- Stok dan kas hanya berubah kalau transaksi berhasil.
- Pindahkan test dari langkah C ke folder baru dan sesuaikan. Semuanya harus lulus.
- Program tetap bisa dijalankan dengan `go run ./kasir-rapi`.
Kerjakan dalam langkah kecil dan jelaskan tiap langkah.
```

```bash
docker compose run --rm app go test ./kasir-rapi -v
```

```bash
docker compose run --rm app go vet ./kasir-rapi
```

## Langkah E: demo 5 menit

Tunjukkan tiga hal:

1. Satu bug: test yang gagal di `kasir-buruk` dan lulus di `kasir-rapi`.
2. Satu masalah yang Anda temukan sendiri sebelum bertanya ke AI.
3. Satu saran AI yang Anda tolak atau ubah, beserta alasannya.

Setelah itu dosen menunjuk satu baris di `kasir-rapi/` dan Anda menjelaskannya.

## Pertanyaan yang harus bisa Anda jawab

- Masalah mana yang paling berbahaya, dan kenapa?
- Test mana yang membuktikan bug itu ada?
- Konsep dari pertemuan 1, 2, dan 3 mana saja yang Anda pakai untuk memperbaikinya?
- Apa arti baris yang ditunjuk dosen, dan apa akibatnya kalau baris itu dihapus?

## Yang dikumpulkan

- Daftar masalah: temuan Anda sendiri dan temuan AI, dipisahkan.
- Folder `kasir-rapi/` beserta test yang semuanya lulus.
- Output test dari langkah C yang menunjukkan test gagal.
- Semua prompt yang Anda pakai.
