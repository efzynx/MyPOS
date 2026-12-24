# Product Requirements Document MyPOS

## 1. Informasi dokumen

- Produk: MyPOS, template general white-label untuk POS, inventaris, dan akuntansi.
- Tanggal keputusan stack: 24 Desember 2026 WIB.
- Status: template perencanaan reusable untuk client; konfigurasi spesifik client berstatus placeholder, dummy, atau TBD.
- Stack terkunci: backend Go dan PostgreSQL, frontend web Next.js dan TypeScript, mobile Android Kotlin dan Jetpack Compose.
- Arsitektur: API-first, backend berdiri sendiri, frontend web dan mobile terpisah.
- Dokumen terkait: [README.md](../README.md), [ROADMAP.md](ROADMAP.md), [TESTING.md](TESTING.md), dan [ARCHITECTURE.md](ARCHITECTURE.md).

Dokumen ini adalah PRD template dan tidak menyatakan development aplikasi sudah dimulai. Detail spesifik client boleh kosong, dummy, atau TBD pada template; detail tersebut diisi saat template dipakai untuk client tertentu dan tidak menjadi blocker untuk menyiapkan core template.

## 2. Latar belakang

MyPOS dibuat sebagai template reusable agar pembuatan aplikasi POS, inventaris, dan akuntansi untuk client tidak dimulai dari nol. Template menyediakan core general, struktur modul, aturan dasar, dan titik konfigurasi per client, website, dan brand. Alur spesifik seperti bahan baku, resep, produksi, dan waste disediakan sebagai modul atau placeholder yang dapat diaktifkan dan disesuaikan.

MyPOS tidak dikunci pada satu toko atau satu bidang usaha. Produk dirancang sebagai satu core general yang dapat dipakai untuk banyak website atau toko, dengan satu konfigurasi brand aktif per website. Nama, logo atau inisial, warna aksen, domain, kontak, tagline, serta header dan footer struk dapat diganti tanpa membuat ulang aplikasi.

Masalah yang ingin diselesaikan adalah pencatatan yang terpisah antara kasir, stok, pembelian, HPP, kas, piutang, hutang, jurnal, dan laporan. Dalam sistem manual atau spreadsheet, satu penjualan sering dicatat beberapa kali dan mudah menghasilkan stok, kas, serta laba yang tidak cocok. MyPOS mencatat peristiwa bisnis sekali di backend, lalu menurunkan dampak stok, finansial, dan laporan dari peristiwa yang sama.

## 3. Tujuan produk

### 3.1 Tujuan utama

1. Mempercepat transaksi kasir di tablet Android, ponsel Android, dan web.
2. Menjaga stok produk jadi, produk olahan, dan bahan baku tetap dapat ditelusuri.
3. Menghitung HPP dan margin secara konsisten.
4. Menghubungkan penjualan, pembelian, produksi, retur, waste, opname, kas, piutang, hutang, dan jurnal.
5. Memberi owner laporan penjualan, laba rugi, arus kas, dan dashboard yang dapat direkonsiliasi.
6. Memungkinkan satu core dipakai ulang untuk banyak website atau toko dengan brand berbeda.
7. Memisahkan backend, web, dan mobile melalui API agar setiap klien dapat dikembangkan secara mandiri.
8. Menyediakan fondasi offline dan sinkronisasi yang tidak membuat transaksi ganda.
9. Menjaga jejak audit untuk tindakan yang mengubah stok, uang, harga, dan laporan.

### 3.2 Hasil yang diharapkan

- Kasir dapat menyelesaikan penjualan tanpa mencatat stok dan kas secara manual.
- Admin gudang dapat mengetahui stok tersedia, stok minimum, mutasi, pembelian belum diterima, dan selisih opname.
- Owner dapat melihat penjualan, margin, kas, piutang, hutang, dan pengecualian operasional.
- Website baru dapat dibuat dari core yang sama dengan konfigurasi brand dan data awal yang terisolasi.
- Web dan mobile menampilkan hasil bisnis yang sama karena memakai API dan aturan backend yang sama.

## 4. Non-tujuan

Hal berikut bukan tujuan awal dan tidak boleh masuk MVP tanpa keputusan baru:

- Marketplace publik atau katalog e-commerce untuk pelanggan.
- Aplikasi pelanggan, loyalty, membership, dan promosi kompleks.
- Payroll, absensi, dan manajemen karyawan lengkap.
- Akuntansi perusahaan besar dengan konsolidasi grup, aset tetap kompleks, dan perpajakan lanjutan.
- Manufaktur kompleks, MRP, penjadwalan mesin, dan quality control industri.
- Integrasi semua payment gateway, bank, marketplace, dan layanan pengiriman.
- Dukungan iOS dan desktop native pada tahap awal.
- Menganggap placeholder, data dummy, atau contoh pada template sebagai keputusan bisnis final client.
- Menyalin data operasional dari satu website ke website lain saat membuat brand baru.

## 5. Pengguna dan peran

Hanya ada tiga peran operasional.

| Peran | Tanggung jawab utama | Batas akses |
| --- | --- | --- |
| Owner | Mengelola website dan brand, pengguna, pengaturan, harga, laporan, jurnal, piutang, hutang, persetujuan koreksi, dan melihat seluruh dashboard | Akses penuh hanya pada website yang dimilikinya |
| Admin gudang | Mengelola produk, bahan baku, kategori, satuan, supplier, pembelian, penerimaan, stok, resep, produksi, waste, dan opname | Tidak mengelola pengguna, brand, jurnal final, atau laporan keuangan sensitif kecuali diberi izin terbatas |
| Kasir | Membuka dan menutup shift, menjual, menerima pembayaran, mencetak struk, melihat riwayat shift sendiri, dan mengajukan retur atau pembatalan | Tidak mengubah stok, harga, HPP, jurnal, pengguna, brand, atau laporan owner |

Prinsip otorisasi:

- Backend memeriksa peran dan `website_id` pada setiap request.
- Menyembunyikan menu di klien tidak dianggap sebagai keamanan.
- Pengguna dapat memiliki akses ke lebih dari satu website hanya bila owner memberikannya.
- Satu sesi operasional selalu memiliki website aktif yang jelas.
- Tindakan sensitif memerlukan alasan, jejak audit, dan bila ditetapkan, persetujuan owner.

## 6. Prinsip produk

1. **General, bukan bidang tertentu.** Istilah dan modul tidak dikunci pada makanan, kopi, sembako, atau bakery.
2. **Satu core, banyak website.** Perbedaan antarwebsite berasal dari konfigurasi dan data, bukan fork kode.
3. **Satu brand aktif per website.** Login, navigasi, dashboard, POS, struk, laporan, profil, dan judul halaman membaca konfigurasi yang sama.
4. **API-first.** Backend Go adalah sumber aturan bisnis dan data final.
5. **Catat sekali.** Penjualan, pembelian, produksi, retur, waste, dan opname menjadi dokumen sumber untuk stok dan akuntansi.
6. **Tidak menghapus riwayat.** Koreksi memakai pembalikan atau penyesuaian.
7. **Angka dapat diaudit.** Dashboard dan laporan harus dapat ditelusuri ke transaksi dan jurnal sumber.
8. **Offline tidak boleh menggandakan.** Setiap operasi offline memiliki identitas unik dan idempotency key.
9. **Responsif.** Web dan Android harus nyaman di ponsel kecil, tablet, dan layar desktop untuk web.
10. **Placeholder eksplisit.** Detail yang belum ditentukan client ditandai placeholder, dummy, atau TBD dan dapat dikonfigurasi tanpa mengubah core template.

## 7. Scope dan tag

Tag yang dipakai hanya `Fondasi`, `MVP`, dan `Lanjutan`.

### 7.1 Fondasi

- Login dan sesi.
- Pengguna dan peran.
- Brand dan website.
- Pengaturan dasar.
- Kategori dan satuan.
- Supplier.
- Produk jadi dan produk olahan.
- Bahan baku.
- Konfigurasi pembayaran dasar.
- Audit log dasar.

### 7.2 MVP

- POS kasir.
- Pembayaran dan struk.
- Riwayat transaksi.
- Shift kasir.
- Dashboard admin gudang.
- Resep dan HPP dasar.
- Stok dan mutasi.
- Pembelian dan penerimaan.
- Dashboard owner.
- Laporan penjualan.
- Profil pengguna.
- Pencatatan jurnal otomatis untuk peristiwa MVP, walaupun halaman jurnal lengkap dapat masuk Lanjutan.
- Isolasi data per website sejak awal.

### 7.3 Lanjutan

- Produksi batch lengkap.
- Waste dan sisa produksi terperinci.
- Stok opname dan persetujuan penyesuaian.
- Laba rugi lengkap.
- Arus kas lengkap.
- Piutang dan hutang lengkap, termasuk pembayaran sebagian dan jatuh tempo.
- Halaman jurnal dan buku besar.
- Sinkronisasi offline penuh dan resolusi konflik.
- Printer, scanner, dan laci kas khusus.
- Duplikasi template, ekspor dan impor konfigurasi, akses owner multi-website, dan laporan konsolidasi opsional.
- Batch, kedaluwarsa, dan ketertelusuran lot yang lebih dalam bila diaktifkan untuk client.

Definisi MVP yang dapat dirilis dirinci pada [ROADMAP.md](ROADMAP.md).

## 8. User stories

### 8.1 Owner

- Sebagai owner, saya ingin membuat website baru dari template MyPOS agar toko lain dapat memakai core yang sama tanpa menyalin data operasional.
- Sebagai owner, saya ingin mengganti nama, logo atau inisial, warna, domain, kontak, dan teks struk agar identitas website konsisten di web, mobile, dan struk.
- Sebagai owner, saya ingin mengelola akun admin gudang dan kasir agar akses sesuai tanggung jawab.
- Sebagai owner, saya ingin melihat penjualan, margin, kas, stok kritis, piutang, dan hutang agar dapat mengambil keputusan harian.
- Sebagai owner, saya ingin menelusuri angka laporan ke transaksi dan jurnal sumber agar dapat memeriksa selisih.
- Sebagai owner, saya ingin menyetujui koreksi stok, retur besar, atau pembatalan agar risiko penyalahgunaan berkurang.

### 8.2 Admin gudang

- Sebagai admin gudang, saya ingin mengelola produk, bahan baku, kategori, satuan, dan supplier agar data master konsisten.
- Sebagai admin gudang, saya ingin mencatat pembelian dan penerimaan agar stok dan hutang supplier bertambah dengan benar.
- Sebagai admin gudang, saya ingin melihat mutasi stok agar setiap perubahan jumlah dan nilai dapat dijelaskan.
- Sebagai admin gudang, saya ingin menyusun resep dan melihat HPP serta margin agar harga jual dapat dievaluasi.
- Sebagai admin gudang, saya ingin mencatat produksi, waste, dan opname agar stok fisik dan sistem dapat direkonsiliasi.

### 8.3 Kasir

- Sebagai kasir, saya ingin membuka shift dengan modal awal agar kas dapat dipertanggungjawabkan.
- Sebagai kasir, saya ingin mencari atau memindai produk, mengubah jumlah, menerima pembayaran, dan mencetak struk dengan cepat.
- Sebagai kasir, saya ingin melihat riwayat transaksi shift saya agar dapat memeriksa pembayaran dan mencetak ulang struk.
- Sebagai kasir, saya ingin mengajukan retur atau pembatalan dengan alasan agar koreksi tidak menghapus riwayat.
- Sebagai kasir, saya ingin transaksi tetap tercatat saat jaringan terganggu dan tersinkronisasi tanpa ganda saat jaringan kembali, bila kebutuhan offline penuh dikonfirmasi.

## 9. Kebutuhan fungsional per modul

### 9.1 Login, sesi, dan profil

- Pengguna masuk dengan kredensial yang aman.
- Sistem menentukan website yang dapat diakses dan peran pengguna.
- Pengguna memilih website aktif bila memiliki lebih dari satu akses.
- Sesi dapat dicabut oleh owner atau saat akun dinonaktifkan.
- Profil menampilkan nama, peran, website aktif, perangkat atau sesi, dan tindakan ganti kata sandi.
- PIN kasir hanya boleh dipertimbangkan setelah kebijakan keamanan dikonfigurasi per client dan tidak menggantikan autentikasi backend.

### 9.2 Brand dan website

- Owner dapat membuat, menduplikasi, mengubah, mengaktifkan, menonaktifkan, dan mengarsipkan konfigurasi brand sesuai kebijakan.
- Konfigurasi minimal mencakup nama brand, nama website, slug atau domain, inisial atau logo, warna aksen, tagline, alamat, telepon atau WhatsApp, email, header struk, subheader struk, footer struk, mata uang, dan format lokal.
- Preset bawaan bersifat general, misalnya MyPOS Emerald, MyPOS Blue, MyPOS Graphite, MyPOS Terracotta, dan Brand Netral.
- Perubahan brand berlaku konsisten pada login, navigasi, dashboard, POS, struk, laporan, profil, dan judul halaman.
- Membuat website baru tidak menyalin stok, transaksi, pengguna operasional, saldo kas, piutang, hutang, atau jurnal dari website lain.
- Template awal yang boleh disalin harus eksplisit, misalnya kategori, satuan, metode pembayaran, dan contoh resep.

### 9.3 Pengguna dan pengaturan

- Owner mengelola pengguna, peran, status aktif, dan akses website.
- Pengaturan mencakup pajak, pembulatan, metode pembayaran, nomor dokumen, kebijakan stok, shift, printer, scanner, dan preferensi laporan.
- Pengaturan sensitif hanya dapat diubah owner.
- Setiap perubahan pengaturan penting dicatat dalam audit log.

### 9.4 Kategori, satuan, dan konversi

- Kategori dapat dipakai untuk produk dan bahan baku.
- Satuan memiliki nama, singkatan, dan jenis ukuran.
- Konversi satuan harus eksplisit, misalnya 1 dus sama dengan 12 pcs atau 1 kg sama dengan 1000 gram.
- Sistem menolak konversi yang tidak masuk akal atau melingkar.
- Satuan beli, satuan stok, satuan resep, dan satuan jual dapat berbeda bila dikonfigurasi.

### 9.5 Produk jadi dan produk olahan

- Produk memiliki SKU, barcode, nama, kategori, satuan jual, harga jual, status aktif, dan jenis produk.
- Produk jadi dibeli dan dijual tanpa resep.
- Produk olahan memiliki resep atau proses produksi.
- Produk dapat memiliki stok minimum dan status dapat dijual.
- Perubahan harga tidak mengubah transaksi lama.
- Produk yang sudah dipakai transaksi tidak dihapus permanen, tetapi dinonaktifkan.

### 9.6 Bahan baku

- Bahan baku memiliki SKU, nama, kategori, satuan stok, satuan beli, konversi, stok minimum, supplier utama, dan status aktif.
- Bahan baku dapat memiliki batch dan tanggal kedaluwarsa bila diaktifkan untuk client.
- Nilai bahan baku mengikuti metode costing yang dipilih setelah dikonfigurasi untuk client.
- Bahan baku yang sudah dipakai resep, pembelian, atau mutasi tidak dihapus permanen.

### 9.7 Supplier dan pembelian

- Supplier memiliki nama, kontak, alamat, syarat pembayaran, dan status aktif.
- Pembelian mencatat supplier, tanggal, item, jumlah, satuan, harga beli, diskon, biaya tambahan, pajak, total, dan status pembayaran.
- Penerimaan barang dapat penuh atau sebagian bila diaktifkan untuk client.
- Penerimaan menambah stok dan nilai persediaan.
- Pembelian kredit menambah hutang supplier.
- Pembelian tunai mengurangi kas atau bank sesuai metode pembayaran.
- Retur pembelian mengurangi stok dan hutang atau menambah piutang supplier sesuai kebijakan.

### 9.8 Stok dan mutasi

- Stok adalah hasil dari mutasi, bukan angka yang diubah bebas.
- Jenis mutasi minimal mencakup pembelian, penjualan, retur penjualan, retur pembelian, produksi masuk, produksi keluar, waste, opname, koreksi, dan transfer bila diaktifkan untuk client.
- Setiap mutasi memiliki website, item, jumlah, satuan dasar, nilai, dokumen sumber, waktu, pengguna, dan alasan bila koreksi.
- Sistem menampilkan stok tersedia, stok minimum, nilai persediaan, dan riwayat mutasi.
- Kebijakan stok negatif adalah konfigurasi per client dan ditegakkan backend; nilai template awal berstatus TBD.

### 9.9 Resep dan HPP

- Resep menghubungkan produk olahan dengan bahan baku dan takaran.
- Resep memiliki hasil per batch, satuan hasil, biaya tambahan, dan versi.
- HPP per unit dihitung dari total biaya bahan dan biaya tambahan yang diakui dibagi hasil layak jual.
- Sistem menampilkan harga jual, HPP, margin nominal, dan margin persen.
- Perubahan resep atau harga bahan tidak mengubah HPP transaksi lama.
- Saat penjualan atau produksi terjadi, sistem menyimpan snapshot HPP yang dipakai.

### 9.10 Produksi, sisa, dan waste

- Produksi mencatat resep, jumlah batch, bahan yang dikonsumsi, hasil layak jual, sisa, waste, waktu, dan pengguna.
- Bahan berkurang dan produk olahan bertambah dalam satu transaksi backend.
- Waste dapat berasal dari bahan rusak, produk gagal, sisa tidak terjual, atau kedaluwarsa.
- Perlakuan biaya waste terhadap HPP dan laba rugi adalah konfigurasi per client dan berstatus TBD pada template.
- Modul ini berstatus Lanjutan pada template dan diaktifkan atau disesuaikan per client.

### 9.11 POS, pembayaran, dan struk

- Kasir dapat mencari produk berdasarkan nama, SKU, kategori, atau barcode.
- Keranjang menampilkan item, jumlah, harga, diskon, pajak, dan total.
- Sistem memvalidasi stok dan harga final di backend.
- Metode pembayaran awal yang dipertimbangkan adalah tunai, QRIS, transfer, debit, dan piutang, tetapi daftar final dikonfigurasi per client.
- Pembayaran dapat penuh atau sebagian hanya bila kebijakan piutang dikonfirmasi.
- Struk menampilkan brand aktif, nomor transaksi, waktu, kasir, item, total, pembayaran, kembalian, serta header dan footer brand.
- Cetak ulang struk tidak membuat transaksi baru.

### 9.12 Riwayat transaksi, retur, dan pembatalan

- Riwayat dapat difilter berdasarkan tanggal, kasir, metode pembayaran, status, dan nomor transaksi.
- Detail transaksi menampilkan item, harga snapshot, HPP snapshot, pembayaran, stok yang berubah, dan jurnal terkait.
- Retur membuat dokumen pembalik untuk stok, pendapatan, HPP, kas atau piutang, dan jurnal.
- Pembatalan hanya untuk transaksi yang memenuhi kebijakan dan memerlukan alasan.
- Transaksi yang sudah masuk laporan periode tertutup tidak diubah langsung.

### 9.13 Shift kasir

- Kasir membuka shift dengan modal awal.
- Sistem mencatat penjualan tunai, pembayaran non-tunai, pengeluaran kecil, setoran, dan kas akhir.
- Penutupan shift menghitung kas seharusnya, kas fisik, dan selisih.
- Selisih memerlukan catatan dan dapat memerlukan persetujuan owner.
- Transaksi harus terhubung ke shift aktif bila kebijakan shift diaktifkan.

### 9.14 Dashboard admin gudang

- Menampilkan stok rendah, bahan hampir kedaluwarsa, pembelian belum diterima, mutasi terakhir, dan pekerjaan produksi atau opname yang menunggu.
- Setiap ringkasan dapat dibuka ke daftar detailnya.
- Data hanya berasal dari website aktif.

### 9.15 Dashboard owner dan laporan penjualan

- Dashboard owner menampilkan penjualan, transaksi, margin, kas, stok kritis, piutang, hutang, dan pengecualian.
- Laporan penjualan dapat difilter berdasarkan periode, produk, kategori, kasir, metode pembayaran, diskon, dan retur.
- Laporan menampilkan penjualan kotor, retur, diskon, pajak, penjualan bersih, HPP, dan laba kotor.
- Ekspor laporan harus memakai angka backend yang sama dengan tampilan.

### 9.16 Laba rugi, arus kas, piutang, hutang, dan jurnal

- Laba rugi menghitung pendapatan, HPP, laba kotor, biaya operasional, dan laba bersih per periode.
- Arus kas membedakan uang masuk dan keluar dari laba akuntansi.
- Piutang mencatat pelanggan, transaksi sumber, jatuh tempo, pembayaran sebagian, dan sisa.
- Hutang mencatat supplier, pembelian sumber, jatuh tempo, pembayaran sebagian, dan sisa.
- Jurnal otomatis dibuat dari dokumen bisnis dan harus seimbang antara debit dan kredit.
- Jurnal manual, bila disediakan, hanya untuk owner dan memerlukan alasan serta audit.
- Periode yang ditutup tidak dapat diubah tanpa proses pembukaan kembali yang terkontrol.

### 9.17 Stok opname

- Opname membuat sesi hitung berdasarkan kategori, lokasi, atau seluruh stok.
- Sistem menyimpan stok sistem, stok fisik, selisih jumlah, dan selisih nilai.
- Penyesuaian memerlukan alasan dan persetujuan sesuai kebijakan.
- Mutasi opname terhubung ke sesi opname dan jurnal penyesuaian.

### 9.18 Sinkronisasi offline

- Klien menyimpan antrean operasi yang belum diakui backend.
- Setiap operasi memiliki UUID, idempotency key, website, pengguna, perangkat, waktu klien, dan versi data yang relevan.
- Backend menerima operasi secara idempoten dan mengembalikan status diterima, ditolak, atau konflik.
- Konflik stok, harga, dan status transaksi harus ditampilkan untuk penyelesaian, bukan ditimpa diam-diam.
- Kebutuhan offline penuh adalah opsi konfigurasi per client; template menyediakan fondasi antrean dan sinkronisasi.

## 10. Aturan bisnis dan perhitungan

### 10.1 Prinsip angka

- Uang disimpan sebagai bilangan bulat satuan terkecil atau tipe desimal presisi tetap di PostgreSQL, bukan floating point.
- Jumlah stok dapat memakai desimal presisi tetap untuk satuan seperti kg dan liter.
- Pembulatan ditetapkan per mata uang dan dokumen, lalu diterapkan konsisten.
- Harga, diskon, pajak, HPP, dan kurs atau konversi yang dipakai transaksi disimpan sebagai snapshot.
- Backend menghitung ulang total dari item dan aturan aktif, bukan memercayai total kiriman klien.

### 10.2 Penjualan

Contoh sederhana:

- Harga jual per unit: Rp12.000.
- HPP per unit: Rp8.000.
- Pendapatan: Rp12.000.
- HPP: Rp8.000.
- Laba kotor: Rp4.000.

Saat penjualan berhasil, backend dalam satu transaksi database:

1. Memvalidasi website, pengguna, peran, shift, item, harga, stok, dan pembayaran.
2. Membuat transaksi dan item transaksi.
3. Mengurangi stok produk jadi atau bahan sesuai model resep yang dikonfigurasi untuk client.
4. Mencatat mutasi stok.
5. Mencatat kas, bank, atau piutang.
6. Mencatat pendapatan dan HPP.
7. Membuat jurnal seimbang.
8. Menghubungkan transaksi ke shift dan laporan.

Bila satu langkah gagal, seluruh transaksi dibatalkan.

### 10.3 HPP produk jadi

HPP produk jadi mengikuti metode costing yang dipilih. Kandidat awal adalah rata-rata bergerak atau FIFO. Keputusan final menunggu konfigurasi client karena memengaruhi nilai persediaan, laporan, dan kompleksitas batch.

### 10.4 HPP resep dan produksi

Rumus dasar:

```text
total biaya resep = jumlah(takaran bahan x biaya bahan per satuan dasar)
                    + biaya tambahan yang diakui

HPP per unit = total biaya resep / hasil layak jual
margin nominal = harga jual - HPP per unit
margin persen = margin nominal / harga jual x 100
```

Perlakuan waste, sisa, biaya tenaga kerja, gas, listrik, kemasan, dan overhead dikonfigurasi per client sebelum rumus final client dikunci.

### 10.5 Pembelian dan persediaan

- Penerimaan pembelian menambah jumlah dan nilai persediaan.
- Biaya kirim dan biaya tambahan dapat dialokasikan ke item bila kebijakan ditetapkan.
- Diskon pembelian mengurangi nilai persediaan atau dicatat terpisah sesuai kebijakan akuntansi.
- Hutang supplier diakui saat barang diterima atau faktur diakui, sesuai kebijakan yang dikonfigurasi untuk client.

### 10.6 Retur dan pembatalan

- Retur penjualan mengembalikan stok hanya bila barang layak jual.
- Barang retur yang rusak masuk waste atau stok tidak layak jual.
- Refund mengurangi kas atau bank, sedangkan retur piutang mengurangi piutang.
- Pendapatan dan HPP dibalik melalui dokumen retur dan jurnal pembalik.
- Pembatalan tidak menghapus transaksi asli.

### 10.7 Jurnal dasar

Contoh jurnal penjualan tunai:

| Akun | Debit | Kredit |
| --- | ---: | ---: |
| Kas | Harga jual |  |
| Pendapatan penjualan |  | Harga jual |
| HPP | Nilai HPP |  |
| Persediaan |  | Nilai HPP |

Contoh jurnal pembelian kredit:

| Akun | Debit | Kredit |
| --- | ---: | ---: |
| Persediaan | Nilai pembelian |  |
| Hutang supplier |  | Nilai pembelian |

Bagan akun template berstatus placeholder dan disesuaikan dengan kebutuhan akuntansi owner client.

## 11. Multi-website dan white-label

- Setiap website memiliki `website_id` unik.
- Semua tabel operasional memiliki `website_id`, kecuali tabel global yang memang tidak milik website.
- Indeks unik bisnis harus mempertimbangkan website, misalnya SKU unik per website, bukan global.
- Owner dapat memiliki akses ke beberapa website, tetapi setiap request bekerja dalam konteks satu website aktif.
- Brand, pengaturan, pengguna operasional, produk, stok, transaksi, kas, piutang, hutang, dan jurnal terisolasi per website.
- Duplikasi website hanya menyalin konfigurasi dan template yang dipilih.
- Laporan konsolidasi antarwebsite bersifat Lanjutan dan hanya untuk owner yang berhak.
- Domain atau subdomain per website berstatus TBD dan tidak boleh menghalangi isolasi data.

## 12. API-first

- Backend Go menyediakan REST API berversi, misalnya `/api/v1`.
- OpenAPI adalah kontrak resmi untuk Next.js dan Kotlin Compose.
- Web dan mobile tidak mengakses PostgreSQL langsung.
- Aturan bisnis inti berada di backend.
- Error API memiliki kode stabil, pesan yang dapat ditampilkan, dan detail validasi per field.
- Operasi yang dapat dikirim ulang memakai idempotency key.
- Perubahan API yang tidak kompatibel memerlukan versi baru atau masa transisi.
- Detail kontrak dirinci pada [ARCHITECTURE.md](ARCHITECTURE.md).

## 13. Offline dan sinkronisasi

Kebutuhan offline penuh masih placeholder atau dummy. Desain awal harus memungkinkan:

- Katalog, harga, brand, dan stok terakhir tersedia di perangkat.
- Transaksi offline masuk antrean lokal dengan identitas unik.
- Status antrean terlihat oleh kasir dan owner.
- Backend menolak duplikasi melalui idempotency key.
- Konflik stok dan harga ditangani secara eksplisit.
- Data lokal terenkripsi atau dilindungi mekanisme Android dan browser yang sesuai.
- Logout atau pergantian website tidak mencampur antrean antarwebsite.

Batas offline, misalnya hanya POS atau juga pembelian dan opname, ditentukan pada fase 0 dan fase 6.

## 14. Keamanan

- Kata sandi disimpan dengan algoritma hashing modern yang sesuai untuk kata sandi.
- Token akses berumur pendek dan token refresh dapat dicabut.
- Otorisasi peran dan website diperiksa backend pada setiap request.
- Input divalidasi di backend, termasuk jumlah, harga, diskon, dan referensi item.
- Query database memakai parameter aman melalui `pgx` dan `sqlc`.
- Tindakan sensitif dicatat dalam audit log.
- Rahasia tidak disimpan di repo, aplikasi mobile, atau frontend web.
- Koneksi produksi memakai HTTPS.
- Backup database terenkripsi dan diuji pemulihannya.
- Rate limit dan perlindungan brute force diterapkan pada login dan endpoint sensitif.
- Data antarwebsite tidak boleh bocor melalui ID, pencarian, ekspor, cache, atau antrean offline.

## 15. Kebutuhan nonfungsional

Target berikut adalah target perencanaan awal dan harus diuji, bukan klaim hasil:

- POS terasa cepat untuk katalog usaha kecil dan menengah.
- Pencarian produk dan barcode tidak menghalangi alur kasir.
- Backend dapat berjalan pada VPS kecil untuk tahap awal, dengan PostgreSQL sebagai komponen yang perlu dipantau.
- API memiliki timeout, pagination, dan batas ukuran request.
- Laporan periode besar memakai query terindeks dan, bila perlu, ringkasan harian.
- Web responsif di ponsel, tablet, dan desktop.
- Android mengutamakan tablet dan tetap dapat dipakai di ponsel.
- Antarmuka memenuhi aksesibilitas dasar: fokus keyboard di web, label yang jelas, kontras cukup, target sentuh memadai, dan tidak hanya mengandalkan warna.
- Sistem memiliki log terstruktur, health check, metrik dasar, dan peringatan kegagalan backup atau sinkronisasi.
- Migrasi database dapat dijalankan secara terkontrol dan diuji sebelum rilis.

## 16. Model domain tingkat tinggi

Entitas inti yang diusulkan:

| Kelompok | Entitas |
| --- | --- |
| Website dan akses | Website, BrandConfig, User, WebsiteMembership, Role, Session, AuditLog |
| Master data | Category, Unit, UnitConversion, Supplier, Product, RawMaterial, Recipe, RecipeItem |
| Persediaan | StockBalance, StockMutation, StockBatch, StockOpname, StockOpnameItem |
| Pembelian | PurchaseOrder, PurchaseReceipt, PurchaseItem, SupplierPayable |
| Penjualan | CashierShift, Sale, SaleItem, Payment, SaleReturn, SaleReturnItem |
| Produksi | ProductionBatch, ProductionConsumption, ProductionOutput, WasteRecord |
| Keuangan | Account, JournalEntry, JournalLine, CashMovement, Receivable, Payable, Expense |
| Sinkronisasi | Device, SyncOperation, IdempotencyRecord, SyncConflict |
| Pengaturan | WebsiteSetting, PaymentMethod, DocumentSequence |

Relasi penting:

- Website memiliki banyak pengguna melalui membership, produk, bahan, transaksi, stok, dan jurnal.
- Produk olahan dapat memiliki banyak versi resep.
- Resep memiliki banyak item bahan baku.
- Penjualan memiliki banyak item, pembayaran, mutasi stok, dan jurnal.
- Pembelian memiliki banyak item, penerimaan, mutasi stok, dan hutang.
- Produksi mengonsumsi bahan dan menghasilkan produk.
- Jurnal memiliki banyak baris debit dan kredit yang seimbang.

## 17. Acceptance criteria produk

MVP dianggap memenuhi PRD bila:

1. Owner dapat membuat website dan brand, lalu web dan mobile menampilkan identitas yang sama.
2. Owner, admin gudang, dan kasir hanya dapat mengakses fungsi sesuai peran dan website.
3. Admin gudang dapat membuat kategori, satuan, supplier, produk, dan bahan baku.
4. Pembelian yang diterima menambah stok, nilai persediaan, dan hutang atau mengurangi kas sesuai pembayaran.
5. Kasir dapat membuka shift, menyelesaikan penjualan, menerima pembayaran, dan mencetak atau menampilkan struk.
6. Penjualan mengurangi stok, mencatat pendapatan, HPP, kas atau piutang, jurnal, shift, dashboard, dan laporan secara konsisten.
7. Pengiriman ulang transaksi yang sama tidak membuat penjualan, mutasi, atau jurnal ganda.
8. Retur atau pembatalan membuat dokumen pembalik dan tidak menghapus riwayat.
9. Laporan penjualan dan dashboard owner cocok dengan transaksi sumber.
10. Data website A tidak dapat dibaca atau diubah melalui website B.
11. Web Next.js dan mobile Kotlin Compose memakai API yang sama dan menampilkan hasil bisnis yang sama.
12. Kegagalan di tengah transaksi backend tidak meninggalkan stok, kas, atau jurnal setengah tercatat.
13. Placeholder atau dummy ditandai jelas dan tidak tampil sebagai aturan final client.

## 18. Risiko

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Placeholder bahan baku dan produksi dipakai tanpa konfigurasi client | Resep, HPP, stok, dan laporan salah | Tandai TBD, sediakan contoh dummy, dan konfigurasi ulang saat onboarding client |
| Scope melebar ke ERP besar | MVP terlambat dan sulit diuji | Tag Fondasi, MVP, Lanjutan dan exit criteria per fase |
| Aturan akuntansi belum disepakati | Jurnal dan laba tidak dipercaya owner | Bagan akun, contoh jurnal, rekonsiliasi laporan |
| Offline menimbulkan konflik stok | Stok negatif atau transaksi ditolak | Idempotency, antrean, status konflik, kebijakan stok |
| Data antarwebsite bocor | Kerugian kepercayaan dan keamanan | `website_id`, otorisasi backend, test isolasi tenant |
| Printer dan scanner tidak kompatibel | Kasir tidak dapat beroperasi | Inventaris perangkat dan uji hardware sejak fase awal |
| Laporan lambat saat data tumbuh | Dashboard dan tutup periode terganggu | Indeks, pagination, ringkasan, uji beban |
| Brand fleksibel tetapi data tercampur | Website baru membawa data toko lain | Duplikasi hanya konfigurasi dan template terpilih |
| Web dan mobile berbeda aturan | Angka tidak konsisten | Backend sebagai sumber aturan dan contract test |

## 19. Placeholder dan TBD per client

Bagian berikut boleh kosong, dummy, atau TBD pada template dan diisi saat dipakai untuk client tertentu:

1. Model bisnis client dan jenis barang yang dijual.
2. Alur bahan baku dari pembelian, penyimpanan, pemakaian, sisa, sampai waste.
3. Apakah resep dikonsumsi saat penjualan, produksi batch, atau keduanya.
4. Apakah produk olahan dibuat per pesanan, per batch, dibeli jadi, atau campuran.
5. Metode costing persediaan.
6. Kebijakan stok negatif.
7. Kebijakan retur, refund, pembatalan, dan tukar barang.
8. Metode pembayaran, piutang pelanggan, tempo supplier, dan pembayaran sebagian.
9. Pajak, diskon, biaya layanan, dan pembulatan.
10. Printer, scanner, laci kas, dan koneksi perangkat.
11. Kebutuhan offline penuh dan durasi offline yang harus ditoleransi.
12. Domain, subdomain, atau path per website.
13. Kebutuhan cabang, gudang terpisah, dan transfer stok.
14. Jadwal opname dan persetujuan penyesuaian.
15. Bagan akun dan tingkat detail akuntansi yang dibutuhkan owner.

## 20. Pertanyaan konfigurasi untuk client

### 20.1 Alur usaha

1. Ceritakan alur satu hari dari pembelian barang atau bahan sampai toko tutup.
2. Barang apa saja yang dijual, dan mana yang dibeli jadi, dibuat sendiri, atau campuran?
3. Siapa yang membeli, menerima, menyimpan, memproduksi, menjual, dan menutup kas?
4. Laporan apa yang paling dibutuhkan owner setiap hari, minggu, dan bulan?

### 20.2 Bahan baku, resep, dan produksi

1. Bahan dibeli dalam satuan apa, disimpan di mana, dan dipakai dalam satuan apa?
2. Produk dibuat per pesanan, per batch sebelum toko buka, atau dibeli jadi?
3. Bagaimana takaran resep ditentukan dan siapa yang boleh mengubahnya?
4. Bagaimana sisa produksi, bahan rusak, produk gagal, dan waste dicatat?
5. Apakah tanggal kedaluwarsa dan batch harus dilacak?

### 20.3 Stok dan pembelian

1. Bagaimana stok dihitung saat ini dan seberapa sering opname dilakukan?
2. Apakah stok boleh negatif saat kasir tetap harus menjual?
3. Supplier mana yang memberi tempo, berapa lama, dan bagaimana pembayaran sebagian dicatat?
4. Apakah penerimaan barang dapat sebagian atau berbeda dari pesanan?
5. Apakah ada cabang, gudang terpisah, atau transfer stok?

### 20.4 Penjualan dan pembayaran

1. Metode pembayaran apa yang benar-benar dipakai?
2. Apakah pelanggan dapat berhutang, siapa yang menyetujui, dan bagaimana pelunasannya?
3. Bagaimana diskon, pajak, biaya layanan, dan pembulatan diterapkan?
4. Bagaimana retur, refund, pembatalan, dan tukar barang ditangani?
5. Apakah kasir memakai shift dan modal awal?

### 20.5 Perangkat dan jaringan

1. Tablet, ponsel, komputer, printer, scanner, dan laci kas apa yang tersedia?
2. Printer memakai Bluetooth, USB, atau jaringan?
3. Apakah kasir harus tetap berjalan saat internet putus, dan berapa lama?
4. Apakah owner dan admin gudang memakai Android, web, atau keduanya?
5. Apakah akan ada website, cabang, atau brand lain?

### 20.6 Keuangan

1. Apakah owner membutuhkan laba rugi dan arus kas formal atau ringkasan operasional?
2. Biaya apa saja yang dicatat, misalnya sewa, gaji, listrik, gas, kemasan, dan transport?
3. Apakah HPP harus memasukkan tenaga kerja dan overhead?
4. Siapa yang boleh melihat jurnal, margin, piutang, dan hutang?
5. Kapan periode laporan ditutup dan siapa yang menyetujuinya?

## Session notes

### 2026-12-24

- MyPOS was confirmed as a reusable template for future clients, not a one-off application for a single store. A new client project should start from the template core and then adjust brand, website, enabled modules, seed data, and business rules.
- The template identity stays general. Neutral MyPOS presets are used instead of presets tied to food, coffee, groceries, bakery, or another single business field.
- Raw-material flow, recipes, production, waste, costing, returns, payment terms, tax, chart of accounts, hardware, offline depth, and domain arrangement may remain dummy, placeholder, or TBD until a client defines them.
- The application must support complete English (`en`) and Indonesian (`id`) localization. English is the default, and users can change the language in the application.
- Repository documentation and repository work use English. Personal communication with the maintainer uses Indonesian. Older Indonesian planning documents still need gradual English translation.
- Every work session now ends by updating this PRD and the TRD with dated session notes.
- No application code has been implemented yet. The next product decision is whether to scaffold the Go backend, Next.js web client, and Kotlin Compose mobile client, or refine the documents first.

- Foundation scaffold started on the maintainer's approval. The web design follows the maintainer's local modular mockup, which stays outside the repository in the ignored local design folder.
- Dummy template users, websites, brand presets, and master data are placeholders for client onboarding. They are not client data and do not settle raw-material, costing, return, payment, tax, hardware, or offline policy.

- Login is now backed by stored password hashes and revocable sessions when PostgreSQL is configured. Dummy users still exist only as template seed data and must be replaced or removed for a client.

- Owners can now manage websites, brand, users, settings, and payment methods. The last active owner of a website is protected from demotion, deactivation, and removal.

- Web users stay signed in across reloads through a protected refresh cookie and automatic token refresh, without storing the refresh token in page storage.

- Inventory is traceable from purchasing: stock only increases when goods are received, every change is an immutable movement, receiving twice with the same idempotency key does not add stock twice, and supplier payable follows the received value.

- Cashiers sell through an atomic checkout that snapshots price, COGS, tax, and brand receipt identity, decreases stock, posts a balanced journal, and cannot be recorded twice on retry. Shifts reconcile expected against counted cash, and voids and returns create reversing documents instead of editing completed sales.

- Processed products carry versioned recipes with COGS and margin, production consumes ingredients and produces finished stock atomically with waste costed separately, waste is recorded with reasons, and stock opname compares physical counts against a cutoff snapshot through submission, owner approval, and posted adjustments. Made-to-order recipes deduct ingredients at checkout.
- The web experience starts on a dedicated login screen; the application shell and its menus appear only after sign-in, and each implemented module has its own page reachable from the sidebar.

- Owners get reconciled sales, profit and loss, and cash flow reports plus a dashboard, receivables from credit sales with partial payments, payables from purchases, operating expenses, manual journals, a chart of accounts with trial balance, period closing, and CSV export. Sensitive reports are owner-only.

- Cashiers keep selling when the network drops: checkouts queue on the device with the prices they saw and sync exactly once when connectivity returns. Price or stock changes surface as conflicts for a human decision instead of being overwritten, and owners can revoke a device.

- One owner can run several websites safely: switch the active store with a clear selector, create or duplicate a store from an existing template without copying its transactions or stock, export and import configuration, archive a store, read its audit log, and see a consolidated report across only their own stores.

- The web interface follows the clean and spacious design direction the maintainer chose from three visual variants: clear hierarchy, product grid with cart panel at the register, tables with status badges for operational data, Rupiah formatting, percent tax, and explicit loading, empty, and conflict states on every page.
