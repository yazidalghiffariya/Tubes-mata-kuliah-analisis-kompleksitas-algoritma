# Tugas Besar Analisis Kompleksitas Algoritma — Perbandingan LCS Iteratif vs Rekursif (Sekuens Protein)

Aplikasi web berbasis **Go 1.24**, **HTML5/CSS**, dan **Chart.js** untuk membandingkan kemiripan dua sekuens protein hasil translasi DNA (*3 basa = 1 kodon = 1 asam amino*) menggunakan algoritma **Longest Common Subsequence (LCS)** serta membandingkan performa *running time* antara pendekatan **Iteratif (Dynamic Programming)** dan **Rekursif Murni**.

## Dataset & Teknologi
- **Bahasa & Frontend:** Go `1.24` (`main.go`), HTML5 (`index.html`), CSS (`style.css`), Chart.js
- **Dataset DNA:** `human_data.txt`, `chimp_data.txt`, `dog_data.txt` (400 data per spesies = **1.200 data**, mencakup 7 famili gen kelas `0–6`)

## Ringkasan Kompleksitas Algoritma
| Algoritma | Pendekatan | Kompleksitas Waktu | Kompleksitas Ruang |
| :--- | :--- | :--- | :--- |
| `lcsIteratif` | Dynamic Programming 2 baris (`prev` & `curr`) | Best = Worst = Avg: **$\Theta(m \cdot n)$** *(atau $\Theta(N^2)$ saat $n = m = N$)* | **$\Theta(m)$** |
| `lcsRekursif` | Rekursif murni (batas aman web `N ≤ 15`) | Best: **$\Theta(n)$** · Worst: **$O(2^{n+m})$** *(atau $O(4^n)$ saat $n = m$)* | **$O(n + m)$** (*call stack*) |

## Cara Menjalankan
1. Pastikan Go `1.24` sudah terpasang.
2. Buka terminal di folder proyek ini, lalu jalankan:
   ```bash
   go run .
   ```
3. Buka browser dan akses `http://localhost:8081`.
