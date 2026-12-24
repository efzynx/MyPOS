# Panduan Kerja MyPOS

MyPOS adalah template aplikasi POS, inventaris, dan akuntansi yang bisa dipakai ulang untuk client berbeda. Tujuan utamanya sederhana: saat ada client baru, pekerjaan tidak dimulai dari nol. Core, modul, dan titik konfigurasinya sudah tersedia, lalu nama brand, tampilan, data awal, dan aturan bisnisnya disesuaikan.

Template ini dibuat umum. Jangan mengunci nama, preset, atau alur utamanya ke satu bidang usaha seperti makanan, kopi, sembako, atau bakery. Satu core boleh dipakai untuk banyak website atau toko, tetapi setiap website hanya punya satu brand aktif dan datanya harus terpisah berdasarkan `website_id`.

Detail yang memang berbeda untuk setiap client boleh kosong, dummy, placeholder, atau TBD. Itu bukan penghalang untuk membangun core template. Detail tersebut baru diisi ketika template dipakai untuk client tertentu.

## Dokumen yang perlu dibaca

Sebelum mengerjakan fitur, baca bagian yang relevan dari dokumen berikut.

- [README.md](README.md) menjelaskan tujuan template, stack yang sudah dikunci, struktur repo, dan cara memakainya untuk client baru.
- [PRD.md](docs/PRD.md) berisi kebutuhan produk, peran pengguna, ruang lingkup, modul, aturan bisnis, perhitungan, keamanan, dan acceptance criteria.
- [TRD.md](docs/TRD.md) berisi kebutuhan teknis, batas sistem, kontrak API, model data, keamanan, bahasa aplikasi, sinkronisasi, deployment, dan catatan teknis setiap sesi.
- [ROADMAP.md](docs/ROADMAP.md) berisi urutan pembangunan, deliverable backend, web, dan mobile, dependensi, milestone, dan exit criteria.
- [TESTING.md](docs/TESTING.md) berisi strategi testing, matriks modul, skenario kritis, CI gates, dan release checklist.
- [ARCHITECTURE.md](docs/ARCHITECTURE.md) menjelaskan batas backend, web, dan mobile, kontrak API, tenant, idempotency, sinkronisasi, deployment, backup, dan observability.

Kalau permintaan baru bertentangan dengan dokumen tersebut, sampaikan konfliknya. Setelah arah barunya disetujui maintainer, ubah dokumen yang terdampak pada perubahan yang sama.

## Bahasa dan cara menulis

Komunikasi personal dengan maintainer memakai Bahasa Indonesia. Jawaban sebaiknya langsung ke inti, teknis, dan tidak berputar-putar.

Dokumentasi repo memakai Bahasa Inggris. Ini berlaku untuk README, PRD, roadmap, testing, architecture, panduan deployment, dan dokumen teknis lain. Nama branch, commit message, judul dan deskripsi pull request, komentar review, nama file, identifier kode, dan komentar kode juga memakai Bahasa Inggris. `AGENTS.md` boleh tetap memakai Bahasa Indonesia karena file ini adalah panduan kerja personal untuk maintainer, tetapi aturan bahasa di dalamnya tetap berlaku untuk file dan pekerjaan lain.

Dokumen lama yang masih memakai Bahasa Indonesia diterjemahkan ke Bahasa Inggris secara bertahap. Perubahan baru pada dokumen tersebut memakai Bahasa Inggris, dan satu dokumen tidak dicampur dua bahasa tanpa alasan yang jelas. Jangan menganggap dokumen lama sudah sesuai aturan ini sebelum terjemahannya selesai dan diperiksa.

Aplikasi mendukung dua bahasa: Bahasa Inggris (`en`) dan Bahasa Indonesia (`id`). Bahasa Inggris adalah bahasa bawaan template, sedangkan Bahasa Indonesia harus tersedia sebagai pilihan yang lengkap, bukan terjemahan sebagian. Pengguna dapat mengganti bahasa dari aplikasi, dan pilihan itu disimpan per pengguna atau perangkat. Website atau client dapat menentukan bahasa awal melalui konfigurasi brand atau website, tetapi pilihan pengguna tetap bisa mengubahnya.

Semua teks yang dilihat pengguna di web dan mobile harus berasal dari resource bahasa, bukan ditulis langsung di komponen. Ini mencakup menu, tombol, label form, pesan validasi, dialog, notifikasi, laporan, dan teks bawaan struk. Nama brand, nama produk, alamat, dan isi lain yang dimasukkan client tidak diterjemahkan otomatis.

Setiap kunci bahasa baru harus ditambahkan ke `en` dan `id` pada perubahan yang sama. Jangan membiarkan satu bahasa memakai teks bahasa lain sebagai fallback diam-diam. Format tanggal, angka, mata uang, dan zona waktu mengikuti locale serta konfigurasi website, bukan ditulis tetap mengikuti satu negara.

API memakai kode error yang stabil dan pesan fallback Bahasa Inggris. Web dan mobile menerjemahkan pesan yang ditampilkan ke pengguna berdasarkan kode tersebut. Jangan menjadikan kalimat error dari backend sebagai satu-satunya teks yang dilihat pengguna.

Jangan memakai emoji atau emotikon di chat, commit message, komentar kode, maupun dokumentasi.

Judul dan subjudul ditulis seperti bahasa manusia biasa. Langsung sebut isi bagiannya, misalnya “Cara menulis kode” atau “Aturan transaksi”. Hindari gaya template dokumen yang kaku, judul generik yang tidak memberi informasi, dan kalimat pembuka seperti “dokumen ini bertujuan untuk”, “berikut adalah”, atau “pada bagian ini akan dijelaskan”. Kalau maksudnya bisa disampaikan dalam satu kalimat sederhana, jangan dibuat menjadi paragraf panjang.

Bullet hanya dipakai ketika daftarnya memang lebih mudah dibaca sebagai daftar. Jangan mengubah semua penjelasan menjadi bullet hanya agar terlihat rapi. Istilah teknis boleh tetap memakai bahasa Inggris bila itu istilah yang memang umum dipakai, tetapi kalimat di sekitarnya tetap natural dan tidak dicampur tanpa alasan.

Copy yang akan dilihat client harus formal dan profesional. Placeholder atau fitur yang belum selesai tidak boleh ditulis seolah-olah sudah siap dipakai.

## Stack yang sudah dikunci

Backend berdiri sendiri memakai Go dan PostgreSQL. Komponen yang diusulkan adalah `chi` atau standard library Go, `pgx`, `sqlc`, `goose`, dan OpenAPI.

Frontend web dibuat terpisah memakai Next.js dan TypeScript. Aplikasi mobile Android memakai Kotlin dan Jetpack Compose. Web dan mobile sama-sama mengonsumsi API backend yang sama.

Backend memegang aturan bisnis, otorisasi, pemisahan tenant, transaksi, perubahan stok, HPP, jurnal, dan konsistensi laporan. Web dan mobile tidak boleh mengakses PostgreSQL langsung dan tidak boleh membuat perhitungan bisnis versi sendiri yang dianggap sebagai sumber kebenaran.

Jangan memindahkan backend ke route handler atau server action Next.js. Next.js di proyek ini adalah client dari API Go. Jangan mengganti atau menambah stack seperti Rust, Tauri, Svelte, Capacitor, atau React Native tanpa persetujuan eksplisit maintainer.

## Template dan konfigurasi client

Pisahkan perilaku core yang bisa dipakai ulang dari konfigurasi client. Nama brand, nama website, slug atau domain, inisial atau logo, warna aksen, tagline, alamat, nomor telepon atau WhatsApp, email, header struk, dan footer struk harus berasal dari konfigurasi terpusat. Mengganti brand tidak boleh mengharuskan perubahan di setiap halaman.

Preset bawaan tetap netral, misalnya MyPOS Emerald, MyPOS Blue, MyPOS Graphite, MyPOS Terracotta, dan Brand Netral. Data dummy harus terlihat jelas sebagai dummy dan mudah diganti atau dihapus saat template dipakai untuk client.

Modul opsional harus bisa diaktifkan atau dimatikan per website atau client bila PRD membutuhkannya. Alur bahan baku, resep, produksi, waste, metode costing, retur, syarat pembayaran, pajak, bagan akun, printer, scanner, laci kas, kedalaman offline, dan pengaturan domain adalah konfigurasi client atau TBD sampai ruang lingkup client menentukannya.

Jangan menyebut placeholder, alur dummy, atau modul yang belum diimplementasikan sebagai fitur yang sudah siap produksi.

## Aturan data dan transaksi

Peran pengguna adalah owner, admin gudang, dan kasir, kecuali PRD diubah secara eksplisit. Setiap data operasional milik website atau toko harus membawa `website_id` dan pemisahannya harus ditegakkan di backend. Menyembunyikan menu di web atau mobile bukan otorisasi.

Satu penjualan yang selesai hanya boleh tercatat satu kali. Penjualan itu harus memperbarui stok, kas atau piutang, pendapatan, HPP, total shift, jurnal, dashboard, dan laporan secara konsisten. Mutasi keuangan dan inventaris harus transaksional. Penulisan sebagian yang membuat stok, kas, piutang, atau jurnal tidak sinkron adalah bug.

Jurnal harus seimbang, total debit sama dengan total kredit. Aturan uang, jumlah, pajak, diskon, dan pembulatan harus jelas dan teruji. Jangan memakai floating-point untuk perhitungan uang yang menjadi sumber kebenaran.

Mutasi stok harus bisa diaudit. Gunakan catatan mutasi yang tidak diubah diam-diam dan adjustment yang disetujui, bukan menimpa saldo stok tanpa jejak. Operasi yang bisa diulang, terutama pembuatan transaksi dan sinkronisasi, harus memakai idempotency key.

Operasi offline harus disimpan secara persisten di perangkat dan masuk antrean sinkronisasi atau outbox. Mengulang sinkronisasi tidak boleh menggandakan transaksi, mutasi stok, pembayaran, atau jurnal.

Stok negatif, retur, refund, pembatalan, konsumsi resep, hasil produksi, dan waste mengikuti konfigurasi client dan aturan PRD yang aktif. Kalau template masih menandainya TBD, jangan mengarang kebijakan final sendiri.

## API

OpenAPI adalah kontrak antara backend, web, dan mobile. Route publik memakai versi, misalnya `/api/v1`. Format request, response, pagination, filter, sorting, dan error harus konsisten.

Semua input divalidasi di backend, termasuk tenant, peran, kepemilikan data, perubahan status, jumlah, harga, diskon, dan status pembayaran. Jangan percaya total, HPP, saldo stok, nominal jurnal, peran, atau `website_id` dari client tanpa pemeriksaan backend.

Perubahan API harus diikuti pembaruan OpenAPI, test backend, dan client web atau mobile yang terdampak. Perubahan yang merusak kompatibilitas membutuhkan versi baru atau jalur migrasi yang disetujui untuk client yang sudah berjalan.

## Web

Web adalah aplikasi Next.js TypeScript yang terpisah dan hanya berbicara dengan API Go. Identitas brand berasal dari konfigurasi terpusat atau pengaturan website dari API, bukan ditulis langsung di komponen halaman.

Tampilan harus nyaman dipakai di ponsel, tablet, dan desktop. Layar POS dan operasional tetap harus bisa digunakan pada ponsel Android kecil maupun tablet. Gunakan hierarki yang jelas, jarak dan tipografi yang disiplin, sentence case, kontrol yang aksesibel, dan hindari dekorasi dashboard generik yang tidak membantu pekerjaan.

Setiap layar operasional perlu menangani keadaan loading, kosong, error, offline, tidak punya izin, dan berhasil. Nama client, domain, teks struk, warna, dan kebijakan bisnis tidak boleh ditulis langsung di komponen halaman.

## Mobile

Mobile dibuat dengan Kotlin dan Jetpack Compose, lalu mengonsumsi API Go dan kontrak OpenAPI yang sama dengan web. Desain utamanya untuk tablet Android, tetapi layout ponsel tetap harus bisa dipakai.

Penyimpanan lokal, sinkronisasi, printer, scanner, dan laci kas harus jelas di PRD, arsitektur, dan testing sebelum disebut didukung. Integrasi perangkat keras dipisahkan di balik interface yang jelas supaya client bisa memakai perangkat berbeda tanpa menulis ulang alur POS.

Alur penting harus diverifikasi di perangkat Android asli sebelum pekerjaan mobile disebut selesai. Build CI yang hijau saja belum membuktikan aplikasi berjalan benar di perangkat.

## Cara menulis kode

Kode harus mudah dibaca tanpa bergantung pada komentar. Gunakan nama fungsi, variabel, tipe, dan file yang menjelaskan maksudnya. Pisahkan tanggung jawab dengan jelas, hindari fungsi yang terlalu panjang, dan jangan menyembunyikan aturan bisnis penting di tempat yang sulit ditemukan.

Komentar tidak perlu ditekankan dan tidak perlu ada di setiap bagian. Jangan memberi komentar pada setiap baris atau blok hanya untuk mengulang apa yang sudah terlihat dari kode. Jangan membuat header file, banner, garis pemisah bagian, atau komentar template yang tidak menambah informasi.

Komentar hanya dipakai bila ada alasan yang tidak terlihat dari kode, misalnya aturan bisnis yang tidak biasa, batasan dari perangkat atau layanan eksternal, workaround untuk bug tertentu, atau keputusan yang sengaja dipilih karena alasan keamanan dan konsistensi data. Tulis komentar sesingkat yang diperlukan dan jelaskan alasannya, bukan langkah-langkah kodenya.

Kalau sebuah bagian terasa membutuhkan banyak komentar agar bisa dipahami, perbaiki dulu nama, struktur, atau pemisahan tanggung jawabnya. Komentar yang sudah tidak sesuai dengan kode harus diperbarui atau dihapus pada perubahan yang sama.

## Testing

Ikuti [TESTING.md](docs/TESTING.md). Perubahan perlu mempertimbangkan unit test Go untuk aturan bisnis dan perhitungan, integration test backend dengan PostgreSQL, contract test terhadap OpenAPI, dan test migrasi database.

Web membutuhkan component test dan Playwright end-to-end test untuk alur POS, inventaris, dan laporan yang penting. Mobile membutuhkan unit test Kotlin, Compose UI test, dan instrumented test Android untuk alur penting.

Testing juga harus mencakup kesetaraan kunci bahasa `en` dan `id`, pergantian bahasa, format tanggal, angka, dan mata uang, sinkronisasi offline, retry, duplikasi, konflik, pemulihan, isolasi tenant, keamanan, aksesibilitas, dan layout ponsel, tablet, serta desktop. Printer, scanner, dan laci kas diuji bila integrasinya masuk ruang lingkup. Bug yang diperbaiki perlu regression test bila masuk akal untuk diautomasi.

Skenario ujung ke ujung yang paling penting adalah pembelian atau penerimaan stok, mutasi stok, alur resep atau produksi bila aktif, penjualan POS, pembayaran atau piutang, pencatatan HPP, jurnal, dashboard, dan rekonsiliasi laporan.

## Cara kerja

Kerjakan perubahan dalam potongan kecil yang mudah direview dan sesuai fase roadmap serta modul yang sedang dibangun. Jangan memperluas ruang lingkup diam-diam. Kalau ruang lingkup berubah, catat di PRD atau roadmap.

Folder lokal untuk catatan dan referensi desain tidak boleh masuk repo. Ini termasuk `design/`, `designs/`, `design-notes/`, `design_notes/`, `reference/`, `references/`, dan `local-notes/`. Folder tersebut harus tetap ada di `.gitignore`, tidak boleh di-force-add, dan daftar file yang akan di-commit atau di-push harus diperiksa sebelum push. Bila ada folder catatan atau referensi lain yang statusnya belum jelas, jangan upload folder itu sebelum maintainer mengonfirmasi.

Perubahan backend, web, dan mobile dikoordinasikan lewat kontrak API. Commit message ditulis natural dalam Bahasa Inggris dan langsung menyebut perubahan yang dilakukan, misalnya `Update API`, `Add product search`, `Fix stock total`, atau `Write session notes`. Jangan memakai awalan template seperti `feat:`, `fix:`, `docs:`, `test:`, `chore:`, atau scope dalam kurung seperti `feat(backend):`.

Jangan commit secret, kredensial, token, private key, data produksi, atau data client. Jangan commit hasil build, database lokal, file sementara, atau aset biner besar tanpa persetujuan maintainer mengenai lokasi dan tujuannya.

Jaga pekerjaan kontributor lain. Jangan menulis ulang atau menghapus perubahan orang lain hanya untuk mempermudah tugas sendiri. Sebelum melaporkan selesai, jalankan test dan pemeriksaan yang relevan, lihat diff-nya, lalu sampaikan apa yang sudah diverifikasi dan apa yang belum.

## Penutup sesi

Setiap sesi kerja harus ditutup dengan memperbarui PRD dan TRD. Aturan ini berlaku ketika maintainer mengatakan sesi selesai, pekerjaan hari itu selesai, ingin tidur, lanjut besok, atau memberi tanda lain bahwa sesi akan berakhir. Jangan menunggu diminta lagi dan jangan hanya mengandalkan PRD yang sudah ada.

Gunakan file utama yang sama, yaitu [PRD.md](docs/PRD.md) dan [TRD.md](docs/TRD.md). Jangan membuat file PRD atau TRD baru untuk setiap sesi. Perbarui isi utamanya bila keputusan berubah, lalu tambahkan catatan sesi bertanggal di kedua file agar riwayatnya tetap bisa dibaca.

PRD mencatat sisi produk: keputusan ruang lingkup, perilaku pengguna, aturan bisnis, perhitungan, acceptance criteria, placeholder atau TBD yang berubah, pekerjaan yang selesai, dan hal yang masih menunggu keputusan maintainer atau client.

TRD mencatat sisi teknis: keputusan arsitektur dan stack, kontrak API, model data, keamanan, isolasi tenant, bahasa aplikasi, sinkronisasi offline, perangkat keras, deployment, testing, hasil verifikasi, risiko teknis, dan langkah teknis berikutnya.

Roadmap, testing, architecture, dan README juga diperbarui pada penutup sesi bila keputusan sesi itu memengaruhinya. Catatan sesi harus membedakan hal yang sudah selesai, sudah diverifikasi, belum diverifikasi, terhalang, dan masih berupa usulan. Jangan menulis rencana atau placeholder seolah-olah sudah diimplementasikan.

PRD dan TRD ditulis dalam Bahasa Inggris mengikuti aturan bahasa repo. Ringkasan penutup untuk maintainer tetap memakai Bahasa Indonesia. Setelah dokumen diperbarui, commit dan push perubahan tersebut bila maintainer sudah mengizinkan push untuk pekerjaan itu. Bila push masih membutuhkan persetujuan, minta persetujuan tersebut dan jangan menyatakan sesi sudah tertutup rapi sebelum status push-nya jelas.

Laporan penutup sesi menyebutkan file yang diperbarui, keputusan penting, hasil verifikasi, hal yang belum selesai, langkah berikutnya, serta commit bila sudah dipush.

## Kapan pekerjaan dianggap selesai

Pekerjaan dianggap selesai bila implementasinya sesuai PRD, fase roadmap, arsitektur, dan konfigurasi client yang aktif. Otorisasi backend dan isolasi `website_id` harus ditegakkan. Perhitungan bisnis dan perubahan status harus teruji.

Perubahan API harus diikuti pembaruan OpenAPI dan client yang terdampak. Teks pengguna baru harus tersedia dalam Bahasa Inggris dan Bahasa Indonesia. Keadaan error dan offline di web atau mobile harus ditangani bila relevan. Dokumentasi diperbarui bila perilaku, ruang lingkup, konfigurasi, atau cara operasional berubah.

Test otomatis yang relevan harus lulus. Bila verifikasi perangkat, perangkat keras, deployment, atau pemeriksaan manual masih belum dilakukan, sebutkan secara eksplisit dan jangan menyebut pekerjaan itu sudah sepenuhnya selesai.
