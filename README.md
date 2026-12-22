# Praktikum OOP Go - Pertemuan 2

# Studi kasus: Sistem Pendaftaran dan Manajemen Seminar

Project ini dibuat dari awal dengan Go dan standard library. Desainnya memperagakan dua bentuk komposisi:

- `SeminarDaring` meng-embed `SesiSeminar` .

- `SeminarLuring` menyimpan `SesiSeminar` sebagai field biasa bernama `sesi` .

## 1. Struktur folder

```text
praktikum/
├── go.mod
├── compose.yaml
├── main.go
├── README.md
└── pendaftaran/
    ├── seminar.go
    └── seminar_test.go
```

## 2. Business rule
Method `SesiSeminar.Daftar(jumlah int) error` menjaga aturan:

Jumlah peserta yang didaftarkan harus lebih dari nol.

Jumlah peserta yang didaftarkan tidak boleh melebihi kuota tersedia.

Jika valid, kuota dikurangi sesuai jumlah pendaftaran.

Validasi data awal juga dilakukan oleh `NewSesiSeminar` , `NewSeminarDaring` , dan `NewSeminarLuring` .

## 3. Langkah A - Perbandingan desain
### A. Struct embedding

`SeminarDaring` memiliki deklarasi `SesiSeminar` tanpa nama field tambahan:

```go
type SeminarDaring struct {
    SesiSeminar
    jumlahModul int
}
```

Method yang diekspor milik `SesiSeminar`, seperti `Judul()`, `BiayaPendaftaran()`, `KuotaTersedia()`, `Label()`, `Info()`, dan `Daftar(jumlah int) error`, dipromosikan sehingga dapat dipanggil melalui `daring.Info()` atau `daring.Daftar(2)`. Embedded field `SesiSeminar` sendiri dapat diakses secara eksplisit dari luar package melalui `daring.SesiSeminar` (misalnya `&daring.SesiSeminar`), tetapi field-field internal di dalamnya (`judul, biayaPendaftaran, kuota`) tetap unexported sehingga enkapsulasi data `SesiSeminar` tetap terjaga dan dari luar package hanya method yang diekspor yang dapat dipanggil.

Kelebihan:

- Kode lebih ringkas karena method dari `SesiSeminar` dipromosikan.

- Cocok ketika tipe luar memang ingin mengekspos perilaku komponen yang disematkan.

Risiko:

- API tipe luar dapat menjadi lebih luas dari yang direncanakan.

- Nama method yang sama pada SeminarDaring akan men-shadow method yang dipromosikan.

- Embedding tidak menjadikan `SeminarDaring` sebagai subtype `SesiSeminar`.

### B. Field biasa (komposisi eksplisit)

`SeminarLuring` menyimpan `SesiSeminar` sebagai field bernama:

```go
type SeminarLuring struct {
    sesi           SesiSeminar
    kapasitasRuang int
}
```

Method dipanggil melalui field, misalnya `luring.sesi.Info()` dari dalam package. Dari luar package, field `sesi` tidak diekspor, sehingga pemanggil menggunakan method forwarding seperti `luring.Info()` yang meneruskan panggilan ke `l.sesi.Info()`.

Kelebihan:

- API `SeminarLuring` dapat dikendalikan secara eksplisit.

- Detail internal `SesiSeminar` disembunyikan.

- Tidak ada promosi method yang tidak disengaja.

Risiko:

- Perlu menulis forwarding method untuk setiap perilaku yang ingin tersedia dari luar.

### C. Perbedaan dengan inheritance Java
Embedding bukan inheritance dan tidak membentuk hubungan subtype. Di Java, objek subclass dapat diperlakukan sebagai instance superclass dan method override mendukung dynamic dispatch. Pada Go, `*SeminarDaring` tidak otomatis dapat diberikan ke parameter bertipe `*SesiSeminar`. Polimorfisme Go umumnya dibuat melalui interface yang dipenuhi secara implisit.

## 4. Langkah B - Implementasi
Implementasi akhir yang tersedia di workspace menerapkan kedua bentuk komposisi secara berdampingan:

- SesiSeminar memiliki field unexported (`judul`, `biayaPendaftaran`, `kuota`), getter (`Judul()`, `BiayaPendaftaran()`, `KuotaTersedia()`), method `Label()` dan `Info()`, serta `Daftar(jumlah int) error.`

- `SeminarDaring` meng-embed `SesiSeminar` dan mempunyai `Label()` sendiri yang menambahkan jumlah modul.

- `SeminarLuring` memakai field biasa unexported (`sesi SesiSeminar`) dan memiliki forwarding method `Label()`, `Info()`, `KuotaTersedia()`, serta `Daftar(jumlah int) error`.

- Constructor (`NewSesiSeminar, NewSeminarDaring, NewSeminarLuring`) menolak data yang tidak valid.

## 5. Langkah C - Eksperimen embedding bukan inheritance

Jalankan program:

```bash
docker compose run --rm app go run .
```

### C.1 Tebakan dan hasil
Tebakan saya: Tebakan awal tidak terdokumentasi.

- Hasil setelah dijalankan: `daring.Label()` menampilkan judul beserta jumlah modul, sedangkan `daring.Info()` tidak menampilkan jumlah modul (hanya menampilkan judul dasar dan biaya pendaftaran).

- Kesimpulan: `method Info()` yang dipromosikan tetap berjalan dengan receiver `*SesiSeminar`. Pemanggilan `s.Label()` di dalam method tersebut mengarah ke `SesiSeminar.Label()`, bukan ke `SeminarDaring.Label()`.

### C.2 Membuktikan tipe tidak otomatis menjadi subtype
Untuk membuktikan bahwa struct embedding tidak membentuk hubungan subtype, pada main.go dilakukan percobaan pemanggilan berikut:

```go
cetakKuota(daring)
```

Lalu jalankan:

```Bash
docker compose run --rm app go run .
```

Hasilnya, kompilasi gagal dengan pesan error aktual berikut:

```text
# praktikum
./main.go:35:11: cannot use daring (variable of type *pendaftaran.SeminarDaring) as *pendaftaran.SesiSeminar value in argument to cetakKuota
```
### Mengapa C.2 gagal?
Fungsi `cetakKuota` membutuhkan argumen bertipe `*pendaftaran.SesiSeminar`, sedangkan variabel `daring` (hasil dari `pendaftaran.NewSeminarDaring(...)`) bertipe `*pendaftaran.SeminarDaring`. Di Go, meng-embed `SesiSeminar` di dalam `SeminarDaring` bukan inheritance dan tidak menjadikan `SeminarDaring` sebagai subtype `SesiSeminar`. Keduanya tetap dua tipe yang berbeda, sehingga `*pendaftaran.SeminarDaring` tidak dapat dikirim langsung ke parameter `*pendaftaran.SesiSeminar`.

## C.3 Perbaikan dengan akses eksplisit
Setelah pesan error C.2 dicatat, pemanggilan di `main.go` diperbaiki dengan mengakses field embedded `SesiSeminar` secara eksplisit:

```go
cetakKuota(&daring.SesiSeminar)
```

### Mengapa C.3 berhasil?

Karena `SesiSeminar` di-embed sebagai field exported bertipe value di dalam `SeminarDaring`, ekspresi `daring.SesiSeminar` merujuk langsung ke struct `pendaftaran.SesiSeminar` yang berada di dalam daring. Mengambil alamatnya dengan &`daring.SesiSeminar` menghasilkan nilai bertipe `*pendaftaran.SesiSeminar`, tepat sesuai dengan tipe parameter fungsi `cetakKuota(s *pendaftaran.SesiSeminar)`. Dengan demikian, fungsi cetakKuota tidak perlu diubah.

Pada kode akhir di `main.go`, baris percobaan `cetakKuota(daring)` tetap disimpan sebagai komentar agar program dapat dikompilasi. Setelah perbaikan tersebut, program berhasil dijalankan kembali menggunakan Docker Compose:

```bash
docker compose run --rm app go run .
```

## 6. Langkah D - Field biasa pada SeminarLuring
Pada desain akhir di workspace, `SeminarLuring` menyimpan `SesiSeminar` sebagai field biasa unexported (`sesi SesiSeminar`), sehingga method dari `SesiSeminar` tidak dipromosikan. Dokumentasi ini tidak mengklaim bahwa `SeminarLuring` pernah dibuat dengan embedding lalu direfactor menjadi field biasa, karena tidak ada riwayat perubahan (seperti riwayat Git) yang membuktikan refactoring tersebut.

Agar pemanggilan dari `main.go` tetap dapat dilakukan, `SeminarLuring` menulis forwarding method secara eksplisit:

- `Label()`

- `Info()`

- `KuotaTersedia()`

- `Daftar(jumlah int) error`

Method `Judul()` dan `BiayaPendaftaran()` tidak diteruskan pada `SeminarLuring`, sedangkan `KapasitasRuang()`, adalah method milik `SeminarLuring` sendiri. Field biasa lebih tepat ketika tipe luar ingin membatasi API yang diekspos atau ketika komponen internal hanya menjadi detail implementasi.

## 7. Diagram Mermaid

```mermaid
classDiagram
  class SesiSeminar {
        -string judul
        -int64 biayaPendaftaran
        -int kuota
        +NewSesiSeminar(judul string, biayaPendaftaran int64, kuota int) (*SesiSeminar, error)
        +Judul() string
        +BiayaPendaftaran() int64
        +KuotaTersedia() int
        +Label() string
        +Info() string
        +Daftar(jumlah int) error
    }

    class SeminarDaring {
        +SesiSeminar
        -int jumlahModul
        +NewSeminarDaring(judul string, biayaPendaftaran int64, kuota int, jumlahModul int) (*SeminarDaring, error)
        +JumlahModul() int
        +Label() string
    }

    class SeminarLuring {
        -SesiSeminar sesi
        -int kapasitasRuang
        +NewSeminarLuring(judul string, biayaPendaftaran int64, kuota int, kapasitasRuang int) (*SeminarLuring, error)
        +KapasitasRuang() int
        +Label() string
        +Info() string
        +KuotaTersedia() int
        +Daftar(jumlah int) error
    }
    SeminarDaring *-- SesiSeminar : embedding (anonymous field, method promotion)
    SeminarLuring *-- SesiSeminar : komposisi biasa (named field unexported, forwarding eksplisit)
```

Catatan diagram:

- Pada `SeminarDaring`, `+SesiSeminar` adalah embedded (anonymous) field bertipe value `SesiSeminar` (bukan named field `SesiSeminar SesiSeminar`). Method exported milik `*SesiSeminar` dipromosikan ke `*SeminarDaring`, sedangkan `SeminarDaring.Label()` men-shadow `SesiSeminar.Label()`.

- Pada `SeminarLuring`, `-SesiSeminar` sesi adalah named field unexported biasa. Tidak ada promosi method, sehingga `SeminarLuring` menyediakan forwarding method eksplisit (`Label()`, `Info()`, `KuotaTersedia()`, dan `Daftar(jumlah int) error`). Method `Judul()` dan `BiayaPendaftaran()` tidak diteruskan pada `SeminarLuring`.

- `NewSesiSeminar`, `NewSeminarDaring`, dan `NewSeminarLuring` adalah fungsi constructor level-package di `package pendaftaran`, bukan method receiver pada struct.

- Sentinel error level-package `ErrKuotaTidakCukup` dan `ErrJumlahTidakValid` didefinisikan di `pendaftaran/seminar.go` dan digunakan oleh `SesiSeminar.Daftar(jumlah int) error`.

## 8. Paragraf pilihan desain
Pada project ini, `SeminarLuring` menggunakan field biasa untuk menyimpan `SesiSeminar` karena saya ingin mengendalikan method apa saja yang dapat diakses dari luar package. Dengan cara ini, detail `SesiSeminar` tetap tersembunyi dan `SeminarLuring` hanya menyediakan method yang memang diperlukan. Kekurangannya adalah saya harus menulis forwarding method secara eksplisit. Menurut saya, cara ini lebih sesuai ketika suatu struct hanya membutuhkan fungsi dari struct lain tanpa ingin mempromosikan seluruh method-nya.

Ringkasan pilihan desain akhir: Project ini menggunakan struct embedding pada `SeminarDaring` (`SesiSeminar`) untuk mempromosikan perilaku `SesiSeminar` secara ringkas sambil men-shadow `Label()` dan tetap menjaga enkapsulasi field unexported milik `SesiSeminar`, serta menggunakan komposisi field biasa pada SeminarLuring (`sesi SesiSeminar`) untuk membatasi API yang diekspos melalui forwarding method eksplisit tanpa promosi method otomatis.

## 9. Pertanyaan pemahaman
1. Apa yang dipromosikan saat embedding?
Field dan method dari tipe yang di-embed dapat dipromosikan ke method set dan selector tipe luar, mengikuti aturan visibility dan method set Go.

2. Mengapa `Info()` pada `SeminarDaring` tidak memakai `Label()` milik `SeminarDaring`?
Karena `Info()` yang dipromosikan memiliki receiver `*SesiSeminar`. Pemanggilan `s.Label()` terikat pada receiver tersebut. `SeminarDaring.Label()` men-shadow method yang dipromosikan, bukan override dengan dynamic dispatch seperti Java.

3. Mengapa `SeminarDaring` tidak bisa dikirim ke fungsi yang meminta `SesiSeminar`?
Karena embedding tidak membentuk hubungan subtype. `*SeminarDaring` dan `*SesiSeminar` adalah dua tipe pointer yang berbeda. Komponen embedded harus diakses secara eksplisit melalui `&daring.SesiSeminar`.

4. Kapan memilih field biasa?
Saat ingin membatasi API yang diekspos, menyembunyikan detail implementasi, atau meneruskan hanya perilaku tertentu melalui forwarding method.

## 10. Pengujian unit test
Pengujian unit test disimpan secara terpisah di `pendaftaran/seminar_test.go` menggunakan `package pendaftaran_test` dan standard library Go (`errors, testing`).

Jalankan pengujian dengan perintah:

```bash 
docker compose run --rm app go test -v ./...
``` 
Cakupan pengujian:

* Business rule pendaftaran (`TestDaftarBusinessRules`):
  - Pendaftaran jumlah 0 ditolak (`ErrJumlahTidakValid`) dan kuota tidak berubah.
  - Pendaftaran jumlah negatif ditolak (`ErrJumlahTidakValid`) dan kuota tidak berubah.
  - Pendaftaran melebihi kuota ditolak (`ErrKuotaTidakCukup`) dan kuota tidak berubah.
  - Pendaftaran dengan jumlah tersedia berhasil dan kuota berkurang (termasuk batas hingga kuota menjadi 0).
  - Kuota `SeminarDaring` (embedding) dan `SeminarLuring` (field biasa dengan forwarding) tidak berubah saat pendaftaran ditolak.

* Validasi constructor (`TestConstructorValidations`):

  - `NewSesiSeminar`: menolak judul kosong, judul hanya spasi, biaya 0, biaya negatif, dan kuota negatif; menerima data valid termasuk kuota 0.
  - `NewSeminarDaring`: menolak jumlah modul 0, jumlah modul negatif, dan meneruskan error judul kosong dari `NewSesiSeminar`; menerima data valid.
  - `NewSeminarLuring`: menolak kapasitas ruang 0, kapasitas ruang negatif, dan meneruskan error biaya tidak valid dari   `NewSesiSeminar`; menerima data valid.


* Hasil aktual: Seluruh test case pada `praktikum/pendaftaran` PASS (exit code `0`):

  - Eksekusi awal setelah `seminar_test.go` dibuat: `ok praktikum/pendaftaran 0.008s` (6 subtest `TestDaftarBusinessRules` dan 14 subtest `TestConstructorValidations` seluruhnya PASS).
  - Eksekusi ulang saat audit final: `ok praktikum/pendaftaran (cached)` (seluruh test tetap `PASS`).
  - Package `praktikum` (`main.go`) dilaporkan `? praktikum [no test files]`.

## 11. Prompt AI yang digunakan
Catatan transparansi: Empat entri pertama (`1Prompt Langkah A`, `Prompt Langkah B`, `Prompt Langkah D`, dan Prompt diagram) merupakan teks yang sudah tercantum sebelumnya di dokumen ini; workspace tidak memiliki riwayat eksternal untuk memverifikasi proses pengiriman awalnya. Prompt audit dan revisi dokumentasi di bagian bawah dicatat sesuai teks permintaan yang benar-benar digunakan selama sesi pengerjaan dokumentasi ini.

### Prompt Langkah A
Saya mahasiswa yang sedang belajar OOP memakai Go. Jangan tulis kode dulu.

Di Java saya akan menulis`class SeminarDaring extends SesiSeminar` dan `class SeminarLuring extends SesiSeminar`. Go tidak punya inheritance. Jelaskan dua cara menyusun desain ini di Go:

struct embedding

field biasa (komposisi eksplisit)

Untuk tiap cara, jelaskan bagaimana method milik SesiSeminar dipanggil dari luar, kelebihannya, dan risikonya. Lalu jelaskan satu hal yang bisa dilakukan inheritance di Java tetapi tidak bisa dilakukan embedding di Go.

### Prompt Langkah B
Buat implementasi Go untuk sistem pendaftaran dan manajemen seminar memakai module `praktikum` dan standard library saja. `SesiSeminar` memiliki judul, biaya pendaftaran, kuota, method `Label()string`, method `Info() string` yang memanggil `Label()`, serta method `Daftar(jumlah int) error` untuk menjaga business rule kuota. Tambahkan `SeminarDaring` yang meng-embed `SesiSeminar` dan memiliki jumlah modul, serta `SeminarLuring` yang menyimpan `SesiSeminar` sebagai field biasa dan memiliki kapasitas ruang. Buat constructor yang menolak data tidak valid. `SeminarDaring` memiliki method `Label()` sendiri yang menambahkan jumlah modul. `SeminarLuring` harus memiliki forwarding method yang diperlukan agar dapat digunakan dari `main.go`. Buat `main.go` yang mencetak `Label()` dan `Info()` untuk satu `SeminarDaring` dan satu `SeminarLuring`. Jangan mengklaim program sudah dijalankan jika belum diuji.

### Prompt Langkah D
Ubah hanya `SeminarLuring` supaya menyimpan `SesiSeminar` sebagai field biasa, bukan embedding. Tunjukkan method apa saja yang harus ditulis ulang agar `main.go` tetap berjalan, dan jelaskan kapan cara ini lebih baik daripada embedding.

Catatan: tidak ada riwayat Git atau bukti perubahan di workspace yang menunjukkan `SeminarLuring` pernah dibuat menggunakan embedding lalu direfactor menjadi field biasa. Pada kode akhir yang tersedia, `SeminarLuring` sudah menggunakan field biasa bernama sesi.

### Prompt diagram
Buat diagram class dalam format Mermaid dari kode akhir. Bedakan hubungan embedding dan hubungan field biasa. Pastikan setiap struct, field, dan method sesuai dengan kode.

### Prompt audit awal
Saya sedang mengerjakan tugas Praktikum OOP Go Pertemuan 2 dengan studi kasus Sistem Pendaftaran dan Manajemen Seminar.

Pelajari seluruh file dalam workspace ini, termasuk:
- main.go
- pendaftaran/seminar.go
- go.mod
- compose.yaml
- README.md

Lakukan audit berdasarkan instruksi Praktikum OOP Go Pertemuan 2.

Periksa:
1. Penerapan struct embedding pada SeminarDaring.
2. Penerapan komposisi field biasa pada SeminarLuring.
3. Method Label() dan Info().
4. Business rule pada method Daftar().
5. Validasi constructor.
6. Kesesuaian eksperimen Langkah C nomor 1, 2, dan 3.
7. Kesesuaian diagram Mermaid dengan kode.

Jangan mengubah, menambah, atau menghapus file apa pun.

Berikan laporan audit yang berisi:
- Bagian yang sudah benar.
- Bagian yang belum selesai.
- Kesalahan teknis jika ditemukan.
- Rekomendasi tindakan selanjutnya.

Jangan mengarang hasil pengujian. Saya ingin penjelasan berdasarkan kode yang benar-benar tersedia.


### Prompt pembaruan README (Langkah C dan diagram)
Lakukan pembaruan dokumentasi README.md berdasarkan hasil eksperimen aktual Praktikum OOP Go Pertemuan 2.

Perubahan yang harus dilakukan:

1. Lengkapi dokumentasi Langkah C.2 menggunakan pesan error aktual berikut:
cannot use daring (variable of type *pendaftaran.SeminarDaring) as *pendaftaran.SesiSeminar value in argument to cetakKuota

2. Tambahkan subbagian Langkah C.3 yang menjelaskan perbaikan menggunakan:
cetakKuota(&daring.SesiSeminar)

3. Dokumentasikan bahwa setelah perbaikan, program berhasil dijalankan kembali menggunakan Docker Compose.

4. Pada C.1, jangan mengarang tebakan awal. Nyatakan secara transparan bahwa tebakan awal tidak terdokumentasi, tetapi hasil pengujian menunjukkan Info() tidak menampilkan jumlah modul.

5. Perbaiki diagram Mermaid agar sesuai dengan struktur kode Go sebenarnya, termasuk perbedaan embedding dan field biasa.

6. Lengkapi tipe parameter dan return value pada diagram.

7. Pertahankan seluruh kode program dan prompt AI yang sudah ada.

8. Jangan mengubah file selain README.md.

Setelah selesai, tampilkan ringkasan perubahan dan pastikan dokumentasi konsisten dengan kode.

### Prompt revisi Langkah C.2 dan C.3
Periksa kembali bagian README.md, khususnya dokumentasi Langkah C.2 dan C.3.

Saya menemukan kesalahan pada contoh kode C.2.

Perbaiki dengan ketentuan:

1. C.2 harus menampilkan kode percobaan yang menghasilkan type error:
cetakKuota(daring)

2. Sertakan pesan error aktual:
cannot use daring (variable of type *pendaftaran.SeminarDaring) as *pendaftaran.SesiSeminar value in argument to cetakKuota

3. C.3 harus menampilkan kode perbaikan:
cetakKuota(&daring.SesiSeminar)

4. Jelaskan mengapa kode C.2 gagal dan C.3 berhasil.

5. Jangan mengubah main.go, seminar.go, atau file lainnya.

6. Periksa kembali urutan instruksi dan konsistensi dokumentasi.

Setelah selesai, tampilkan hasil revisinya untuk diperiksa.

### Prompt pemeriksaan akhir README
Lakukan pemeriksaan akhir terhadap README.md Praktikum OOP Go Pertemuan 2.

Fokus pemeriksaan:

1. Pastikan dokumentasi Langkah B dan D tidak memberikan kesan bahwa perubahan embedding ke field biasa sudah dilakukan apabila riwayat implementasinya tidak demikian.

2. Jelaskan bahwa desain akhir menggunakan embedding pada SeminarDaring dan field biasa pada SeminarLuring.

3. Pastikan perbedaan embedding dan field biasa dijelaskan dengan benar berdasarkan kode Go.

4. Periksa diagram Mermaid dan pastikan seluruh field, method, parameter, return type, serta relasi sesuai dengan seminar.go.

5. Periksa seluruh dokumentasi C.1, C.2, dan C.3 berdasarkan hasil eksperimen aktual.

6. Periksa apakah seluruh prompt AI yang digunakan sudah terdokumentasi.

Jangan mengubah main.go, seminar.go, go.mod, atau compose.yaml.

Jangan mengarang riwayat pengerjaan maupun hasil pengujian.

Berikan laporan temuan terlebih dahulu. Jangan melakukan perubahan sebelum saya menyetujuinya.

### Prompt penerapan perbaikan akhir README
Saya menyetujui seluruh usulan perbaikan README.md.

Gunakan ketentuan berikut:

1. Dokumentasikan bahwa desain akhir menggunakan embedding pada SeminarDaring dan field biasa pada SeminarLuring.
2. Jangan mengklaim SeminarLuring pernah mengalami refactoring dari embedding karena tidak ada bukti riwayat perubahan tersebut.
3. Perbaiki penjelasan akses daring.SesiSeminar dengan memperhatikan encapsulation dan unexported fields.
4. Seragamkan signature Daftar(jumlah int) error.
5. Tambahkan ringkasan pilihan desain pada bagian kesimpulan.
6. Lengkapi bagian Prompt AI yang digunakan dengan prompt audit dan revisi dokumentasi yang benar-benar digunakan selama pengerjaan.
7. Jangan mengarang prompt atau riwayat pengerjaan.
8. Pertahankan seluruh implementasi kode yang sudah ada.
9. Hanya ubah README.md.

Setelah selesai, tampilkan ringkasan perubahan dan lakukan pemeriksaan konsistensi terakhir terhadap seluruh README.md.

### Prompt perancangan unit test
Lakukan pengujian tambahan terhadap business rule pada project Praktikum OOP Go Pertemuan 2.

Fokus pada method Daftar() dan constructor.

Uji skenario berikut:

1. Pendaftaran dengan jumlah 0 harus ditolak.
2. Pendaftaran dengan jumlah negatif harus ditolak.
3. Pendaftaran melebihi kuota harus ditolak.
4. Pendaftaran dengan jumlah yang tersedia harus berhasil.
5. Kuota tidak boleh berubah ketika pendaftaran ditolak.
6. Constructor harus menolak judul kosong, biaya tidak valid, kuota negatif, jumlah modul tidak valid, dan kapasitas ruang tidak valid.

Ketentuan:
- Jangan mengubah main.go atau implementasi utama.
- Jika perlu, buat pengujian unit test pada file terpisah.
- Jangan mengarang hasil pengujian.
- Jalankan pengujian menggunakan Docker Compose.
- Laporkan hasil setiap skenario secara terpisah.
Tampilkan perubahan file sebelum melakukan perubahan apa pun.

### Prompt pembuatan dan eksekusi unit test
Saya menyetujui pembuatan file pendaftaran/seminar_test.go berdasarkan rancangan yang telah ditampilkan.

Silakan:
1. Buat file seminar_test.go sesuai rancangan.
2. Jangan mengubah main.go, seminar.go, go.mod, compose.yaml, maupun README.md.
3. Jalankan pengujian menggunakan:

docker compose run --rm app go test -v ./...

4. Laporkan hasil setiap test case.
5. Jika ada kegagalan, analisis penyebabnya terlebih dahulu. Jangan langsung mengubah implementasi utama.
6. Pastikan seluruh pengujian menggunakan standard library Go.

Setelah selesai, tampilkan daftar file yang berubah dan hasil pengujian aktual.

### Prompt audit final proyek
Lakukan audit final terhadap seluruh proyek Praktikum OOP Go Pertemuan 2.

Jangan mengubah file apa pun.

Periksa:

1. Struktur direktori dan kelengkapan file.
2. Konsistensi implementasi SesiSeminar, SeminarDaring, dan SeminarLuring.
3. Perbedaan embedding dan field biasa.
4. Implementasi business rule pada SesiSeminar.Daftar().
5. Kesesuaian unit test dengan implementasi.
6. Kesesuaian README.md dengan kode aktual.
7. Ketepatan diagram Mermaid terhadap struct, field, dan method.
8. Kelengkapan catatan langkah C.1, C.2, dan C.3.
9. Kelengkapan seluruh prompt yang digunakan selama pengerjaan.
10. Kesesuaian deliverables dengan instruksi tugas.

Jalankan kembali pengujian:

docker compose run --rm app go test -v ./...

Jangan mengubah kode atau dokumentasi. Jika ditemukan masalah, buat laporan berisi:
- Tingkat prioritas.
- File dan bagian yang bermasalah.
- Alasan ketidaksesuaian.
- Rekomendasi perbaikan.

Pisahkan masalah yang benar-benar ditemukan dari saran peningkatan opsional.

Catatan: eksperimen C.2 dan verifikasi jalannya program melalui Docker Compose sudah didokumentasikan. Sebelum dikumpulkan, pastikan repository GitHub sudah publik.#   P r a k t i k u m _ O O P _ P e r t e m u a n 2  
 #   N a z a _ S u h a i l a - P r a k t i k u m _ O O P _ P e r t 2  
 