# Architecture

Lab ini membandingkan tiga implementasi backend yang memakai kontrak endpoint serupa.

## Komponen

| Komponen | Port | Fungsi |
| --- | ---: | --- |
| Fastify | 3000 | Backend Node.js untuk baseline JavaScript |
| Go Fiber | 3001 | Backend Go untuk baseline compiled runtime |
| Rust Axum | 3002 | Backend Rust async untuk baseline compiled runtime |
| PostgreSQL | 5433 | Database produk dan write test |
| Redis | 6379 | Cache hasil aggregate produk |
| Adminer | 8081 | UI database opsional |
| Nginx | 8080 | Reverse proxy placeholder |

## Endpoint

| Endpoint | Tujuan |
| --- | --- |
| `GET /` | Respons JSON kecil |
| `GET /cpu` | CPU-bound SHA-512 hashing |
| `GET /big` | Serialisasi JSON besar in-memory |
| `GET /products` | Query PostgreSQL dengan pagination |
| `GET /products/search` | Query PostgreSQL dengan indexed filter |
| `GET /products/heavy` | Aggregate PostgreSQL tanpa cache |
| `GET /products/stats` | Aggregate PostgreSQL dengan Redis cache |
| `POST /orders` | Write test ke tabel `products` |

## Data Flow

Request benchmark dikirim oleh `autocannon` langsung ke masing-masing backend. Backend membaca atau menulis ke PostgreSQL pada skenario database. Endpoint `/products/stats` membaca Redis terlebih dahulu; jika cache kosong, backend menghitung aggregate dari PostgreSQL lalu menyimpan hasil ke Redis selama 30 detik.
