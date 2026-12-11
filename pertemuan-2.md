# Pertemuan 2: komposisi dan embedding

Go tidak punya inheritance: tidak ada `extends` dan tidak ada class induk. Penggantinya adalah komposisi, yaitu sebuah struct berisi struct lain, lewat embedding atau lewat field biasa. Hari ini Anda membuktikan sendiri bahwa embedding bukan inheritance.

Lanjutan kasus: kantin sekarang membedakan makanan (punya level pedas) dan minuman (punya ukuran). Keduanya tetap punya nama, harga, dan stok.

## Langkah A: bandingkan dua desain, tanpa kode

```
Saya mahasiswa yang sedang belajar OOP memakai Go. Jangan tulis kode dulu.

Di Java saya akan menulis `class Makanan extends Menu` dan `class Minuman extends Menu`.
Go tidak punya inheritance. Jelaskan dua cara menyusun desain ini di Go:
1. struct embedding
2. field biasa (komposisi eksplisit)

Untuk tiap cara, jelaskan: bagaimana method milik Menu dipanggil dari luar,
apa kelebihannya, dan apa risikonya. Lalu jelaskan satu hal yang bisa dilakukan
inheritance di Java tetapi tidak bisa dilakukan embedding di Go.
```

## Langkah B: minta kode dengan embedding

```
Lanjutkan kode saya di bawah ini memakai struct embedding, dengan batasan:
- Jangan ubah perilaku yang sudah ada. Tetap Go 1.27, standard library saja, module `praktikum`.
- Di package `kantin`, `Menu` punya method `Label() string` yang mengembalikan nama menu,
  dan method `Info() string` yang memanggil `Label()` lalu menambahkan harga.
- Tambahkan `Makanan` (level pedas 0 sampai 5) dan `Minuman` (ukuran kecil, sedang, atau besar).
  Keduanya meng-embed `Menu` dan dibuat lewat fungsi `New...` yang menolak data tidak valid.
- `Makanan` punya method `Label()` sendiri yang menambahkan level pedas di belakang nama.
- `main.go` mencetak hasil `Label()` dan `Info()` untuk satu makanan dan satu minuman.

[tempel isi folder kantin/ dan main.go Anda di sini]
```

Simpan kodenya, lalu jangan dijalankan dulu. Kerjakan langkah C nomor 1 lebih dahulu.

## Langkah C: buktikan embedding bukan inheritance (tanpa AI)

1. Tebak dulu, baru jalankan. Tulis tebakan Anda: saat `Info()` dipanggil pada sebuah makanan, apakah level pedasnya ikut tercetak? Jalankan programnya, lalu bandingkan dengan tebakan Anda.

   ```bash
   docker compose run --rm app go run .
   ```

2. Di `main.go`, tulis fungsi `func cetakStok(m *kantin.Menu)` yang mencetak stok, lalu kirim variabel makanan Anda ke fungsi itu. Kalau kode Anda memakai `kantin.Menu` tanpa bintang, sesuaikan tipe parameternya. Jalankan dan catat pesan error-nya.
3. Perbaiki pemanggilannya tanpa mengubah fungsi `cetakStok`. Petunjuk: struct yang di-embed bisa diakses lewat nama tipenya.

## Langkah D: bandingkan dengan field biasa

```
Ubah hanya `Minuman` supaya menyimpan Menu sebagai field biasa, bukan embedding.
Tunjukkan method apa saja yang sekarang harus ditulis ulang agar `main.go` tetap berjalan,
dan jelaskan kapan cara ini lebih baik daripada embedding.
```

Setelah kodenya berjalan, minta diagramnya:

```
Buat diagram class dalam format Mermaid dari kode akhir saya.
Bedakan hubungan embedding dan hubungan field biasa.
```

Periksa diagram itu terhadap kode: setiap struct, field, dan method harus cocok. Perbaiki sendiri kalau ada yang salah.

## Pertanyaan yang harus bisa Anda jawab

- Apa saja yang ikut "dipromosikan" saat sebuah struct di-embed?
- Kenapa `Info()` pada makanan tidak memakai `Label()` milik `Makanan`? Apa bedanya dengan override di Java?
- Kenapa makanan tidak bisa dikirim ke fungsi yang meminta `Menu`?
- Kapan Anda memilih field biasa daripada embedding?

## Yang dikumpulkan

- Kode yang berjalan dengan `docker compose run --rm app go run .`
- Catatan langkah C: tebakan Anda, hasil sebenarnya, pesan error nomor 2, dan perbaikan nomor 3.
- Diagram Mermaid yang sudah Anda periksa.
- Satu paragraf: desain mana yang Anda pilih untuk `Minuman`, dan kenapa.
- Semua prompt yang Anda pakai.
