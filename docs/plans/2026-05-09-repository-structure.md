# Repository Structure Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Susun ulang repository backend benchmark agar sesuai struktur target dan memiliki dokumentasi hasil benchmark.

**Architecture:** Source code tiap framework tetap di folder masing-masing. Infrastruktur Docker tetap di `infrastructure/`, aset benchmark mentah masuk `assets/benchmark/raw/`, gambar ekstraksi masuk `assets/benchmark/images/`, dan hasil analisis masuk `benchmark/`.

**Tech Stack:** Fastify, Go Fiber, Rust Axum, PostgreSQL, Redis, Docker Compose, autocannon, Markdown.

---

### Task 1: Struktur Folder dan Aset

**Files:**
- Create: `assets/benchmark/raw/`
- Create: `assets/benchmark/images/`
- Modify: move benchmark `.docx` and `.pdf`
- Modify: move `reset-products.sql`

**Steps:**
1. Buat folder target.
2. Pindahkan dokumen mentah ke `assets/benchmark/raw/`.
3. Pindahkan SQL reset ke `benchmark/reset-products.sql`.
4. Ekstrak media `.docx` ke `assets/benchmark/images/`.

### Task 2: Dokumentasi Benchmark

**Files:**
- Create: `benchmark/benchmark-results.md`
- Create: `benchmark/benchmark-commands.md`

**Steps:**
1. Parse teks `.docx`.
2. Hitung estimasi RPS dari total request dan durasi.
3. Tulis command benchmark per framework.
4. Tulis ringkasan hasil dan mapping screenshot.

### Task 3: Dokumentasi Repo

**Files:**
- Create: `README.md`
- Create: `docs/architecture.md`
- Create: `docs/methodology.md`
- Create: `docs/environments.md`

**Steps:**
1. Tulis cara menjalankan infrastructure.
2. Tulis cara menjalankan tiga backend.
3. Dokumentasikan endpoint dan data flow.
4. Dokumentasikan environment dari screenshot.

### Task 4: Hygiene Repository

**Files:**
- Create: `.gitignore`
- Create: `fastify-bench/ecosystem.config.js`
- Create: `.gitkeep` di folder infrastructure kosong.

**Steps:**
1. Ignore dependency dan build output.
2. Tambahkan PM2 config Fastify sesuai struktur target.
3. Tambahkan placeholder agar folder kosong tetap terlihat di git.
