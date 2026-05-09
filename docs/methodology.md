# Methodology

Benchmark memakai `autocannon` selama 30 detik per skenario. Concurrency disesuaikan dengan jenis beban:

- `200` koneksi untuk JSON kecil.
- `100` koneksi untuk CPU, indexed search, heavy aggregate, dan write.
- `50` koneksi untuk JSON besar, pagination, dan Redis stats.

## Dataset

Dataset PostgreSQL dibuat ulang dengan [benchmark/reset-products.sql](../benchmark/reset-products.sql). Script mengisi 100.000 produk, membagi kategori ke lima nilai, membuat index `idx_products_category`, dan menjalankan `ANALYZE`.

## Aturan Perbandingan

- Jalankan satu backend per pengukuran.
- Reset dataset sebelum skenario write atau sebelum membandingkan ulang.
- Pastikan Redis cache dikosongkan jika ingin membandingkan cold-cache.
- Bandingkan hasil dengan melihat request per second, latency, dan data read.
- Gunakan hasil benchmark sebagai indikasi pada environment yang sama, bukan klaim universal untuk semua workload.

## Sumber Data

Hasil utama berasal dari dokumen benchmark asli di `assets/benchmark/raw/`. Screenshot sudah diekstrak ke `assets/benchmark/images/` untuk audit visual.
