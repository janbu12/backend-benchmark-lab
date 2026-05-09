# Benchmark Results

Sumber hasil: `assets/benchmark/raw/FASTIFY VS GOLANG FIBER VS RUST AXUM.docx` dan screenshot yang diekstrak ke `assets/benchmark/images/`.

Angka RPS di bawah dihitung dari total request dibagi durasi aktual pada output `autocannon`. Kolom gambar menunjuk screenshot tabel latency dan throughput di dokumen.

## Ringkasan

| Skenario | Fastify | Go Fiber | Rust Axum | Pemenang |
| --- | ---: | ---: | ---: | --- |
| Basic JSON `/` | 6,968 rps | 6,571 rps | 6,760 rps | Fastify |
| CPU `/cpu` | 4,196 rps | 2,851 rps | 8,238 rps | Rust Axum |
| Big JSON `/big` | 591 rps | 199 rps | 132 rps | Fastify |
| Pagination `/products` | 1,323 rps | 1,718 rps | 1,457 rps | Go Fiber |
| Indexed search `/products/search` | 66 rps | 1,841 rps | 1,414 rps | Go Fiber |
| Heavy aggregate `/products/heavy` | 66 rps | 100 rps | 100 rps | Go Fiber / Rust Axum |
| Redis stats `/products/stats` | 1,438 rps | 5,012 rps | 1,161 rps | Go Fiber |
| Write `/orders` | 1,770 rps | 2,025 rps | 1,589 rps | Go Fiber |

## Detail Per Framework

### Fastify

| Endpoint | Concurrency | Total request | Durasi | Data read | Estimasi RPS | Screenshot |
| --- | ---: | ---: | ---: | ---: | ---: | --- |
| `/` | 200 | 213k | 30.57s | 46.2 MB | 6,968 | `image71.png` |
| `/cpu` | 100 | 127k | 30.27s | 39.4 MB | 4,196 | `image19.png` |
| `/big` | 50 | 18k | 30.48s | 6.12 GB | 591 | `image49.png` |
| `/products?page=1&limit=50` | 50 | 40k | 30.24s | 242 MB | 1,323 | `image20.png` |
| `/products/search?category=electronics&limit=50` | 100 | 2k | 30.47s | 12.7 MB | 66 | `image52.png` |
| `/products/heavy` | 100 | 2k | 30.17s | 1.31 MB | 66 | `image48.png` |
| `/products/stats` | 50 | 44k | 30.60s | 31.7 MB | 1,438 | `image72.png` |
| `POST /orders` | 100 | 54k | 30.51s | 10 MB | 1,770 | `image27.png` |

Fastify unggul pada respons JSON kecil dan payload JSON besar. Namun hasil indexed search sangat rendah dibanding Fiber dan Axum, sehingga skenario ini perlu dicek ulang jika akan dijadikan kesimpulan utama.

### Go Fiber

| Endpoint | Concurrency | Total request | Durasi | Data read | Estimasi RPS | Screenshot |
| --- | ---: | ---: | ---: | ---: | ---: | --- |
| `/` | 200 | 201k | 30.59s | 31.1 MB | 6,571 | `image10.png` |
| `/cpu` | 100 | 86k | 30.16s | 21.2 MB | 2,851 | `image24.png` |
| `/big` | 50 | 6k | 30.15s | 1.85 GB | 199 | `image37.png` |
| `/products?page=1&limit=50` | 50 | 52k | 30.27s | 315 MB | 1,718 | `image14.png` |
| `/products/search?category=electronics&limit=50` | 100 | 56k | 30.41s | 374 MB | 1,841 | `image70.png` |
| `/products/heavy` | 100 | 3k | 30.13s | 1.86 MB | 100 | `image63.png` |
| `/products/stats` | 50 | 151k | 30.13s | 100 MB | 5,012 | `image35.png` |
| `POST /orders` | 100 | 61k | 30.13s | 7.5 MB | 2,025 | `image58.png` |

Go Fiber paling konsisten pada skenario yang menyentuh database, cache Redis, dan write. Pada benchmark ini Fiber menang pada lima dari delapan skenario.

### Rust Axum

| Endpoint | Concurrency | Total request | Durasi | Data read | Estimasi RPS | Screenshot |
| --- | ---: | ---: | ---: | ---: | ---: | --- |
| `/` | 200 | 207k | 30.62s | 32.2 MB | 6,760 | `image9.png` |
| `/cpu` | 100 | 251k | 30.47s | 62.3 MB | 8,238 | `image18.png` |
| `/big` | 50 | 4k | 30.31s | 1.42 GB | 132 | `image62.png` |
| `/products?page=1&limit=50` | 50 | 44k | 30.20s | 264 MB | 1,457 | `image25.png` |
| `/products/search?category=electronics&limit=50` | 100 | 43k | 30.40s | 286 MB | 1,414 | `image1.png` |
| `/products/heavy` | 100 | 3k | 30.13s | 1.8 MB | 100 | `image44.png` |
| `/products/stats` | 50 | 35k | 30.14s | 19.9 MB | 1,161 | `image5.png` |
| `POST /orders` | 100 | 48k | 30.20s | 5.98 MB | 1,589 | `image4.png` |

Rust Axum unggul jelas pada CPU-bound hashing. Untuk skenario JSON besar dan Redis stats, hasilnya lebih rendah dari Fastify dan Fiber pada data benchmark ini.

## Analisis Gambar

Dokumen `.docx` memuat 74 gambar. Gambar awal berisi tabel `autocannon` untuk latency dan throughput, sedangkan gambar lanjutan berisi screenshot environment dan run tambahan di laptop serta VPS.

Mapping gambar utama:

| Kelompok | Gambar |
| --- | --- |
| Fastify benchmark utama | `image71`, `image19`, `image49`, `image20`, `image52`, `image48`, `image72`, `image27` |
| Go Fiber benchmark utama | `image10`, `image24`, `image37`, `image14`, `image70`, `image63`, `image35`, `image58` |
| Rust Axum benchmark utama | `image9`, `image18`, `image62`, `image25`, `image1`, `image44`, `image5`, `image4` |
| Laptop spec | `image43` |
| Laptop run tambahan | `image31` sampai `image68` sesuai urutan dokumen |
| VPS spec | `image41` |
| VPS run tambahan | `image59` sampai `image53` sesuai urutan dokumen |

Environment yang terbaca dari screenshot:

- Laptop: 12th Gen Intel Core i5-12500H, Intel Iris Xe, NVIDIA RTX 3050 Laptop GPU, RAM 7.61 GiB, WSLg/Ubuntu environment.
- VPS: Ubuntu 24.04.4 LTS, AMD EPYC 9354P 32-Core, RAM 15.62 GiB, KVM/QEMU.

Catatan metodologi: angka laptop/VPS tambahan tersimpan sebagai screenshot, tetapi teks eksplisit di dokumen hanya mencantumkan hasil command utama. Jika diperlukan akurasi angka untuk semua screenshot tambahan, lakukan OCR atau input manual dari gambar.
