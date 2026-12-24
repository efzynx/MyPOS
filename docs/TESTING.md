# Strategi dan Jenis Testing MyPOS

## 1. Tujuan

Dokumen ini menentukan cara membuktikan MyPOS benar, aman, dan siap dirilis. Fokus utama bukan jumlah test, tetapi risiko bisnis: transaksi ganda, stok salah, HPP salah, kas tidak cocok, jurnal tidak seimbang, laporan tidak rekonsiliasi, dan data antarwebsite bocor.

Stack yang diuji:

- Backend Go dan PostgreSQL, dengan komponen usulan `chi` atau standard library Go, `pgx`, `sqlc`, `goose`, dan OpenAPI.
- Frontend web Next.js dan TypeScript.
- Mobile Android Kotlin dan Jetpack Compose.
- API-first, multi-website white-label, satu brand aktif per website, isolasi data per `website_id`.
- Peran owner, admin gudang, dan kasir.

Dokumen terkait: [README.md](../README.md), [PRD.md](PRD.md), [ROADMAP.md](ROADMAP.md), dan [ARCHITECTURE.md](ARCHITECTURE.md).

## 2. Prinsip testing

1. Aturan bisnis inti diuji paling kuat di backend Go.
2. Web dan mobile diuji sebagai klien API, bukan sumber kebenaran angka.
3. Setiap peristiwa finansial dan stok memiliki test rekonsiliasi.
4. Test isolasi tenant wajib untuk modul yang menyimpan data operasional.
5. Pengiriman ulang request harus aman dan idempoten.
6. Test otomatis tidak menggantikan uji perangkat nyata untuk printer, scanner, laci kas, dan tablet.
7. Data uji harus mewakili produk jadi, produk olahan, bahan baku, resep, pembelian, penjualan, retur, waste, opname, piutang, hutang, dan jurnal.
8. Placeholder atau dummy bisnis hanya menjadi data uji template dan tidak boleh dianggap expected result final client.
9. Kegagalan test kritis menghentikan rilis.
10. Bug produksi yang lolos harus menghasilkan test regresi.

## 3. Jenis testing per layer

### 3.1 Unit test backend Go

Menguji fungsi dan domain tanpa database atau jaringan.

Cakupan:

- Perhitungan subtotal, diskon, pajak, total, dan kembalian.
- Konversi satuan.
- HPP produk jadi dan resep.
- Margin nominal dan persen.
- Pembulatan uang dan jumlah stok.
- Validasi status transaksi, pembelian, shift, produksi, dan opname.
- Pembentukan baris jurnal debit dan kredit.
- Kebijakan stok negatif.
- Aturan retur, pembatalan, waste, dan penyesuaian.
- Validasi brand config dan kontras dasar bila dihitung backend.

Kriteria:

- Cepat, deterministik, dan tidak bergantung waktu atau urutan test.
- Menggunakan contoh angka dummy dari fase 0, lalu menggantinya dengan contoh client saat onboarding.
- Kasus batas mencakup nol, jumlah desimal, diskon penuh, harga berubah, dan resep tanpa bahan.

### 3.2 Integration test backend dan PostgreSQL

Menguji handler, service, query `sqlc`, transaksi `pgx`, constraint, dan migrasi terhadap PostgreSQL uji.

Cakupan:

- Pembuatan website, brand, pengguna, membership, dan peran.
- CRUD master data dengan `website_id`.
- Pembelian dan penerimaan menambah stok dan hutang atau mengurangi kas.
- Penjualan mengurangi stok dan mencatat pendapatan, HPP, kas atau piutang, jurnal, shift, dan laporan.
- Retur dan pembatalan membuat dokumen pembalik.
- Produksi mengurangi bahan dan menambah produk secara atomik.
- Opname membuat penyesuaian dan jurnal.
- Pembayaran piutang dan hutang sebagian.
- Penutupan periode menolak perubahan transaksi lama.
- Kegagalan di tengah transaksi melakukan rollback penuh.
- Dua checkout bersamaan tidak membuat stok atau nomor dokumen rusak.

Database uji harus terpisah dari database development dan produksi. Setiap test harus membersihkan atau mengisolasi datanya.

### 3.3 Contract test dan OpenAPI

Menguji bahwa implementasi backend, klien Next.js, dan klien Kotlin Compose mengikuti kontrak yang sama.

Cakupan:

- Path, method, status code, header, dan format error.
- Skema request dan response.
- Field wajib, nullable, enum, format tanggal, uang, dan jumlah desimal.
- Pagination, filter, sorting, dan batas ukuran halaman.
- Autentikasi dan otorisasi per endpoint.
- Idempotency key dan perilaku pengiriman ulang.
- Versi API dan kompatibilitas klien lama.
- Contoh response untuk keadaan kosong, validasi gagal, tidak berizin, konflik, dan server error.

Perubahan OpenAPI yang mematahkan klien harus gagal di CI kecuali disertai versi API atau rencana transisi.

### 3.4 API test

Menguji endpoint melalui HTTP terhadap backend dan PostgreSQL uji.

Cakupan:

- Login, refresh sesi, logout, dan pencabutan sesi.
- Pemilihan website aktif.
- CRUD dan pencarian master data.
- Checkout, pembayaran, riwayat, retur, dan shift.
- Pembelian, stok, mutasi, resep, produksi, waste, dan opname.
- Dashboard dan laporan.
- Brand dan website.
- Sinkronisasi offline.
- Rate limit, timeout, payload terlalu besar, dan input berbahaya.

API test memeriksa status, body, perubahan database, audit log, dan tidak adanya kebocoran data website lain.

### 3.5 Database dan migration test

Cakupan:

- Migrasi `goose` dari database kosong sampai versi terbaru.
- Migrasi naik dari versi rilis sebelumnya dengan data contoh.
- Constraint unik per website, foreign key, check constraint, dan indeks.
- Query `sqlc` ter-generate dan sesuai skema.
- Transaksi, locking, deadlock, dan rollback.
- Backup dan pemulihan database uji.
- Data lama tetap dapat dibaca setelah migrasi.
- Migrasi yang merusak data ditolak atau memiliki prosedur pemulihan.

Migrasi produksi tidak boleh hanya diuji pada database kosong.

### 3.6 Unit dan component test web Next.js

Menguji komponen dan logika tampilan TypeScript.

Cakupan:

- Form produk, bahan baku, supplier, pembelian, resep, dan brand.
- Validasi field dan pesan error dari API.
- Keranjang POS dan pratinjau total.
- Format mata uang, tanggal, jumlah, dan satuan.
- Penerapan brand config.
- Keadaan loading, kosong, error, offline, dan tidak berizin.
- Menu berdasarkan peran, tanpa mengandalkan menu sebagai keamanan.
- Tabel responsif dan dialog yang dapat diakses keyboard.

### 3.7 E2E web dengan Playwright

Menguji alur pengguna nyata melalui browser, Next.js, API Go, dan PostgreSQL uji.

Alur wajib:

1. Owner membuat website dan brand, lalu identitas berubah di login, navigasi, dashboard, dan struk.
2. Owner membuat admin gudang dan kasir.
3. Admin gudang membuat kategori, satuan, supplier, produk, dan bahan baku.
4. Admin gudang mencatat pembelian dan penerimaan, lalu stok bertambah.
5. Kasir membuka shift, menjual, menerima pembayaran, dan melihat struk.
6. Owner melihat dashboard dan laporan penjualan yang cocok.
7. Retur atau pembatalan mengubah stok, kas, dan laporan melalui dokumen pembalik.
8. Pengguna website A tidak dapat membuka data website B.
9. Sesi kedaluwarsa dan error API ditampilkan dengan benar.
10. Alur utama berjalan pada viewport ponsel, tablet, dan desktop.

Playwright tidak boleh memakai data produksi.

### 3.8 Unit dan UI test Android Kotlin Compose

Menguji ViewModel, repository, pemetaan API, database lokal, dan composable.

Cakupan:

- Login, pemilihan website, dan penanganan token kedaluwarsa.
- Katalog POS, pencarian, keranjang, pembayaran, dan struk.
- Shift, riwayat, stok, pembelian, produksi, waste, dan opname sesuai fase.
- Brand aktif pada login, navigasi, POS, dan struk.
- Keadaan loading, kosong, error, offline, antrean, dan konflik.
- Layout ponsel dan tablet, portrait dan landscape.
- Aksesibilitas Compose, label, fokus, dan target sentuh.

### 3.9 Instrumented test Android

Menguji aplikasi pada emulator dan perangkat nyata.

Cakupan:

- Instalasi, upgrade, dan migrasi database lokal.
- Login dan penyimpanan token aman.
- POS pada tablet target.
- Aplikasi ditutup dan dibuka kembali saat keranjang atau antrean belum selesai.
- Jaringan putus dan kembali.
- Sinkronisasi latar belakang.
- Scanner, printer, dan laci kas pada perangkat nyata.
- Performa katalog dan pencarian pada perangkat kelas target.

Emulator tidak cukup untuk menyatakan hardware kompatibel.

### 3.10 Offline dan sinkronisasi test

Cakupan:

- Transaksi dibuat offline lalu tersinkronisasi sekali.
- Retry setelah timeout tidak membuat transaksi ganda.
- Aplikasi ditutup, perangkat restart, dan antrean tetap ada.
- Token kedaluwarsa saat antrean belum terkirim.
- Harga atau stok berubah sebelum sinkronisasi.
- Dua perangkat menjual item terakhir secara bersamaan.
- Antrean website A tidak terkirim sebagai website B.
- Antrean kasir A tidak tercampur dengan kasir B.
- Konflik tampil dengan alasan dan pilihan penyelesaian.
- Owner dapat melihat operasi yang belum diakui backend.

### 3.11 Tenant isolation dan security test

Cakupan:

- Setiap endpoint memeriksa membership dan peran.
- ID data website lain menghasilkan penolakan yang tidak membocorkan keberadaan data sensitif.
- Pencarian, ekspor, dashboard, laporan, cache, dan antrean offline tidak mencampur website.
- Kasir tidak dapat mengubah stok, harga, HPP, jurnal, pengguna, atau brand.
- Admin gudang tidak dapat mengakses laporan keuangan sensitif di luar haknya.
- Login dilindungi rate limit dan pesan error tidak membocorkan akun.
- Token refresh dapat dicabut.
- Input berbahaya, SQL injection, XSS, dan payload berlebihan ditolak.
- Rahasia tidak muncul di log, response, frontend, atau aplikasi mobile.
- Audit log mencatat tindakan sensitif tanpa menyimpan kata sandi atau token.

### 3.12 Performance dan load test

Menguji backend, database, web, dan Android pada beban yang disepakati.

Skenario:

- Banyak kasir checkout bersamaan.
- Pencarian katalog besar.
- Laporan penjualan periode panjang.
- Dashboard owner saat data transaksi besar.
- Sinkronisasi banyak operasi offline.
- Pembelian dan mutasi stok dalam jumlah besar.
- Ekspor laporan.

Yang diukur:

- Waktu respons API.
- Waktu checkout dari tindakan kasir sampai konfirmasi.
- Penggunaan CPU dan RAM backend serta PostgreSQL.
- Query lambat dan indeks yang hilang.
- Waktu render katalog dan laporan.
- Tingkat error dan timeout.

Target angka ditetapkan setelah profil usaha dan VPS target client ditentukan.

### 3.13 Accessibility dan responsive test

Web:

- Navigasi keyboard dan fokus terlihat.
- Label form dan pesan error terhubung ke field.
- Kontras brand dan teks cukup.
- Tabel dapat dibaca pada ponsel tanpa kehilangan tindakan penting.
- Dialog, drawer, dan menu dapat ditutup dengan keyboard.
- Tidak hanya mengandalkan warna untuk status.

Android:

- TalkBack label untuk tindakan penting.
- Target sentuh memadai.
- Teks dapat membesar tanpa memotong total atau tombol utama.
- Layout tablet dan ponsel tidak tumpang tindih.
- Mode landscape POS tetap dapat dipakai.

### 3.14 Hardware test

Perangkat yang harus diuji sesuai hasil fase 0:

- Printer Bluetooth.
- Printer USB.
- Printer jaringan.
- Scanner barcode kamera, Bluetooth, atau USB.
- Laci kas yang terhubung ke printer atau perangkat lain.
- Tablet Android target dan ponsel Android kecil.

Skenario:

- Cetak struk berhasil.
- Printer mati, kertas habis, koneksi putus, dan cetak ulang.
- Transaksi tetap tercatat walaupun cetak gagal.
- Barcode tidak dikenal, rusak, atau produk nonaktif.
- Laci kas hanya terbuka pada peristiwa yang diizinkan.
- Perangkat berganti tanpa mencampur website atau shift.

### 3.15 User acceptance test

UAT template dilakukan dengan data dummy; UAT client dilakukan setelah konfigurasi spesifik client diisi.

Materi UAT:

- Satu hari operasi contoh.
- Pembelian sampai stok tersedia.
- Penjualan tunai dan non-tunai.
- Retur dan pembatalan.
- Produksi, waste, dan opname bila masuk scope.
- Tutup shift dan rekonsiliasi kas.
- Laporan owner.
- Pembuatan website dan brand baru.

Hasil UAT dicatat sebagai diterima, diterima dengan catatan, atau ditolak. Catatan yang mengubah aturan bisnis harus kembali ke PRD dan roadmap.

### 3.16 Regression test

- Seluruh test kritis dijalankan pada setiap perubahan backend, web, mobile, migrasi, dan kontrak API.
- Bug yang ditemukan di UAT atau produksi wajib memiliki test regresi.
- Test yang tidak stabil harus diperbaiki atau dikeluarkan dari gate dengan alasan tertulis, bukan diabaikan diam-diam.
- Snapshot laporan dan jurnal dipakai untuk mendeteksi perubahan angka yang tidak disengaja.

## 4. Matriks modul dan jenis test

Keterangan: `W` wajib, `S` sesuai fase atau scope, `-` tidak utama.

| Modul | Unit | Integration/API | Contract | E2E web | Android | Offline | Tenant/security | Performance | UAT |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Login dan profil | W | W | W | W | W | S | W | S | W |
| Brand dan website | W | W | W | W | W | S | W | S | W |
| Pengguna dan pengaturan | W | W | W | W | S | - | W | S | W |
| Kategori dan satuan | W | W | W | W | S | S | W | S | S |
| Supplier | W | W | W | W | S | S | W | S | S |
| Produk dan bahan baku | W | W | W | W | W | S | W | W | W |
| Pembelian | W | W | W | W | W | S | W | W | W |
| Stok dan mutasi | W | W | W | W | W | W | W | W | W |
| Resep dan HPP | W | W | W | W | S | S | W | S | W |
| Produksi dan waste | W | W | W | W | W | W | W | S | W |
| POS dan pembayaran | W | W | W | W | W | W | W | W | W |
| Struk dan hardware | S | W | S | W | W | W | W | S | W |
| Riwayat, retur, pembatalan | W | W | W | W | W | W | W | S | W |
| Shift kasir | W | W | W | W | W | W | W | S | W |
| Dashboard gudang | S | W | W | W | W | S | W | W | W |
| Dashboard owner | S | W | W | W | W | S | W | W | W |
| Laporan penjualan | W | W | W | W | S | - | W | W | W |
| Laba rugi dan arus kas | W | W | W | W | S | - | W | W | W |
| Piutang dan hutang | W | W | W | W | S | S | W | S | W |
| Jurnal | W | W | W | W | S | - | W | W | W |
| Opname | W | W | W | W | W | W | W | S | W |
| Sinkronisasi offline | W | W | W | W | W | W | W | W | W |

## 5. Skenario kritis transaksi, stok, HPP, jurnal, dan laporan

### 5.1 Penjualan produk jadi tunai

Data awal:

- Stok produk: 10 pcs.
- Harga beli atau HPP: Rp8.000 per pcs.
- Harga jual: Rp12.000 per pcs.
- Kasir menjual 2 pcs tunai.

Hasil wajib:

- Total penjualan Rp24.000.
- Stok akhir 8 pcs.
- Mutasi stok keluar 2 pcs dengan nilai Rp16.000.
- Pendapatan Rp24.000.
- HPP Rp16.000.
- Laba kotor Rp8.000.
- Kas shift bertambah Rp24.000.
- Jurnal debit dan kredit seimbang.
- Laporan penjualan dan dashboard owner menampilkan angka yang sama.
- Pengiriman ulang request yang sama tidak mengubah hasil.

### 5.2 Penjualan produk olahan dengan resep

Data awal contoh, hanya untuk test dan bukan asumsi bisnis final:

- Satu unit produk memakai 20 gram bahan A dan 100 ml bahan B.
- Biaya bahan A Rp100 per gram.
- Biaya bahan B Rp30 per ml.
- Biaya tambahan yang diakui Rp1.000 per unit.
- Harga jual Rp12.000.

Hasil wajib:

- HPP per unit Rp6.000.
- Margin nominal Rp6.000.
- Margin persen 50 persen.
- Stok bahan atau produk berkurang sesuai model yang dikonfigurasi untuk client.
- Snapshot resep dan HPP tersimpan pada transaksi.
- Perubahan harga bahan setelah penjualan tidak mengubah HPP transaksi lama.

### 5.3 Pembelian kredit dan penerimaan

Data awal:

- Admin gudang membeli 100 pcs dengan harga Rp8.000 per pcs.
- Barang diterima penuh.
- Pembayaran memakai tempo supplier.

Hasil wajib:

- Stok bertambah 100 pcs.
- Nilai persediaan bertambah Rp800.000 sebelum biaya tambahan dan diskon.
- Hutang supplier bertambah sesuai total yang diakui.
- Jurnal persediaan dan hutang seimbang.
- Penerimaan ulang dengan idempotency key sama tidak menambah stok lagi.

### 5.4 Retur penjualan

Data awal:

- Transaksi penjualan 2 pcs sudah berhasil.
- Pelanggan mengembalikan 1 pcs layak jual dan menerima refund tunai.

Hasil wajib:

- Dokumen retur terhubung ke transaksi asli.
- Stok bertambah 1 pcs.
- Pendapatan berkurang Rp12.000.
- HPP berkurang Rp8.000.
- Kas berkurang Rp12.000.
- Jurnal pembalik seimbang.
- Laporan penjualan bersih dan dashboard berubah sesuai retur.
- Transaksi asli tetap ada.

### 5.5 Produksi dan waste

Skenario ini memakai alur produksi dummy untuk template dan menjadi expected result final client setelah dikonfigurasi.

Data awal contoh:

- Produksi memakai bahan senilai Rp100.000.
- Hasil layak jual 18 unit.
- Waste 2 unit setara.
- Biaya tambahan yang diakui Rp8.000.

Hasil yang harus dapat dijelaskan:

- Bahan berkurang sesuai konsumsi.
- Produk layak jual bertambah 18 unit.
- Waste tercatat sebagai mutasi dan dokumen sumber.
- HPP per unit mengikuti kebijakan waste yang disetujui.
- Jurnal produksi dan waste seimbang.
- Kegagalan di tengah produksi melakukan rollback.

### 5.6 Opname

Data awal:

- Stok sistem 50 pcs.
- Stok fisik 47 pcs.
- HPP Rp8.000 per pcs.

Hasil wajib:

- Selisih jumlah minus 3 pcs.
- Selisih nilai minus Rp24.000.
- Penyesuaian memerlukan alasan dan persetujuan sesuai kebijakan.
- Mutasi opname dan jurnal penyesuaian terhubung ke sesi opname.
- Stok akhir 47 pcs.

### 5.7 Piutang dan pembayaran sebagian

Skenario ini bergantung pada kebijakan piutang yang dikonfigurasi untuk client.

- Penjualan piutang Rp100.000 mencatat pendapatan, HPP, stok keluar, dan piutang.
- Pembayaran Rp40.000 mengurangi piutang menjadi Rp60.000.
- Pembayaran tidak dicatat sebagai pendapatan baru.
- Arus kas bertambah saat pembayaran diterima, bukan saat penjualan piutang.

### 5.8 Isolasi tenant

Data awal:

- Website A dan B memiliki produk dengan SKU sama.
- Owner A tidak memiliki akses ke website B.
- Kasir A mengetahui ID transaksi website B.

Hasil wajib:

- Produk A dan B tetap terpisah.
- Owner A tidak dapat membaca atau mengubah data B.
- Kasir A tidak dapat membuka transaksi B.
- Laporan, pencarian, ekspor, dan antrean offline tidak mencampur A dan B.

### 5.9 Offline dan retry

- Kasir membuat transaksi saat offline.
- Aplikasi mengirim transaksi, tetapi respons backend hilang.
- Aplikasi mengirim ulang dengan idempotency key sama.
- Backend mengembalikan transaksi asli.
- Stok, kas, HPP, jurnal, shift, dan laporan hanya berubah sekali.

## 6. Test data

Data uji minimal:

- Dua website dengan brand berbeda.
- Owner, admin gudang, dan kasir untuk setiap website.
- Kategori, satuan, dan konversi satuan.
- Supplier tunai dan supplier tempo.
- Produk jadi, produk olahan, dan bahan baku.
- Resep dengan beberapa bahan dan biaya tambahan.
- Stok awal, stok minimum, batch, dan kedaluwarsa bila masuk scope.
- Pembelian tunai, kredit, penerimaan sebagian, dan retur pembelian.
- Penjualan tunai, QRIS, transfer, debit, piutang, diskon, pajak, retur, dan pembatalan sesuai scope.
- Shift dengan modal awal, pengeluaran kecil, dan selisih kas.
- Produksi, waste, dan opname.
- Piutang, hutang, biaya operasional, jurnal, laba rugi, dan arus kas.
- Operasi offline, retry, dan konflik.

Data uji tidak boleh memakai kata sandi, token, atau data pelanggan produksi.

## 7. CI gates

### 7.1 Setiap pull request

Backend Go:

- Format dan static analysis.
- Unit test.
- Integration test dengan PostgreSQL uji.
- Migration test.
- Contract test OpenAPI.
- Pemeriksaan query `sqlc` ter-generate.
- Pemeriksaan rahasia dan dependensi rentan.

Web Next.js:

- Type check TypeScript.
- Lint.
- Unit dan component test.
- Build produksi.
- Playwright untuk alur kritis yang terdampak.
- Pemeriksaan aksesibilitas dasar pada halaman utama.

Mobile Kotlin Compose:

- Unit test.
- Compose UI test.
- Build debug dan release candidate.
- Lint dan static analysis Android.
- Instrumented test pada emulator untuk alur kritis.

Semua layer:

- Test isolasi tenant untuk perubahan data operasional.
- Test regresi untuk bug yang diperbaiki.
- Tidak ada test kritis yang dilewati tanpa alasan tertulis.

### 7.2 Sebelum rilis

- Seluruh CI pull request lulus.
- E2E web alur MVP lulus.
- Instrumented Android alur MVP lulus.
- Migration test dari versi sebelumnya lulus.
- Backup dan pemulihan database uji berhasil.
- Load test singkat untuk checkout dan laporan lulus terhadap target yang disepakati.
- UAT diterima atau catatan rilis disetujui.
- Hardware target diuji bila rilis menyentuh POS, struk, scanner, atau laci kas.
- Rencana rollback dan pemantauan siap.

## 8. Severity bug

| Severity | Definisi | Contoh | Keputusan rilis |
| --- | --- | --- | --- |
| S0 Kritis | Data hilang, uang atau stok salah besar, kebocoran tenant, transaksi ganda, sistem tidak dapat dipakai | Checkout menggandakan jurnal, kasir melihat data website lain | Rilis diblokir |
| S1 Tinggi | Alur utama gagal atau angka laporan salah, tetapi ada jalan sementara terbatas | Retur tidak mengembalikan stok, shift tidak dapat ditutup | Rilis diblokir kecuali risiko diterima tertulis |
| S2 Sedang | Fungsi pendukung terganggu atau tampilan menyesatkan tanpa merusak data | Filter laporan salah, brand tidak berubah di satu halaman | Dapat dirilis dengan rencana perbaikan |
| S3 Rendah | Masalah kosmetik atau kenyamanan kecil | Jarak antarmuka tidak rapi, teks kurang jelas | Tidak memblokir rilis |

Bug keamanan dan kebocoran tenant minimal S1, dan S0 bila data operasional atau finansial dapat diakses pihak yang tidak berhak.

## 9. Release checklist

- Scope rilis dan perubahan API dicatat.
- Migrasi database diuji dari versi sebelumnya.
- Backup terbaru tersedia dan pemulihan pernah diuji.
- CI gates lulus.
- E2E web dan Android alur kritis lulus.
- Test tenant isolation lulus.
- UAT selesai.
- Hardware target diuji bila relevan.
- Log, metrik, health check, dan peringatan aktif.
- Prosedur rollback siap.
- Catatan rilis menjelaskan perubahan perilaku dan asumsi yang berubah.
- Data uji dan akun demo tidak masuk produksi.
- Rahasia produksi tidak ada di repo atau artefak build.

## 10. Placeholder testing per client

- Alur bahan baku, resep, produksi, sisa, dan waste.
- Metode costing.
- Kebijakan stok negatif.
- Retur, refund, pembatalan, dan tukar barang.
- Metode pembayaran, piutang, tempo supplier, dan pembayaran sebagian.
- Printer, scanner, dan laci kas target.
- Kebutuhan offline penuh dan durasi offline.
- Domain per website.
- Model bisnis client.
- Target performa dan ukuran data.
- Bagan akun dan penutupan periode.

Skenario yang bergantung pada placeholder tersebut memakai data dummy untuk pengujian template dan dikonfigurasi ulang untuk client tertentu.

## Session notes

### 2026-12-24

- Testing must cover English and Indonesian language-key parity, language switching, localized validation and error messages, and date, number, currency, and time-zone formatting.
- No application code or automated application tests exist yet. Current verification is limited to document links, repository file presence, and GitHub commit read-back.
- The first implementation phase must add backend, web, mobile, contract, tenant-isolation, synchronization, and localization test foundations before feature work is called complete.
