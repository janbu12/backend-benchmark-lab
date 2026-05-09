# Repository Structure Design

Goal: merapikan repository agar struktur, aset benchmark, dokumen hasil, dan dokumentasi metodologi mudah dinavigasi.

Design yang disetujui: dokumen benchmark mentah dipindahkan ke `assets/benchmark/raw/`, screenshot dari `.docx` diekstrak ke `assets/benchmark/images/`, SQL reset dipindahkan ke `benchmark/reset-products.sql`, dan ringkasan benchmark ditulis ke Markdown. Dokumentasi utama berada di `README.md`, `docs/architecture.md`, `docs/methodology.md`, dan `docs/environments.md`.

Risiko: beberapa angka tambahan hanya tersedia sebagai screenshot, bukan teks yang bisa diparse langsung. Untuk itu dokumen hasil membedakan angka utama dari teks `.docx` dan catatan visual dari screenshot.
