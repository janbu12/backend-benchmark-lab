# Benchmark Commands

Semua command memakai `autocannon` dengan durasi 30 detik. Jalankan satu service dalam satu waktu agar hasil antar framework tidak saling mengganggu.

## Fastify

```bash
autocannon -c 200 -d 30 http://127.0.0.1:3000/
autocannon -c 100 -d 30 http://127.0.0.1:3000/cpu
autocannon -c 50 -d 30 http://127.0.0.1:3000/big
autocannon -c 50 -d 30 "http://127.0.0.1:3000/products?page=1&limit=50"
autocannon -c 100 -d 30 "http://127.0.0.1:3000/products/search?category=electronics&limit=50"
autocannon -c 100 -d 30 http://127.0.0.1:3000/products/heavy
autocannon -c 50 -d 30 http://127.0.0.1:3000/products/stats
autocannon -m POST -c 100 -d 30 http://127.0.0.1:3000/orders
```

## Go Fiber

```bash
autocannon -c 200 -d 30 http://127.0.0.1:3001/
autocannon -c 100 -d 30 http://127.0.0.1:3001/cpu
autocannon -c 50 -d 30 http://127.0.0.1:3001/big
autocannon -c 50 -d 30 "http://127.0.0.1:3001/products?page=1&limit=50"
autocannon -c 100 -d 30 "http://127.0.0.1:3001/products/search?category=electronics&limit=50"
autocannon -c 100 -d 30 http://127.0.0.1:3001/products/heavy
autocannon -c 50 -d 30 http://127.0.0.1:3001/products/stats
autocannon -m POST -c 100 -d 30 http://127.0.0.1:3001/orders
```

## Rust Axum

```bash
autocannon -c 200 -d 30 http://127.0.0.1:3002/
autocannon -c 100 -d 30 http://127.0.0.1:3002/cpu
autocannon -c 50 -d 30 http://127.0.0.1:3002/big
autocannon -c 50 -d 30 "http://127.0.0.1:3002/products?page=1&limit=50"
autocannon -c 100 -d 30 "http://127.0.0.1:3002/products/search?category=electronics&limit=50"
autocannon -c 100 -d 30 http://127.0.0.1:3002/products/heavy
autocannon -c 50 -d 30 http://127.0.0.1:3002/products/stats
autocannon -m POST -c 100 -d 30 http://127.0.0.1:3002/orders
```

## Reset Data

Reset data sebelum skenario database atau sebelum membandingkan framework:

```bash
psql "postgres://mizan:secret@127.0.0.1:5433/labdb" -f benchmark/reset-products.sql
```
