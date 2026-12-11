# Praktikum OOP dengan Go

Starter untuk praktikum OOP. Semua kode dijalankan di dalam Docker, jadi hasilnya sama di semua laptop dan Go tidak perlu dipasang. Editor bebas: VS Code, Antigravity, atau yang lain.

## Persiapan (lakukan sebelum kelas)

1. Pasang Docker Desktop, lalu buka aplikasinya sampai statusnya berjalan. Di Windows, aktifkan WSL2 saat diminta.
2. Cek Docker:

   ```bash
   docker run --rm hello-world
   ```

3. Unduh folder ini: di halaman GitHub, klik **Code** lalu **Download ZIP**, kemudian ekstrak. Kalau terbiasa dengan git, boleh memakai `git clone`.
4. Buka terminal di folder hasil ekstrak, lalu jalankan:

   ```bash
   docker compose run --rm app go run .
   ```

   Hasilnya harus `Docker dan Go siap.`

Saat pertama kali dijalankan, Docker mengunduh image Go. Lakukan di rumah supaya tidak bergantung pada Wi-Fi kelas.

## Perintah sehari-hari

| Tujuan | Perintah |
|---|---|
| Menjalankan program | `docker compose run --rm app go run .` |
| Menjalankan test | `docker compose run --rm app go test ./...` |
| Memeriksa kode | `docker compose run --rm app go vet ./...` |
| Merapikan format | `docker compose run --rm app go fmt ./...` |

## Yang perlu diingat

- Nama module di `go.mod` adalah `praktikum`. Jangan diubah. Package di folder `kantin/` diimpor sebagai `praktikum/kantin`.
- Hanya pakai standard library, tidak perlu memasang paket tambahan.
- Kalau AI memberi perintah `go ...`, jalankan dengan awalan `docker compose run --rm app`.

## Materi

- [Pertemuan 1: struct, method, dan enkapsulasi](pertemuan-1.md)
- [Pertemuan 2: komposisi dan embedding](pertemuan-2.md)
- [Pertemuan 3: interface, polimorfisme, dan unit test](pertemuan-3.md)
- [Pertemuan 4: review, refactoring, dan demo](pertemuan-4.md)
