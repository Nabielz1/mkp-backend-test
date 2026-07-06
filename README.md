# Rifqi Nabil Akbar - Backend Engineer Test

## A. Penjelasan Sistem (System Design)
Sistem dirancang untuk berjalan otomatis tanpa admin manual:

**Pemilihan Kursi Tanpa Rebutan:** Untuk mencegah sistem lemot saat diserbu ribuan orang, sistem menggunakan pelabelan versi otomatis. Jika dua orang mengeklik kursi yang sama bersamaan, sistem hanya menerima klik yang masuk pertama (meski beda 1 milidetik). Orang kedua otomatis ditolak dengan pesan bahwa kursi sudah diambil, sehingga aplikasi tidak macet dan tetap sangat ringan.
**Penguncian & Restok Otomatis:** Kursi yang sudah dipilih akan dikunci khusus untuk pengguna selama 15 menit agar bisa membayar dengan tenang. Jika batas waktu habis dan belum dibayar, sistem patroli otomatis akan langsung membatalkan pesanan dan melepaskan kembali kursi tersebut ke aplikasi agar bisa dibeli pengguna lain.
**Refund Otomatis dari Bioskop:** Jika bioskop membatalkan jadwal tayang (misalnya karena proyektor rusak), sistem akan otomatis melacak seluruh pembeli, mengirim notifikasi permohonan maaf, dan mentransfer balik uang 100% ke bank/e-wallet yang digunakan saat membeli. Jika proses transfer ini gagal karena jaringan bank sedang gangguan, sistem otomatis memasukkan data ke antrean cadangan (*Queue*) dan akan terus mencoba mengirim ulang secara berkala sampai uang dipastikan sukses kembali ke saldo pengguna.

## B. Skema Database
Seluruh rancangan tabel, relasi antar tabel (Foreign Key), dan data awal (dummy) telah disiapkan. 
* Database menggunakan **PostgreSQL**.
* Script DDL lengkap berada di dalam file: `migrations/0001_init_schema.sql`.

## C. Cara Menjalankan Aplikasi

1. **Install Dependencies**
   ```bash
   go mod download

2. **Setup Database**
   goose -dir migrations down
   goose -dir migrations up

3. **Jalankan Server**
   go run ./cmd/app