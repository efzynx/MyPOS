# Roadmap Teknis MyPOS

## 1. Tujuan roadmap

Roadmap ini mengurutkan pembangunan MyPOS dari konfigurasi template dan client sampai kesiapan multi-website. Stack sudah dikunci:

- Backend berdiri sendiri: Go dan PostgreSQL.
- Komponen backend yang diusulkan: `chi` atau standard library Go, `pgx`, `sqlc`, `goose`, dan OpenAPI.
- Frontend web terpisah: Next.js dan TypeScript.
- Mobile Android: Kotlin dan Jetpack Compose.
- Arsitektur: API-first, white-label general, satu brand aktif per website, data terisolasi per `website_id`.

Roadmap ini bukan jadwal kalender dan bukan bukti development aplikasi sudah dimulai. Fase 0 menyiapkan default template, data dummy, dan daftar konfigurasi client; kekurangan detail client tidak menghalangi pembangunan core template.

Dokumen terkait: [README.md](../README.md), [PRD.md](PRD.md), [TESTING.md](TESTING.md), dan [ARCHITECTURE.md](ARCHITECTURE.md).

## 2. Tag dan prioritas

Tag kemampuan hanya:

- `Fondasi`: prasyarat agar modul lain aman dan konsisten.
- `MVP`: kemampuan minimum agar satu website dapat beroperasi dan owner dapat memeriksa hasil.
- `Lanjutan`: kemampuan penting setelah MVP stabil atau modul opsional yang diaktifkan per client.

Prioritas P0 berarti harus ada pada fase terkait. P1 berarti penting tetapi dapat mengikuti setelah jalur utama fase selesai.

## 3. Definisi MVP

MVP adalah versi pertama yang dapat dipakai satu website atau toko untuk operasi inti, bukan seluruh ERP.

MVP mencakup:

1. Satu website dengan satu brand aktif.
2. Login owner, admin gudang, dan kasir.
3. Isolasi data per `website_id` sejak awal.
4. Kategori, satuan, supplier, produk jadi, produk olahan, dan bahan baku.
5. Pembelian dan penerimaan yang menambah stok dan mencatat hutang atau pembayaran.
6. Stok dan mutasi yang dapat ditelusuri.
7. Resep dan HPP dasar sesuai model yang dikonfigurasi untuk client pada fase 0.
8. Shift kasir.
9. POS, pembayaran, struk, dan riwayat transaksi.
10. Penjualan yang secara atomik mengurangi stok dan mencatat pendapatan, HPP, kas atau piutang, jurnal, shift, dashboard, dan laporan penjualan.
11. Retur atau pembatalan dasar dengan dokumen pembalik, sesuai kebijakan yang dikonfigurasi untuk client.
12. Dashboard admin gudang dan dashboard owner.
13. Laporan penjualan yang rekonsiliasi dengan transaksi sumber.
14. Web Next.js dan mobile Kotlin Compose mengonsumsi API Go yang sama untuk alur MVP.
15. Backup, log, health check, dan prosedur rilis dasar.

MVP tidak otomatis mencakup produksi batch lengkap, opname lengkap, laba rugi formal, arus kas formal, piutang dan hutang lengkap, offline penuh, hardware khusus, laporan konsolidasi, atau duplikasi website mandiri. Kemampuan tersebut masuk fase lanjutan kecuali kebutuhan client tertentu mengharuskan sebagian naik ke MVP.

## 4. Urutan implementasi umum

Urutan yang disarankan di setiap fase:

1. Konfirmasi aturan bisnis dan contoh angka.
2. Tulis acceptance criteria dan skenario test kritis.
3. Rancang perubahan domain dan migrasi PostgreSQL.
4. Definisikan atau perbarui kontrak OpenAPI.
5. Implementasikan backend Go dan test backend.
6. Implementasikan web Next.js berdasarkan kontrak API.
7. Implementasikan mobile Kotlin Compose berdasarkan kontrak API yang sama.
8. Jalankan integration, contract, E2E, dan UAT sesuai [TESTING.md](TESTING.md).
9. Periksa isolasi tenant, audit, backup, dan observability.
10. Rilis terbatas, pantau, lalu putuskan lanjut ke fase berikutnya.

Backend tidak menunggu seluruh UI selesai. Web dan mobile dapat mulai dari kontrak OpenAPI dan data uji yang disepakati, tetapi hasil final tetap harus diverifikasi terhadap backend nyata.

## 5. Fase 0: Konfigurasi template dan client

Tag utama: `Fondasi`.

### Tujuan

Menyiapkan default template, contoh dummy, dan titik konfigurasi yang menentukan bentuk domain, perhitungan, perangkat, dan scope MVP per client.

### Deliverable bersama

- Catatan alur satu hari operasi dari pembelian sampai tutup toko.
- Daftar produk jadi, produk olahan, dan bahan baku contoh.
- Contoh resep, takaran, hasil produksi, sisa, dan waste.
- Contoh pembelian, penjualan, retur, piutang, hutang, dan tutup shift.
- Keputusan metode costing awal.
- Keputusan kebijakan stok negatif, retur, refund, dan pembatalan.
- Daftar metode pembayaran dan kebijakan piutang serta tempo supplier.
- Inventaris tablet, ponsel, printer, scanner, dan laci kas.
- Keputusan kebutuhan offline dan durasi offline.
- Keputusan domain atau slug per website untuk tahap awal.
- Bagan akun awal dan contoh jurnal.
- Scope MVP yang disetujui.

### Backend Go

- Belum membangun fitur produksi.
- Menyusun model domain dan contoh perhitungan dummy untuk template.
- Menyiapkan daftar endpoint dan peristiwa bisnis tingkat tinggi.
- Menentukan kebutuhan transaksi database, idempotency, dan audit.

### Web Next.js

- Menyiapkan alur halaman owner, admin gudang, dan kasir sebagai template yang dapat disesuaikan per client.
- Menandai halaman yang tidak dibutuhkan atau harus berubah.
- Memastikan istilah general dan brand white-label tetap sesuai.

### Mobile Kotlin Compose

- Menentukan ukuran tablet dan ponsel target sebagai konfigurasi perangkat client.
- Memeriksa kebutuhan mode landscape dan portrait.
- Menginventarisasi printer, scanner, laci kas, dan koneksi perangkat.
- Menentukan alur kasir yang harus tetap berjalan saat offline.

### Dependensi

- Daftar pertanyaan konfigurasi client; jawaban client tidak wajib tersedia untuk menyiapkan template.
- Contoh data dan dokumen nyata yang aman dibagikan.
- Perangkat target atau spesifikasi perangkat.

### Milestone

- Default template dan contoh dummy tersedia.
- Contoh angka penjualan, HPP, stok, kas, dan jurnal disetujui.
- Scope MVP dan non-scope ditandatangani secara informal oleh pengguna.

### Exit criteria

- Pertanyaan kritis pada PRD terjawab atau diberi keputusan sementara yang eksplisit.
- Model bahan baku, resep, produksi, dan waste cukup jelas untuk merancang skema.
- Metode costing dan kebijakan stok negatif dipilih.
- Perangkat dan kebutuhan offline diketahui.
- Tidak ada placeholder P0 yang tersembunyi; semuanya ditandai dummy atau TBD.

### Risiko

- Jawaban bisnis berubah setelah melihat prototipe.
- Contoh data tidak mewakili operasi sebenarnya.
- Kebutuhan akuntansi ternyata lebih formal daripada perkiraan.

## 6. Fase 1: Fondasi brand, website, akses, dan master data

Tag utama: `Fondasi`.

### Tujuan

Membangun fondasi multi-website yang aman sebelum transaksi operasional.

### Backend Go

- Struktur layanan Go dan konfigurasi lingkungan.
- PostgreSQL, migrasi `goose`, query `sqlc`, dan akses `pgx`.
- Website, brand config, pengguna, membership, peran, sesi, dan audit log.
- Autentikasi, otorisasi, dan konteks `website_id`.
- Kategori, satuan, konversi satuan, supplier, produk, dan bahan baku.
- Pengaturan website dan metode pembayaran dasar.
- OpenAPI awal, format error, pagination, dan idempotency dasar.
- Health check, log terstruktur, dan backup awal.

### Web Next.js

- Login dan pemilihan website aktif.
- Kerangka aplikasi owner, admin gudang, dan kasir.
- Pengelolaan brand dan website.
- Pengelolaan pengguna dan pengaturan dasar.
- CRUD kategori, satuan, supplier, produk, dan bahan baku.
- Penerapan brand pada login, navigasi, judul, dan halaman master data.
- Keadaan kosong, loading, error, dan tidak berizin.

### Mobile Kotlin Compose

- Login dan pemilihan website aktif.
- Kerangka navigasi tablet dan ponsel.
- Profil dan sesi.
- Daftar serta detail produk dan bahan baku sesuai peran.
- Penerapan brand aktif dari API.
- Penyimpanan token yang aman dan penanganan sesi kedaluwarsa.

### Dependensi

- Fase 0 selesai untuk istilah master data dan peran.
- Keputusan format slug atau domain awal.
- Keputusan kebijakan kata sandi dan sesi.

### Milestone

- Website pertama dapat dibuat dengan brand MyPOS atau brand contoh.
- Tiga peran dapat masuk dan hanya melihat menu sesuai hak.
- Master data dapat dibuat tanpa mencampur website lain.

### Exit criteria

- Test isolasi tenant untuk master data lulus.
- Perubahan brand konsisten di web dan mobile.
- Migrasi database dapat dijalankan dari kosong.
- OpenAPI sesuai implementasi.
- Audit log mencatat perubahan pengguna, brand, dan pengaturan sensitif.

### Risiko

- Model tenant terlalu longgar sehingga data bocor.
- Konversi satuan tidak cukup untuk resep dan pembelian.
- Brand config terlalu bebas sehingga kontras dan struk rusak.

## 7. Fase 2: Inventaris dan pembelian

Tag utama: `MVP`.

### Tujuan

Menjadikan persediaan dapat ditelusuri dari pembelian dan penerimaan.

### Backend Go

- Saldo stok, mutasi stok, dan nilai persediaan.
- Pembelian, item pembelian, penerimaan penuh atau sebagian sesuai konfigurasi client.
- Hutang supplier awal dan pembayaran pembelian.
- Stok minimum dan peringatan stok rendah.
- Batch dan kedaluwarsa bila diaktifkan untuk client.
- Jurnal pembelian dan penerimaan.
- Kunci konkurensi atau transaksi database untuk perubahan stok.
- Laporan mutasi dan nilai persediaan dasar.

### Web Next.js

- Dashboard admin gudang.
- Halaman stok dan mutasi.
- Pembelian, penerimaan, dan detail supplier.
- Filter stok rendah, kategori, dan status pembelian.
- Tampilan nilai persediaan sesuai hak owner dan admin gudang.

### Mobile Kotlin Compose

- Dashboard gudang ringkas.
- Pencarian stok dan detail mutasi.
- Penerimaan pembelian yang sesuai untuk tablet.
- Pemindaian barcode bila perangkat dan scope client mengaktifkan fitur ini.

### Dependensi

- Master produk, bahan baku, satuan, dan supplier dari fase 1.
- Keputusan costing dan penerimaan sebagian.
- Keputusan batch dan kedaluwarsa.

### Milestone

- Pembelian diterima dan stok bertambah.
- Mutasi menjelaskan sumber penambahan stok.
- Hutang atau pembayaran pembelian tercatat.

### Exit criteria

- Stok akhir sama dengan jumlah mutasi.
- Nilai persediaan cocok dengan metode costing yang dipilih.
- Penerimaan ganda tidak menambah stok dua kali.
- Data stok website lain tidak terlihat.
- Jurnal pembelian seimbang.

### Risiko

- Biaya tambahan dan diskon pembelian dialokasikan secara salah.
- Satuan beli dan satuan stok tidak terkonversi dengan benar.
- Penerimaan sebagian membuat status hutang membingungkan.

## 8. Fase 3: POS, pembayaran, struk, riwayat, dan shift

Tag utama: `MVP`.

### Tujuan

Menyelesaikan jalur penjualan inti secara atomik dan dapat diaudit.

### Backend Go

- Katalog jual, harga snapshot, dan ketersediaan stok.
- Shift kasir, modal awal, kas masuk, kas keluar, dan penutupan shift.
- Transaksi penjualan, item, diskon, pajak, pembayaran, dan kembalian.
- Pengurangan stok produk jadi atau bahan sesuai model resep yang dikonfigurasi untuk client.
- Snapshot HPP, pendapatan, kas atau piutang, mutasi stok, dan jurnal.
- Riwayat transaksi, cetak ulang, retur dasar, dan pembatalan dasar.
- Idempotency key untuk checkout dan pembayaran.
- Nomor dokumen yang unik per website.

### Web Next.js

- POS responsif untuk desktop, tablet, dan ponsel.
- Pembayaran dan pratinjau struk.
- Riwayat transaksi dan detail dampak stok serta jurnal.
- Shift kasir dan rekonsiliasi kas.
- Dashboard owner dan laporan penjualan awal.

### Mobile Kotlin Compose

- POS tablet sebagai alur utama kasir.
- Pencarian dan pemindaian produk.
- Pembayaran, struk, riwayat, dan shift.
- Penanganan jaringan lambat, timeout, dan pengiriman ulang yang aman.
- Integrasi printer awal bila perangkat client sudah ditentukan.

### Dependensi

- Stok dan pembelian dari fase 2.
- Resep dan HPP dasar tersedia untuk produk olahan MVP.
- Keputusan metode pembayaran, piutang, retur, dan stok negatif.
- Keputusan printer untuk struk fisik.

### Milestone

- Penjualan tunai pertama selesai dari POS sampai laporan.
- Penjualan non-tunai dan piutang, bila masuk scope, tercatat benar.
- Shift ditutup dengan selisih yang dapat dijelaskan.

### Exit criteria

- Checkout atomik dan idempoten.
- Stok, HPP, kas atau piutang, jurnal, shift, dashboard, dan laporan cocok.
- Retur atau pembatalan membuat dokumen pembalik.
- Kasir tidak dapat mengubah harga, stok, atau jurnal di luar haknya.
- Alur POS web dan mobile menghasilkan angka yang sama.

### Risiko

- Stok berubah bersamaan oleh dua kasir.
- Pembayaran berhasil di klien tetapi respons backend hilang.
- Printer gagal setelah transaksi berhasil.
- Kebijakan piutang dan retur belum cukup jelas.

## 9. Fase 4: Resep, produksi, waste, dan opname

Tag utama: `MVP` untuk resep dan HPP dasar, `Lanjutan` untuk produksi, waste, dan opname lengkap.

### Tujuan

Menghubungkan bahan baku, produk olahan, HPP, sisa, waste, dan stok fisik.

### Backend Go

- Versi resep, item resep, hasil batch, biaya tambahan, dan snapshot HPP.
- Produksi batch, konsumsi bahan, hasil layak jual, sisa, dan waste.
- Mutasi bahan keluar dan produk masuk dalam satu transaksi.
- Jurnal produksi, waste, dan penyesuaian persediaan.
- Sesi opname, hitungan fisik, selisih, persetujuan, dan penyesuaian.
- Peringatan bahan kedaluwarsa dan stok minimum.

### Web Next.js

- Editor resep dan simulasi HPP serta margin.
- Halaman produksi dan waste.
- Sesi opname, perbandingan stok sistem dan fisik, serta persetujuan.
- Riwayat perubahan resep dan HPP.

### Mobile Kotlin Compose

- Pencatatan produksi dan waste di area gudang atau dapur.
- Hitung opname dengan pencarian atau pemindaian barcode.
- Penyimpanan draft hitungan yang aman sebelum dikirim.
- Tampilan selisih dan alasan penyesuaian.

### Dependensi

- Validasi alur bahan baku, produksi, sisa, dan waste.
- Keputusan perlakuan biaya waste dan overhead.
- Stok dan mutasi dari fase 2.
- POS dan HPP snapshot dari fase 3.

### Milestone

- Resep menghasilkan HPP yang disetujui owner.
- Produksi mengubah stok bahan dan produk secara atomik.
- Opname menghasilkan penyesuaian yang disetujui dan diaudit.

### Exit criteria

- HPP resep cocok dengan contoh manual.
- Produksi gagal tidak mengurangi bahan setengah jalan.
- Waste tercatat sebagai mutasi dan jurnal yang benar.
- Selisih opname dapat ditelusuri ke sesi, pengguna, dan persetujuan.
- Perubahan resep tidak mengubah transaksi lama.

### Risiko

- Takaran resep tidak mencerminkan pemakaian nyata.
- Sisa produksi diperlakukan tidak konsisten.
- Opname dilakukan saat transaksi tetap berjalan tanpa aturan snapshot.

## 10. Fase 5: Akuntansi dan laporan

Tag utama: `Lanjutan`, kecuali jurnal otomatis dan laporan penjualan MVP yang sudah dimulai pada fase sebelumnya.

### Tujuan

Memberi owner laporan keuangan dan operasional yang rekonsiliasi.

### Backend Go

- Bagan akun dan jurnal otomatis lengkap.
- Jurnal manual terkontrol bila dibutuhkan.
- Piutang, hutang, jatuh tempo, dan pembayaran sebagian.
- Biaya operasional dan kas atau bank.
- Laba rugi, arus kas, laporan penjualan, nilai persediaan, dan dashboard owner.
- Penutupan periode dan pembukaan kembali terkontrol.
- Ekspor laporan dan ringkasan harian bila diperlukan.

### Web Next.js

- Dashboard owner lengkap.
- Laporan penjualan, laba rugi, dan arus kas.
- Piutang, hutang, jurnal, dan detail dokumen sumber.
- Filter periode, website, kategori, kasir, dan metode pembayaran.
- Ekspor yang memakai angka backend.

### Mobile Kotlin Compose

- Ringkasan owner yang aman untuk ponsel dan tablet.
- Peringatan piutang jatuh tempo, hutang, stok kritis, dan selisih shift.
- Detail laporan terbatas sesuai kebutuhan owner.
- Persetujuan koreksi bila diaktifkan untuk client.

### Dependensi

- Peristiwa bisnis fase 2 sampai 4 menghasilkan jurnal yang konsisten.
- Bagan akun dan kebijakan periode disetujui.
- Kebijakan piutang, hutang, biaya, dan pajak jelas.

### Milestone

- Laporan penjualan, laba rugi, dan arus kas cocok dengan jurnal.
- Piutang dan hutang dapat dibayar sebagian.
- Periode dapat ditutup tanpa mengubah transaksi lama.

### Exit criteria

- Setiap jurnal seimbang.
- Total laporan dapat ditelusuri ke dokumen sumber.
- Saldo piutang dan hutang cocok dengan pembayaran.
- Pengguna tanpa hak owner tidak dapat melihat laporan sensitif.
- Ekspor sama dengan tampilan untuk filter yang sama.

### Risiko

- Bagan akun terlalu kompleks untuk usaha kecil.
- Laba dan arus kas dicampur oleh pengguna.
- Laporan periode besar lambat.

## 11. Fase 6: Offline dan perangkat

Tag utama: `Lanjutan`.

### Tujuan

Menjaga operasi kasir dan gudang saat jaringan atau perangkat bermasalah, sesuai kebutuhan yang dikonfigurasi untuk client.

### Backend Go

- Endpoint sinkronisasi batch dan status operasi.
- Idempotency record, versi data, dan deteksi konflik.
- Registrasi perangkat dan pencabutan akses perangkat.
- Aturan penerimaan transaksi offline, termasuk stok dan harga yang berubah.
- Audit operasi offline dan konflik.

### Web Next.js

- Indikator online, offline, antrean, dan konflik.
- Halaman sinkronisasi untuk owner dan admin gudang.
- Penyelesaian konflik yang memerlukan keputusan manusia.
- Cache katalog dan brand yang aman untuk penggunaan web terbatas.

### Mobile Kotlin Compose

- Database lokal untuk katalog, brand, stok terakhir, shift, dan antrean operasi.
- Outbox transaksi, retur, produksi, waste, atau opname sesuai scope offline.
- Sinkronisasi latar belakang dengan WorkManager.
- Printer Bluetooth, USB, atau jaringan sesuai perangkat target.
- Scanner barcode dan laci kas sesuai perangkat target.
- Penanganan aplikasi ditutup, perangkat restart, dan jaringan putus di tengah sinkronisasi.

### Dependensi

- Keputusan offline penuh atau terbatas.
- Perangkat fisik untuk pengujian.
- Aturan konflik stok, harga, dan shift.
- API transaksi yang sudah idempoten dari fase 3.

### Milestone

- Transaksi offline tersinkronisasi sekali.
- Konflik tampil dan dapat diselesaikan.
- Struk tercetak dari perangkat target.
- Scanner dan laci kas bekerja pada perangkat target.

### Exit criteria

- Tidak ada transaksi ganda setelah retry, restart, atau jaringan putus.
- Antrean antarwebsite dan antar pengguna tidak tercampur.
- Konflik tidak ditimpa diam-diam.
- Hardware lulus uji perangkat nyata.
- Owner dapat melihat operasi yang belum tersinkronisasi.

### Risiko

- Stok lokal basi menyebabkan penjualan melebihi stok.
- Token kedaluwarsa saat offline lama.
- Variasi printer dan scanner Android sangat beragam.
- Data lokal hilang saat perangkat rusak.

## 12. Fase 7: Kesiapan multi-website

Tag utama: `Lanjutan`.

### Tujuan

Membuat core MyPOS siap dipakai ulang untuk banyak website atau toko secara aman dan operasional.

### Backend Go

- Pembuatan website dari template.
- Duplikasi brand dan konfigurasi terpilih.
- Ekspor dan impor konfigurasi dengan validasi.
- Akses owner ke beberapa website.
- Batas penggunaan, audit, dan pemantauan per website.
- Laporan konsolidasi opsional.
- Prosedur arsip, nonaktif, backup, dan pemulihan per website bila diperlukan.

### Web Next.js

- Daftar website milik owner.
- Buat, duplikasi, edit, aktifkan, dan arsipkan brand.
- Pratinjau login, navigasi, dashboard, dan struk.
- Perpindahan website aktif yang jelas.
- Laporan konsolidasi opsional.

### Mobile Kotlin Compose

- Pemilihan website aktif yang aman.
- Brand dan katalog mengikuti website aktif.
- Antrean offline terpisah per website.
- Perpindahan website tidak mencampur shift, katalog, atau transaksi.

### Dependensi

- Isolasi tenant sudah terbukti sejak fase 1.
- Operasi satu website stabil.
- Keputusan domain, slug, dan model kepemilikan website.
- Kebijakan template awal dan data yang boleh disalin.

### Milestone

- Website kedua dibuat dari template tanpa menyalin data operasional website pertama.
- Owner berpindah website di web dan mobile tanpa kebocoran data.
- Brand berbeda tampil konsisten di login, aplikasi, dan struk.

### Exit criteria

- Test isolasi tenant lintas modul lulus.
- Duplikasi hanya menyalin konfigurasi dan template terpilih.
- Ekspor dan impor konfigurasi tervalidasi.
- Backup dan pemulihan tidak mencampur website.
- Laporan konsolidasi, bila ada, hanya mencakup website yang berhak diakses owner.

### Risiko

- Owner salah memilih website aktif saat bertransaksi.
- Template awal membawa data yang seharusnya tidak disalin.
- Laporan konsolidasi mengaburkan tanggung jawab per toko.

## 13. Matriks fase dan modul

| Modul | Fase utama | Tag |
| --- | ---: | --- |
| Login | 1 | Fondasi |
| Brand dan website | 1 dan 7 | Fondasi, lalu Lanjutan untuk multi-website penuh |
| Pengguna | 1 | Fondasi |
| Pengaturan | 1 | Fondasi |
| Kategori dan satuan | 1 | Fondasi |
| Supplier | 1 | Fondasi |
| Produk | 1 | Fondasi |
| Bahan baku | 1 | Fondasi |
| Dashboard admin gudang | 2 | MVP |
| Stok dan mutasi | 2 | MVP |
| Pembelian | 2 | MVP |
| POS | 3 | MVP |
| Pembayaran dan struk | 3 | MVP |
| Riwayat transaksi | 3 | MVP |
| Shift kasir | 3 | MVP |
| Dashboard owner | 3 dan 5 | MVP, lalu Lanjutan |
| Laporan penjualan | 3 dan 5 | MVP, lalu Lanjutan |
| Profil | 1 dan 3 | Fondasi dan MVP |
| Resep dan HPP | 3 dan 4 | MVP |
| Produksi | 4 | Lanjutan |
| Stok opname | 4 | Lanjutan |
| Laba rugi | 5 | Lanjutan |
| Arus kas | 5 | Lanjutan |
| Piutang dan hutang | 5 | Lanjutan |
| Jurnal | 5 | Lanjutan |
| Sinkronisasi offline | 6 | Lanjutan |

## 14. Dependensi kritis

```text
Fase 0 konfigurasi template
  -> Fase 1 fondasi tenant dan master data
  -> Fase 2 stok dan pembelian
  -> Fase 3 POS dan shift
  -> Fase 4 resep, produksi, waste, opname
  -> Fase 5 akuntansi dan laporan
  -> Fase 6 offline dan perangkat
  -> Fase 7 multi-website penuh
```

Sebagian pekerjaan dapat berjalan paralel setelah kontrak API stabil, tetapi aturan bisnis tidak boleh dilompati. Misalnya UI laporan dapat dibuat lebih awal, tetapi angka final bergantung pada jurnal dan peristiwa bisnis yang benar.

## 15. Risiko roadmap

| Risiko | Fase terdampak | Pengendalian |
| --- | --- | --- |
| Placeholder client dianggap final | 0 sampai 5 | Penanda TBD, contoh dummy, dan checklist konfigurasi client |
| Tenant isolation terlambat | 1 sampai 7 | `website_id` sejak skema pertama |
| HPP berubah karena resep dan costing | 3 sampai 5 | Snapshot transaksi dan versi resep |
| Offline dibangun sebelum API idempoten | 3 dan 6 | Idempotency sejak checkout online |
| Hardware dipilih tanpa uji | 3 dan 6 | Inventaris dan uji perangkat nyata |
| Laporan dibuat dari query terpisah yang tidak rekonsiliasi | 5 | Jurnal dan dokumen sumber sebagai dasar |
| Multi-website membuka kebocoran data | 7 | Test isolasi lintas modul dan audit |
| Scope MVP melebar | Semua fase | Tag, non-tujuan, dan keputusan perubahan scope |

## 16. Placeholder dan TBD per client

- Alur bahan baku, resep, produksi, sisa, dan waste.
- Metode costing persediaan.
- Kebijakan stok negatif.
- Retur, refund, pembatalan, dan tukar barang.
- Pembayaran, piutang, tempo supplier, dan pembayaran sebagian.
- Printer, scanner, dan laci kas.
- Offline penuh atau terbatas.
- Domain per website.
- Model bisnis client.
- Pajak, diskon, biaya layanan, dan pembulatan.
- Bagan akun dan penutupan periode.
- Cabang, gudang terpisah, dan transfer stok.

## Session notes

### 2026-12-24

- Planning documents were split into separate repository files: README, PRD, TRD, roadmap, testing, and architecture.
- The stack was locked before implementation: standalone Go and PostgreSQL backend, separate Next.js TypeScript web client, and Kotlin Jetpack Compose Android client using the same API.
- English and Indonesian application localization, natural documentation, sparse code comments, natural commit messages, and PRD/TRD session-close updates were added as working rules.
- Foundation scaffolding started after maintainer approval: backend, web, Android, OpenAPI, and PostgreSQL migrations are in place, with the web design following the maintainer's local modular mockup. PostgreSQL wiring, real authentication, and website, brand, user, settings, and payment-method management are implemented and verified against a local PostgreSQL instance. Web session persistence and auto-refresh are implemented. Phases 2 through 7 (inventory and purchasing, POS, recipes and production, accounting and reports, offline sync with devices, and multi-website readiness) are implemented and verified against a local PostgreSQL instance. Remaining work is client-specific business rules, hardware and Android device verification, and production deployment hardening.
