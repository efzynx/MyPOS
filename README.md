# MyPOS

MyPOS adalah template reusable untuk aplikasi POS, inventaris, dan akuntansi yang dapat dikonfigurasi per client, website, dan brand. Tujuannya agar pembuatan aplikasi untuk client baru tidak dimulai dari nol: core, modul, dokumen, dan titik konfigurasi sudah tersedia, lalu detail bisnis client diisi atau disesuaikan.

Repositori ini saat ini berisi dokumen perencanaan terpisah. Kode aplikasi belum ditambahkan.

## Stack terkunci

- Backend berdiri sendiri: Go dan PostgreSQL.
- Frontend web terpisah: Next.js dan TypeScript.
- Mobile Android: Kotlin dan Jetpack Compose.
- Arsitektur: API-first. Web dan mobile mengonsumsi API backend yang sama.
- Multi-website dan white-label: satu core untuk banyak website atau toko, satu brand aktif per website, dan data terisolasi per `website_id`.

Komponen backend yang diusulkan adalah `chi` atau standard library Go, `pgx`, `sqlc`, `goose`, dan OpenAPI.

## Struktur repositori

```text
.
├── AGENTS.md
├── README.md
└── docs/
    ├── PRD.md
    ├── TRD.md
    ├── ROADMAP.md
    ├── TESTING.md
    └── ARCHITECTURE.md
```

## Dokumen

- [AGENTS.md](AGENTS.md): aturan kerja agent, batas arsitektur, aturan template dan client, integritas data, API, testing, workflow, dan definition of done.
- [PRD](docs/PRD.md): kebutuhan produk, peran, scope, modul, aturan bisnis, perhitungan, keamanan, dan acceptance criteria.
- [TRD](docs/TRD.md): kebutuhan teknis, stack, API, data, keamanan, bahasa aplikasi, sinkronisasi, testing, dan catatan teknis setiap sesi.
- [Roadmap](docs/ROADMAP.md): fase pembangunan, deliverable backend, web, dan mobile, dependensi, milestone, serta exit criteria.
- [Testing](docs/TESTING.md): strategi dan jenis testing per layer, matriks modul, skenario kritis, CI gates, dan release checklist.
- [Architecture](docs/ARCHITECTURE.md): batas backend, web, dan mobile, kontrak API, tenant, idempotency, sinkronisasi, deployment, backup, dan observability.

## Cara memakai untuk client baru

1. Salin atau gunakan repositori ini sebagai titik awal proyek client.
2. Baca PRD dan tandai modul yang aktif untuk client tersebut.
3. Isi konfigurasi brand, website, domain, kontak, dan tampilan struk.
4. Ganti data dummy dan placeholder dengan aturan bisnis client.
5. Tentukan modul opsional yang dipakai, misalnya bahan baku, resep, produksi, waste, atau offline penuh.
6. Sesuaikan roadmap dan skenario testing dengan scope client.
7. Implementasikan backend, web, dan mobile berdasarkan kontrak API yang sama.

## Status placeholder dan dummy

Detail spesifik client boleh kosong, dummy, atau TBD pada template. Contohnya alur bahan baku, resep, produksi, waste, metode costing, kebijakan retur, metode pembayaran, printer, scanner, laci kas, kebutuhan offline, domain, pajak, dan bagan akun.

Placeholder tersebut bukan keputusan final dan bukan blocker untuk menyiapkan core template. Saat template dipakai untuk client tertentu, placeholder diisi, modul yang tidak diperlukan dinonaktifkan, dan contoh dummy diganti dengan data serta aturan client.
