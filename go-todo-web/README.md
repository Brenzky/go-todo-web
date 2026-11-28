# Go Task Manager

Aplikasi web daftar tugas sederhana menggunakan Golang standard library (`net/http`) dan HTML template. Bisa dibuka di Chrome melalui server lokal, lalu dipublikasikan online dengan GitHub + Render.

## Fitur
- Menambahkan tugas
- Menandai tugas selesai / belum selesai
- Menghapus tugas
- Tampilan responsif untuk desktop dan ponsel

> Catatan: data masih disimpan di memori. Jika server restart, daftar tugas akan kembali ke data awal. Ini cocok untuk latihan, belum untuk penggunaan produksi.

## Menjalankan di komputer
1. Install Go dari https://go.dev/dl/
2. Buka terminal di folder project.
3. Jalankan:
   ```bash
   go run .
   ```
4. Buka Chrome dan kunjungi http://localhost:8080

## Upload ke GitHub
1. Buat repository baru di GitHub, misalnya `go-todo-web`.
2. Di terminal pada folder project, jalankan:
   ```bash
   git init
   git add .
   git commit -m "Initial Go Task Manager"
   git branch -M main
   git remote add origin https://github.com/USERNAME/go-todo-web.git
   git push -u origin main
   ```
3. Ganti `USERNAME` dengan username GitHub kamu.

## Deploy agar bisa dibuka online
GitHub Pages hanya meng-host file statis (HTML/CSS/JavaScript), bukan menjalankan server Go. Karena aplikasi ini membutuhkan server Go, gunakan Render untuk menjalankannya:
1. Login ke https://render.com menggunakan GitHub.
2. Pilih **New** -> **Web Service**.
3. Hubungkan repository `go-todo-web`.
4. Render membaca konfigurasi dari `render.yaml`. Jika diminta, gunakan:
   - Build Command: `go build -o app .`
   - Start Command: `./app`
5. Klik **Deploy**. Setelah selesai, Render memberikan URL `https://....onrender.com`.
6. Buka URL tersebut di Chrome.

GitHub menyimpan source code; Render menjalankan aplikasi Go dan menyediakan URL publik. Paket gratis, jika tersedia pada akun/region, dapat memiliki batasan dan layanan bisa tidur saat tidak digunakan.
