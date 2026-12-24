# Arsitektur MyPOS

## 1. Keputusan arsitektur

MyPOS memakai arsitektur API-first dengan backend berdiri sendiri.

Stack terkunci:

- Backend: Go dan PostgreSQL.
- Komponen backend yang diusulkan: `chi` atau standard library Go, `pgx`, `sqlc`, `goose`, dan OpenAPI.
- Frontend web: Next.js dan TypeScript, terpisah dari backend dan hanya mengonsumsi API.
- Mobile Android: Kotlin dan Jetpack Compose, mengonsumsi API yang sama.
- Produk: template general white-label untuk banyak website atau toko.
- Brand: satu konfigurasi brand aktif per website, mudah diganti dan dibuat kembali.
- Tenant: data operasional terisolasi per `website_id`.
- Peran: owner, admin gudang, dan kasir.

Dokumen ini adalah rancangan perencanaan. Development aplikasi belum dimulai dan scope bisnis belum final.

Dokumen terkait: [README.md](../README.md), [PRD.md](PRD.md), [ROADMAP.md](ROADMAP.md), dan [TESTING.md](TESTING.md).

## 2. Diagram sistem

```mermaid
flowchart LR
    Owner[Owner] --> Web[Next.js TypeScript]
    Admin[Admin Gudang] --> Web
    Kasir[Kasir] --> Web
    Owner --> Mobile[Kotlin Jetpack Compose]
    Admin --> Mobile
    Kasir --> Mobile

    Web -->|REST API dan OpenAPI| API[Backend Go]
    Mobile -->|REST API dan OpenAPI| API

    API --> Auth[Autentikasi dan otorisasi]
    API --> Domain[Domain POS Inventaris Akuntansi]
    API --> Sync[Sinkronisasi dan idempotency]
    Domain --> DB[(PostgreSQL)]
    Auth --> DB
    Sync --> DB

    Mobile --> Local[(Database lokal Android)]
    Mobile --> Printer[Printer]
    Mobile --> Scanner[Scanner]
    Mobile --> Drawer[Laci kas]

    API --> Logs[Log dan metrik]
    DB --> Backup[Backup terenkripsi]
```

Diagram teks:

```text
Next.js web ----\
                 -> REST API Go -> PostgreSQL
Kotlin Android -/        |
                         -> audit, log, metrik, backup

Kotlin Android -> database lokal, outbox, printer, scanner, laci kas
```

## 3. Batas tanggung jawab

### 3.1 Backend Go

Backend adalah sumber kebenaran untuk:

- Autentikasi, sesi, peran, membership, dan konteks website.
- Brand dan konfigurasi website.
- Master produk, bahan baku, kategori, satuan, dan supplier.
- Stok, mutasi, nilai persediaan, dan costing.
- Pembelian, penerimaan, hutang, dan pembayaran supplier.
- Resep, HPP, produksi, waste, dan opname.
- POS, pembayaran, retur, pembatalan, riwayat, dan shift.
- Piutang, hutang, biaya, jurnal, laba rugi, arus kas, dashboard, dan laporan.
- Idempotency, sinkronisasi, konflik, dan audit log.
- Transaksi database dan rollback.

Backend tidak bergantung pada Next.js, Kotlin Compose, printer, atau scanner. Perangkat klien mengirim peristiwa bisnis ke API, lalu backend menentukan hasil final.

### 3.2 Frontend web Next.js

Web bertanggung jawab untuk:

- Antarmuka owner, admin gudang, dan kasir di browser.
- Form, tabel, filter, dashboard, laporan, dan pratinjau struk.
- Penerapan brand aktif dari API.
- Validasi tampilan dan pengalaman pengguna.
- Penyimpanan sesi web yang aman sesuai mekanisme autentikasi.
- Menampilkan keadaan loading, kosong, error, tidak berizin, offline, dan konflik.

Web tidak boleh:

- Mengakses PostgreSQL langsung.
- Menentukan stok akhir, HPP final, saldo kas, jurnal, atau laporan final.
- Menyembunyikan menu sebagai pengganti otorisasi backend.
- Menyimpan rahasia backend.

### 3.3 Mobile Android Kotlin Compose

Mobile bertanggung jawab untuk:

- Antarmuka tablet dan ponsel Android.
- POS, shift, riwayat, stok, pembelian, produksi, waste, dan opname sesuai fase.
- Database lokal untuk katalog, brand, stok terakhir, draft, dan outbox.
- Sinkronisasi latar belakang.
- Integrasi printer, scanner, dan laci kas.
- Penerapan brand aktif dari API.
- Penanganan jaringan putus, retry, dan konflik.

Mobile tidak boleh:

- Mengakses PostgreSQL langsung.
- Mengubah aturan HPP, jurnal, atau saldo secara lokal sebagai hasil final.
- Mencampur antrean antarwebsite, antar pengguna, atau antar shift.
- Menyimpan kata sandi atau rahasia backend.

## 4. Struktur repo yang diusulkan

Struktur berikut adalah usulan monorepo. Repo terpisah juga dapat dipakai selama kontrak OpenAPI dan versi rilis dikelola dengan disiplin yang sama.

```text
mypos/
  README.md
  docs/
    PRD.md
    ROADMAP.md
    TESTING.md
    ARCHITECTURE.md
  api/
    openapi.yaml
    examples/
  backend/
    cmd/
      api/
      migrate/
    internal/
      auth/
      website/
      brand/
      catalog/
      inventory/
      purchasing/
      sales/
      production/
      accounting/
      reporting/
      sync/
      audit/
      platform/
    db/
      migrations/
      queries/
      generated/
    tests/
  web/
    src/
      app/
      components/
      features/
      lib/
        api/
        auth/
        brand/
      styles/
    tests/
      unit/
      e2e/
  android/
    app/
      src/
        main/
        test/
        androidTest/
    feature/
      auth/
      pos/
      inventory/
      purchasing/
      production/
      reports/
      sync/
    core/
      api/
      database/
      designsystem/
      hardware/
  deploy/
    compose.yaml
    caddy/
    backup/
    monitoring/
```

Prinsip struktur:

- `api/openapi.yaml` adalah kontrak bersama.
- Backend mengelompokkan kode berdasarkan domain bisnis.
- Web dan Android mengelompokkan kode berdasarkan fitur pengguna.
- Query SQL dan hasil generate `sqlc` dapat ditinjau.
- Migrasi database berada bersama backend.
- Dokumen produk dan arsitektur berada di repo agar perubahan scope terlihat.

## 5. Kontrak API

### 5.1 Gaya API

- REST dengan JSON.
- Base path berversi, misalnya `/api/v1`.
- OpenAPI menjadi sumber kebenaran kontrak.
- Nama resource memakai kata benda dan konsisten.
- Waktu memakai format ISO 8601 dengan zona waktu eksplisit.
- Uang dikirim sebagai bilangan bulat satuan terkecil atau string desimal yang disepakati, bukan floating point.
- Jumlah stok desimal dikirim sebagai string desimal atau format presisi tetap yang disepakati.
- Daftar memakai pagination, filter, dan sorting yang dibatasi.

Contoh kelompok endpoint tingkat tinggi:

```text
/api/v1/auth
/api/v1/websites
/api/v1/websites/{website_id}/brand
/api/v1/websites/{website_id}/users
/api/v1/websites/{website_id}/categories
/api/v1/websites/{website_id}/units
/api/v1/websites/{website_id}/suppliers
/api/v1/websites/{website_id}/products
/api/v1/websites/{website_id}/raw-materials
/api/v1/websites/{website_id}/recipes
/api/v1/websites/{website_id}/purchases
/api/v1/websites/{website_id}/stock
/api/v1/websites/{website_id}/stock-mutations
/api/v1/websites/{website_id}/shifts
/api/v1/websites/{website_id}/sales
/api/v1/websites/{website_id}/sale-returns
/api/v1/websites/{website_id}/production-batches
/api/v1/websites/{website_id}/stock-opnames
/api/v1/websites/{website_id}/receivables
/api/v1/websites/{website_id}/payables
/api/v1/websites/{website_id}/journals
/api/v1/websites/{website_id}/reports
/api/v1/websites/{website_id}/sync
```

Daftar ini bukan kontrak final. Endpoint final harus ditulis dalam OpenAPI dan diuji dengan contract test.

### 5.2 Format error

Error API harus konsisten dan memiliki:

- Kode error stabil.
- Pesan aman untuk ditampilkan.
- Detail validasi per field bila relevan.
- Request ID untuk penelusuran log.
- Status HTTP yang tepat.

Contoh kategori error:

- Validasi input.
- Tidak terautentikasi.
- Tidak berizin.
- Website tidak dapat diakses.
- Data tidak ditemukan.
- Konflik stok, status, atau versi.
- Idempotency key dipakai untuk payload berbeda.
- Periode laporan sudah ditutup.
- Batas request atau rate limit.

### 5.3 Versioning

- Perubahan yang kompatibel dapat masuk versi API yang sama.
- Penghapusan field, perubahan makna field, atau perubahan enum yang mematahkan klien memerlukan versi baru atau masa transisi.
- Android lama harus tetap dapat bekerja selama masa dukungan yang ditetapkan.
- OpenAPI dan klien hasil generate diperbarui bersama perubahan backend.
- Contract test menolak perubahan yang mematahkan klien tanpa keputusan versioning.

## 6. Autentikasi dan otorisasi

### 6.1 Autentikasi

- Pengguna masuk dengan kredensial yang diverifikasi backend.
- Kata sandi disimpan dengan hashing modern khusus kata sandi.
- Token akses berumur pendek.
- Token refresh dapat dicabut dan dirotasi.
- Sesi perangkat dapat dilihat dan dicabut.
- Login dilindungi rate limit dan audit.
- Akun nonaktif tidak dapat membuat sesi baru dan sesi lama dapat dicabut.

Mekanisme token untuk web dan Android harus dirancang agar aman pada masing-masing platform. Rahasia penandatanganan hanya berada di backend.

### 6.2 Otorisasi dan konteks website

Setiap request operasional membawa konteks website yang jelas, misalnya melalui path `website_id` atau header yang diperiksa backend. Backend memeriksa:

1. Pengguna terautentikasi.
2. Pengguna memiliki membership pada website.
3. Peran pengguna mengizinkan tindakan.
4. Data yang diminta benar-benar milik website tersebut.
5. Status dokumen mengizinkan tindakan.
6. Periode laporan belum ditutup bila tindakan mengubah keuangan.

Peran hanya owner, admin gudang, dan kasir. Izin terperinci dapat diturunkan dari peran tanpa menambah peran operasional baru.

## 7. Multi-website dan brand

### 7.1 Isolasi tenant

- Setiap website memiliki `website_id`.
- Tabel operasional memiliki `website_id`.
- Query backend selalu membatasi `website_id`.
- Constraint unik bisnis mencakup `website_id`, misalnya SKU unik per website.
- Foreign key dan query gabungan tidak boleh menghubungkan data antarwebsite.
- Cache, ekspor, laporan, pencarian, dan antrean offline dipisahkan per website.
- Test isolasi tenant wajib pada modul operasional.

### 7.2 Brand config

Konfigurasi brand minimal:

- Nama brand.
- Nama website.
- Slug atau domain.
- Inisial atau logo.
- Warna aksen dan warna pendukung.
- Tagline.
- Alamat.
- Telepon atau WhatsApp.
- Email.
- Header, subheader, dan footer struk.
- Mata uang dan format lokal.
- Status aktif.

Web dan mobile mengambil brand dari API dan menerapkannya pada login, navigasi, dashboard, POS, struk, laporan, profil, dan judul halaman.

### 7.3 Duplikasi website

Duplikasi hanya menyalin:

- Brand config yang dipilih.
- Pengaturan operasional yang dipilih.
- Kategori, satuan, metode pembayaran, dan template master yang dipilih.

Duplikasi tidak menyalin:

- Stok dan nilai persediaan.
- Transaksi dan shift.
- Saldo kas.
- Piutang dan hutang.
- Jurnal dan laporan.
- Pengguna operasional, kecuali owner secara eksplisit menambahkan akses.

## 8. Transaksi bisnis dan konsistensi

Operasi berikut harus atomik di PostgreSQL:

- Checkout penjualan.
- Retur dan pembatalan.
- Penerimaan pembelian.
- Retur pembelian.
- Produksi dan waste.
- Penyesuaian opname.
- Pembayaran piutang dan hutang.
- Penutupan shift.
- Penutupan periode.

Contoh checkout:

1. Backend memvalidasi pengguna, website, shift, item, harga, stok, diskon, pajak, dan pembayaran.
2. Backend membuat penjualan dan item dengan snapshot harga serta HPP.
3. Backend mengurangi stok dan membuat mutasi.
4. Backend mencatat kas, bank, atau piutang.
5. Backend membuat jurnal seimbang.
6. Backend menghubungkan transaksi ke shift dan laporan.
7. Transaksi database di-commit.
8. Klien menerima hasil final dan data struk.

Bila satu langkah gagal, seluruh operasi rollback.

## 9. Idempotency

Operasi yang dapat dikirim ulang wajib memakai idempotency key, terutama:

- Checkout.
- Pembayaran.
- Retur dan pembatalan.
- Penerimaan pembelian.
- Produksi dan waste.
- Penyesuaian opname.
- Sinkronisasi offline.
- Pembayaran piutang dan hutang.

Aturan:

- Klien membuat UUID untuk setiap niat operasi.
- Backend menyimpan idempotency key, website, pengguna, jenis operasi, hash payload, dan hasil.
- Pengiriman ulang dengan key dan payload sama mengembalikan hasil asli.
- Key sama dengan payload berbeda ditolak sebagai konflik.
- Idempotency record memiliki masa simpan yang cukup untuk retry offline.

## 10. Offline, outbox, dan sinkronisasi

### 10.1 Outbox klien

Android menyimpan operasi yang belum diakui backend dalam outbox lokal.

Setiap operasi memiliki:

- UUID operasi.
- Idempotency key.
- `website_id`.
- Pengguna dan perangkat.
- Jenis operasi.
- Payload.
- Waktu pembuatan di klien.
- Versi data yang diketahui klien.
- Status antrean, terkirim, diterima, ditolak, atau konflik.
- Jumlah percobaan dan error terakhir.

Web dapat memiliki antrean terbatas bila kebutuhan offline web diaktifkan untuk client, tetapi Android adalah prioritas offline.

### 10.2 Sinkronisasi backend

Backend menerima operasi satu per satu atau batch terbatas, lalu:

1. Memvalidasi autentikasi, website, peran, dan payload.
2. Memeriksa idempotency key.
3. Memeriksa versi dan aturan bisnis saat ini.
4. Menjalankan transaksi database.
5. Mengembalikan hasil final atau konflik yang dapat dijelaskan.

Konflik tidak ditimpa diam-diam. Contoh konflik:

- Stok tidak cukup.
- Harga berubah.
- Shift sudah ditutup.
- Transaksi sudah diretur.
- Periode sudah ditutup.
- Pengguna kehilangan akses website.

### 10.3 Data lokal Android

Data lokal yang dipertimbangkan:

- Brand aktif.
- Katalog produk dan harga terakhir.
- Stok terakhir yang diketahui.
- Shift aktif.
- Draft keranjang.
- Outbox operasi.
- Riwayat transaksi terakhir.

Data lokal harus dipisahkan per website dan pengguna. Logout, pergantian website, dan pencabutan akses harus memiliki kebijakan pembersihan yang jelas tanpa menghapus antrean yang belum tersinkronisasi secara diam-diam.

## 11. Database PostgreSQL

### 11.1 Prinsip skema

- Primary key stabil dan tidak mudah ditebak untuk data yang terekspos API.
- `website_id` pada tabel operasional.
- Constraint unik, foreign key, dan check constraint ditegakkan database.
- Uang memakai bilangan bulat satuan terkecil atau numeric presisi tetap.
- Jumlah stok memakai numeric presisi tetap.
- Waktu disimpan dengan zona waktu.
- Dokumen bisnis memiliki status dan jejak audit.
- Snapshot harga, HPP, resep, dan brand penting disimpan pada dokumen transaksi bila diperlukan untuk struk dan laporan historis.

### 11.2 Migrasi dan query

- `goose` mengelola migrasi.
- `sqlc` menghasilkan kode Go dari query SQL.
- `pgx` menjadi driver dan pool koneksi PostgreSQL.
- Migrasi diuji dari database kosong dan dari versi sebelumnya.
- Perubahan skema yang merusak memerlukan rencana transisi.
- Query laporan memakai indeks berdasarkan website, tanggal, status, produk, kasir, dan dokumen sumber.

### 11.3 Konkurensi

- Checkout dan perubahan stok memakai transaksi database.
- Baris stok atau saldo yang diperebutkan dikunci atau diperbarui dengan syarat versi.
- Nomor dokumen unik per website.
- Deadlock dan timeout ditangani dengan retry terbatas yang aman.
- Idempotency mencegah retry membuat dokumen ganda.

## 12. Deployment VPS

Arsitektur deployment awal yang diusulkan:

```text
Internet
  -> reverse proxy HTTPS
       -> Next.js web
       -> Go API
            -> PostgreSQL
```

Komponen:

- Reverse proxy HTTPS, misalnya Caddy atau Nginx.
- Backend Go sebagai satu binary atau container.
- Next.js sebagai layanan terpisah.
- PostgreSQL dengan volume persisten.
- Migrasi database sebagai langkah rilis terkontrol.
- Backup database terjadwal ke lokasi terpisah dari VPS.
- Log dan metrik dasar.
- Firewall hanya membuka port yang diperlukan.

Backend, web, dan database dapat berada pada VPS yang sama untuk tahap awal, tetapi batas proses dan konfigurasinya tetap terpisah. PostgreSQL tidak diekspos langsung ke internet.

Domain per website berstatus TBD pada template. Desain awal dapat memakai slug website pada path atau subdomain, tetapi isolasi data tidak boleh bergantung hanya pada domain.

## 13. Backup dan pemulihan

- Backup PostgreSQL dilakukan terjadwal.
- Backup disimpan terpisah dari VPS utama.
- Backup terenkripsi dan aksesnya terbatas.
- Pemulihan diuji berkala pada lingkungan uji.
- Retensi backup ditetapkan berdasarkan kebutuhan operasional.
- Backup mencakup database dan konfigurasi penting, bukan rahasia dalam bentuk terbuka.
- Prosedur pemulihan mencatat versi aplikasi dan migrasi yang kompatibel.

Target RPO dan RTO berstatus TBD pada template dan ditentukan per client berdasarkan toleransi kehilangan transaksi.

## 14. Observability

Backend dan klien harus menyediakan:

- Health check API dan database.
- Log terstruktur dengan request ID, website ID, pengguna, endpoint, status, dan durasi.
- Metrik request, error, latensi, koneksi database, antrean sinkronisasi, dan kegagalan backup.
- Audit log untuk tindakan sensitif.
- Peringatan untuk error meningkat, database tidak sehat, backup gagal, dan antrean offline menumpuk.
- Pelacakan versi aplikasi web, Android, API, dan migrasi database.

Log tidak boleh berisi kata sandi, token, rahasia, atau data pembayaran sensitif.

## 15. Keamanan

- HTTPS untuk semua komunikasi produksi.
- Hashing kata sandi modern.
- Token akses pendek dan refresh token dapat dicabut.
- Otorisasi backend per peran dan website.
- Validasi input dan batas ukuran request.
- Query berparameter melalui `pgx` dan `sqlc`.
- Rate limit login dan endpoint sensitif.
- Header keamanan web.
- Penyimpanan token Android yang aman.
- Rahasia hanya di environment atau secret manager.
- Audit tindakan sensitif.
- Backup terenkripsi.
- Pembaruan dependensi dan pemindaian kerentanan.

## 16. Keputusan arsitektur yang masih terbuka

- `chi` atau standard library Go sebagai router.
- Mekanisme token web dan Android secara terperinci.
- Domain, subdomain, atau path per website.
- Metode costing persediaan.
- Model konsumsi resep saat penjualan atau produksi.
- Kebutuhan offline penuh dan batas operasi offline.
- Printer, scanner, dan laci kas target.
- Target RPO, RTO, performa, dan ukuran data.
- Bagan akun dan penutupan periode.
- Laporan konsolidasi antarwebsite.
- Monorepo atau repo terpisah.

## Session notes

### 2026-12-24

- The API-first boundary was confirmed: Go and PostgreSQL stand alone as the backend, while Next.js web and Kotlin Jetpack Compose mobile are separate clients of the same API.
- English is the default application language, with complete Indonesian localization. API errors use stable codes and an English fallback message; clients localize user-facing messages from those codes.
- Brand and website configuration must include the starting application language without preventing a user from changing it.
- No application code, database schema, OpenAPI file, or deployment configuration has been implemented yet.
