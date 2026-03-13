# 🚀 Golang + Redis: Look-Aside Cache Implementation

Project ini adalah implementasi sistem *caching* menggunakan **Redis** pada bahasa pemrograman Go (Golang) dengan menerapkan pola **Look-Aside Cache** (Cache-Aside). Mengambil studi kasus pencarian katalog produk E-Commerce, project ini menstrukturkan kode menggunakan pendekatan **Clean Architecture** dan dilengkapi dengan **Unit Testing**.

### ✨ Fitur Utama
* **Look-Aside Cache Pattern:** Mengurangi beban database dengan menyimpan data yang sering diakses ke dalam memori Redis.
* **Clean Architecture:** Pemisahan *concern* yang jelas antara layer Domain, Repository, dan Usecase.
* **Dependency Injection:** Memudahkan *mocking* dan *testing*.
* **Unit Testing:** Pengujian *business logic* terisolasi menggunakan *manual mocking* tanpa koneksi database asli.

---

## 🤖 AI-Assisted Development / Prompt Engineering Log

Project ini dikembangkan sebagai bentuk eksplorasi integrasi antara **Software Engineering** dan **Generative AI**. Pendekatan ini bertujuan untuk mempercepat proses *scaffolding* arsitektur. 

Berikut adalah rekam jejak (*history*) *prompt* otentik yang saya gunakan secara bertahap selama proses *development*:

### Tahap 1: Setup Domain & Interface
*Fokus awal adalah merancang struktur domain dan kontrak (interface) utama untuk entitas bisnis secara independen.*

> **Prompt:**
> Bikinin project Golang baru buat implementasi Cache Redis pake Clean Architecture. Kasih contoh kasus e-commerce aja, misalnya nyari data Produk. 

### Tahap 2: Implementasi Data Access Layer (Repository)
*Mengimplementasikan layer infrastruktur, termasuk koneksi Redis dan mock database yang mensimulasikan latensi (delay) query aslinya.*

> **Prompt:**
> Sip, sekarang buatin implementasi repository-nya.

### Tahap 3: Merangkai Business Logic (Usecase)
*Membangun alur logika utama, di mana pola Look-Aside dieksekusi (cek Redis -> jika kosong, query DB -> simpan hasil ke Redis).*

> **Prompt:**
> Lanjut bikin logic utamanya di folder `usecase/product_usecase.go`. 

### Tahap 4: Unit Testing
*Memastikan reliabilitas kode dengan merancang Unit Test secara terisolasi untuk menguji behavior sistem cache.*

> **Prompt:**
> kita wajib bikin unit test-nya nih, tolong buatin untuk unit test nya

### Tahap 5: Skenario Simulasi & Composition Root
*Menyusun `main.go` (Wiring) dan membuat skenario CLI agar performa antara Cache Miss dan Cache Hit dapat diamati secara real-time.*

> **Prompt:**
> Terakhir, buatin `main.go` di untuk jalanin demonya, bikin output terminalnya rapi ya biar gampang dibaca.

### Tahap 6: Pembuatan Documentation

> **Prompt:**
> Buatkan satu folder lagi yaitu documentation yang mana didalamnya terdapat docs.md yang berisi dokumentasi terkait sistem redis ini

---