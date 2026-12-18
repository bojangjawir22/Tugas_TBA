# ⚙️ Proyek Deterministic Finite Automata (DFA)

> **Mata Kuliah:** Teori Bahasa dan Automata  
> **Program Studi:** Informatika — Fakultas Informatika  
> **Institusi:** Telkom University Surabaya (2026/2027)

Repository ini mendokumentasikan perancangan **Deterministic Finite Automata (DFA)** serta hasil pengujian tokenisasi pada file kode uji C++ berdasarkan laporan tugas proyek kelompok kami.

---

## 📄 Dokumen Laporan PDF

* [Laporan Tugas Proyek Deterministic Finite Automata (`laporan TBA.pdf`)](laporan/laporan%20TBA.pdf) 

---

## 👥 Tim Penyusun

* **Rozila Ramadhan Putra Hadi** — `108072530004`
* **Muhammad Azzam Adilla** — `108072500042`
* **Jalawira Bahari Sakti** — `108072500158`

---

## 🧩 Rancangan DFA Manual

### 1. DFA Variabel (`VAR`)
Diawali huruf atau `_`, lalu dapat diikuti huruf, digit, atau `_`.

### 2. DFA Integer (`INT_LIT`)
Terdiri dari rangkaian digit angka (`0–9`).

### 3. DFA AssignOp (`ASSIGN`)
Mengenali operator assignment (`=`).

### 4. DFA Arithop (`ARITH_OP`)
Mengenali operator aritmatika dasar (`+`, `-`, `*`, `/`).

### 5. DFA Delimiter
Mengenali tanda batas seperti tanda kurung (`LPAREN`, `RPAREN`) dan titik koma (`SEMI`).

---

## 📊 Output dan Hasil Pengujian

### ✅ File C++ yang Diterima

* **`valid1.cpp`**  
  Menghasilkan token `[VAR, ASSIGN, LPAREN, LPAREN, VAR, ARITH_OP, INT_LIT, RPAREN, ARITH_OP, VAR, RPAREN, SEMI]` karena seluruh token cocok dengan salah satu dari 5 DFA.
* **`valid2.cpp`**  
  Menghasilkan token `[VAR, ASSIGN, VAR, ARITH_OP, VAR, ARITH_OP, VAR, ARITH_OP, VAR, ARITH_OP, VAR, SEMI]` karena token identifier satu huruf dan operator aritmatika sesuai dengan DFA variabel dan operator aritmatika.
* **`valid3.cpp`**  
  Menghasilkan deretan token `VAR`, `ASSIGN`, `LPAREN`, `VAR`, `ARITH_OP`, `VAR`/`INT_LIT`, `RPAREN`, dan `SEMI` karena tiap token pada masing-masing statement valid secara individu (lexer tidak memeriksa urutan atau grammar antar statement).

### ❌ File C++ yang Ditolak (`Syntax Error`)

* **`error1.cpp`**  
  Gagal di awal karena diawali digit (`2`) pada posisi yang diharapkan berupa identifier/variabel; pemindaian langsung berhenti di token pertama yang gagal sehingga token berikutnya (seperti `3.14`) tidak sempat diperiksa.
* **`error2.cpp`**  
  Ditolak karena karakter `%` tidak terdapat pada DFA operator aritmatika (`+`, `-`, `*`, `/`) maupun DFA lainnya.
* **`error3.cpp`**  
  Ditolak karena identifier diawali digit (`9abc`) sehingga gagal di DFA variabel maupun DFA integer saat menemui huruf setelah digit.
```[cite: 9, 10, 11, 12, 13]

Setelah `laporan TBA_2.pdf` ter-upload di repo, tinggal tempel teks ini ke `README.md`, cek di tab **Preview** untuk memastikan link-nya mengarah ke file yang tepat, lalu klik **Commit changes**[cite: 2, 9].
