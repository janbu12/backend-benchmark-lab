# Backend Benchmark Lab

Benchmark lab untuk membandingkan tiga backend HTTP:

- Fastify pada port `3000`
- Go Fiber pada port `3001`
- Rust Axum pada port `3002`

Ketiga service memakai skenario endpoint yang sama: JSON kecil, CPU hashing, JSON besar, query PostgreSQL, indexed search, aggregate berat, Redis cache, dan write test.

## Struktur

```text
backend-benchmark-lab/
├── assets/
├── infrastructure/
├── fastify-bench/
├── go-fiber-bench/
├── rust-axum-bench/
├── benchmark/
└── docs/
```

## Menjalankan Infrastruktur

```bash
docker compose -f infrastructure/docker-compose.yml up -d
psql "postgres://mizan:secret@127.0.0.1:5433/labdb" -f benchmark/reset-products.sql
```

PostgreSQL berjalan di `127.0.0.1:5433`, Redis di `127.0.0.1:6379`, dan Adminer di `http://127.0.0.1:8081`.

## Menjalankan Service

Fastify:

```bash
cd fastify-bench
npm install
node index.js
```

Go Fiber:

```bash
cd go-fiber-bench
go run .
```

Rust Axum:

```bash
cd rust-axum-bench
cargo run --release
```

## Benchmark

Command benchmark ada di [benchmark/benchmark-commands.md](benchmark/benchmark-commands.md).
Ringkasan hasil ada di [benchmark/benchmark-results.md](benchmark/benchmark-results.md).

Dokumen benchmark asli disimpan di [assets/benchmark/raw](assets/benchmark/raw). Screenshot hasil benchmark sudah diekstrak ke [assets/benchmark/images](assets/benchmark/images).
