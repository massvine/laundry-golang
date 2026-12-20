# Sistem Laundry Sederhana (CLI)

Repositori ini berisi implementasi program **Sistem Laundry Sederhana** berbasis *Command Line Interface* (CLI) menggunakan bahasa pemrograman **Go (Golang)**. Program ini disusun untuk memenuhi **Tugas Besar Mata Kuliah Berpikir Komputasional & Pengenalan Pemrograman (BKPP)**.

## Deskripsi Program

Program ini dirancang untuk membantu pencatatan transaksi laundry secara sederhana tanpa menggunakan struktur data kompleks (seperti *array*, *slice*, *struct*, atau *map*) maupun fungsi tambahan. Sesuai dengan batasan tugas besar, seluruh logika program dibangun hanya dengan mengandalkan struktur kontrol dasar:
- **Percabangan (`if`, `else if`, `else`)** untuk pemilihan menu, pemilihan layanan, dan validasi input.
- **Perulangan (`for` & `for` sebagai *while*)** untuk menjaga program tetap berjalan hingga pengguna keluar, memvalidasi ulang input yang salah, serta memproses banyak pesanan sekaligus.

---

## Fitur Utama

1. **Tambah Pesanan (`1`)**
   - Mendukung input banyak pesanan sekaligus dalam satu sesi.
   - Validasi input secara otomatis:
     - Jumlah pesanan harus lebih dari `0`.
     - Nama pelanggan tidak boleh kosong.
     - Pilihan layanan harus berada di rentang `1`–`3`.
     - Berat cucian harus lebih dari `0` kg.
   - Perhitungan total harga otomatis berdasarkan layanan dan berat cucian.
2. **Lihat Semua Histori Pesanan (`2`)**
   - Menampilkan seluruh riwayat pesanan pelanggan beserta jenis layanan yang dipilih.
   - Memberikan pemberitahuan jika belum ada pesanan yang masuk.
3. **Rekap Pendapatan (`3`)**
   - Menampilkan total jumlah pesanan yang telah tercatat.
   - Menampilkan akumulasi seluruh pendapatan (dalam Rupiah).
4. **Keluar (`0`)**
   - Menghentikan perulangan utama dan mengakhiri program.

---

## Daftar Layanan & Tarif

| Kode | Jenis Layanan | Harga per kg |
| :---: | :--- | :---: |
| `1` | Cuci Komplit | Rp8.000 / kg |
| `2` | Cuci Lipat | Rp6.000 / kg |
| `3` | Setrika Saja | Rp5.000 / kg |

---

## Konsep BKPP yang Diterapkan

- **Perulangan *While* dengan `for`**  
  Di bahasa Go tidak terdapat *keyword* `while`. Sebagai gantinya, program ini memanfaatkan `for kondisi` (seperti `for menu != "0"` dan `for !valid`) untuk meniru perilaku *while loop*.
- **Perulangan Terhitung (*Counted Loop*)**  
  Menggunakan `for i := 1; i <= banyak; i++` untuk mengulang proses input sesuai jumlah pesanan yang diinginkan pengguna.
- **Percabangan Bersarang (*Nested If*)**  
  Digunakan untuk memproses pilihan menu utama serta melakukan validasi data pada setiap langkah input.
- **Akumulasi String & Numerik**  
  - Variabel `historiPesanan` (string) menyimpan catatan pesanan dengan penggabungan string (*string concatenation*).
  - Variabel `jumlahPesanan` dan `totalSemua` mengakumulasi total transaksi dan pendapatan.

---

## Cara Menjalankan Program

### Prasyarat
- Pastikan **Go** sudah terinstal di komputer Anda. Anda dapat mengeceknya dengan perintah:
  ```bash
  go version
  ```

### Langkah-langkah
1. Pastikan Anda berada di direktori tempat file `finish.go` disimpan.
2. Jalankan program menggunakan perintah:
   ```bash
   go run finish.go
   ```
3. Atau kompilasi terlebih dahulu menjadi *executable*:
   ```bash
   go build finish.go
   ./finish
   ```

---

## Catatan Penggunaan

- Karena program menggunakan `fmt.Scanln(&nama)` untuk membaca input nama pelanggan, pastikan menuliskan nama **tanpa spasi** (contoh: `Budi` atau `Budi_Santoso`) agar input tidak terpotong atau memicu lompatan input berikutnya.

---

## Identitas Penyusun

   ```bash
   - Nama: Rafan Aydin Ro’si
   - NIM: 103032600179
   - Kelas: BS1IT-50-REG-01
   - Mata Kuliah: Berpikir Komputasional & Pengenalan Pemrograman (BKPP)
   ```

   ```bash
   - Nama: Muhammad Davin Zaidan
   - NIM: 103032600185
   - Kelas: BS1IT-50-REG-01
   - Mata Kuliah: Berpikir Komputasional & Pengenalan Pemrograman (BKPP)
   ```

