# Math Platform

Platform belajar matematika dari **Dasar → Menengah → Lanjut → Expert**, dengan
jenjang Expert mencakup pengantar **pemrograman gaya Mathematica** lewat
Playground evaluasi ekspresi yang aman.

- **Backend:** Go + [Fiber](https://gofiber.io) v2, MySQL (via GORM), JWT auth
- **Frontend:** Nuxt 4 + Tailwind CSS v4, SSR
- **Deploy:** Docker & Docker Compose (dev dengan hot-reload, prod multi-stage minimal)

---

## 1. Struktur Proyek

```
math-platform/
├── backend/                 Go + Fiber API
│   ├── cmd/api/              entrypoint server
│   ├── cmd/seed/             entrypoint seeding admin + course contoh
│   ├── internal/
│   │   ├── config/           baca environment variable
│   │   ├── database/         koneksi MySQL + migration runner (go:embed)
│   │   ├── models/           struct GORM
│   │   ├── repository/       akses data (semua query terparameterisasi)
│   │   ├── services/         logika bisnis (auth, course, upload, playground)
│   │   ├── services/mathengine/  parser+evaluator ekspresi matematika (aman)
│   │   ├── handlers/         HTTP handler
│   │   ├── middleware/       auth, security headers, rate limit, validator
│   │   └── router/           pendaftaran seluruh route
│   ├── Dockerfile.dev / Dockerfile.prod
│   └── .env.example
├── frontend/                 Nuxt 4 + Tailwind v4
│   └── app/
│       ├── pages/             semua halaman (routing berbasis file)
│       ├── components/        ui/ layout/ course/ playground/ markdown/
│       ├── composables/       useAuth, useApi
│       ├── middleware/        auth.ts, admin.ts (route guard)
│       └── assets/css/        design tokens & style
│   ├── Dockerfile.dev / Dockerfile.prod
│   └── .env.example
├── nginx/nginx.conf          reverse proxy (khusus production)
├── docker-compose.dev.yml
├── docker-compose.prod.yml
└── .env.example               dipakai docker-compose (root)
```

---

## 2. Menjalankan (Development)

Prasyarat: Docker & Docker Compose.

```bash
cp .env.example .env
# buka .env, isi minimal: JWT_ACCESS_SECRET, JWT_REFRESH_SECRET,
# SEED_ADMIN_PASSWORD (boleh pakai nilai contoh untuk dev lokal)

docker compose -f docker-compose.dev.yml up --build
```

Setelah MySQL sehat (health check lulus) dan backend selesai migrasi otomatis,
buat akun admin + 3 course contoh (sekali saja):

```bash
docker compose -f docker-compose.dev.yml --profile seed run --rm seed
```

Akses:
| Layanan | URL |
|---|---|
| Frontend | http://localhost:3000 |
| Backend API | http://localhost:8080/api/v1 |
| Health check | http://localhost:8080/health |
| Adminer (DB UI) | http://localhost:8081 |

Login admin memakai `SEED_ADMIN_EMAIL` / `SEED_ADMIN_PASSWORD` dari `.env` Anda.

Source code backend & frontend di-*mount* sebagai volume — perubahan file
langsung ter-*hot-reload* tanpa rebuild image.

---

## 3. Menjalankan (Production)

```bash
cp .env.example .env
# WAJIB: ganti SEMUA secret (JWT_*, MYSQL_*_PASSWORD, SEED_ADMIN_PASSWORD)
# dengan nilai acak & kuat, mis: openssl rand -base64 48
# WAJIB: set FRONTEND_URL, ALLOWED_ORIGINS, NUXT_PUBLIC_API_BASE ke domain asli Anda

docker compose -f docker-compose.prod.yml up -d --build
docker compose -f docker-compose.prod.yml --profile seed run --rm seed
```

Hanya **nginx** yang membuka port ke luar (80, siap diaktifkan 443 setelah
pasang sertifikat TLS — lihat komentar di `docker-compose.prod.yml` &
`nginx/nginx.conf`). MySQL, backend, dan frontend Nuxt semuanya **tidak**
ter-*expose* ke host/internet, hanya bisa saling bicara lewat jaringan
Docker internal.

### Mengaktifkan HTTPS

1. Taruh sertifikat di `nginx/certs/` (mis. dari Let's Encrypt/certbot).
2. Tambahkan `server { listen 443 ssl; ... }` di `nginx/nginx.conf` sesuai
   kebutuhan Anda, lalu buka komentar baris `- "443:443"` dan volume
   `./nginx/certs` di `docker-compose.prod.yml`.
3. `docker compose -f docker-compose.prod.yml up -d --build nginx`

---

## 4. Ringkasan Keamanan Backend

| Ancaman | Mitigasi |
|---|---|
| **SQL Injection** | Seluruh query lewat GORM dengan parameter binding (`?`); tidak ada `fmt.Sprintf` ke SQL di mana pun. |
| **LFI (Local File Inclusion)** | File statis disajikan lewat `filesystem` middleware yang di-*scope* ketat ke folder upload; tidak ada endpoint yang membaca path dari input user. |
| **Upload bypass** | Tipe file divalidasi lewat *content-sniffing* (`http.DetectContentType`), bukan ekstensi/Content-Type klaim client; nama file disimpan sebagai UUID acak, bukan nama asli. |
| **RCE (Remote Code Execution)** | Playground **tidak** memakai `eval()`/shell-out ke interpreter lain — evaluator ekspresi matematika ditulis sendiri (lexer → parser → evaluator) dengan tata bahasa tertutup (tanpa loop/assignment/akses OS), sehingga secara struktural tidak mungkin mengeksekusi kode arbitrer. Dilengkapi batas panjang ekspresi, kedalaman parsing, dan timeout. |
| **XSS** | Materi disimpan & dirender sebagai Markdown dengan `html:false` (tag HTML mentah di-*escape*, bukan dieksekusi) + sanitasi HTML di backend (bluemonday) sebagai lapis tambahan; CSP header ketat; Vue meng-escape interpolasi secara default. |
| **CSRF** | Refresh token disimpan di cookie `httpOnly` + `SameSite=Strict`; access token dikirim lewat header `Authorization` (tidak otomatis terkirim cross-site oleh browser). |
| **Brute force / credential stuffing** | Rate limiting berlapis: global, khusus endpoint auth, khusus playground — di level aplikasi (Fiber) *dan* di level nginx (production). |
| **User enumeration** | Pesan error login sama persis untuk "email tidak ada" maupun "password salah"; delay bcrypt tetap dijalankan walau email tidak ditemukan (mitigasi timing attack). |
| **Privilege escalation** | Otorisasi role (`student`/`admin`) selalu ditegakkan ulang di backend lewat middleware, bukan hanya disembunyikan di UI. Admin tidak bisa mencabut role admin dari akun sendiri (mencegah lockout). |
| **Kebocoran info internal** | Error handler global hanya mengirim pesan generik ke client; detail asli hanya masuk log server. Header `Server` dikosongkan. |
| **Container security (prod)** | Backend production berjalan di atas image **distroless nonroot** (tidak ada shell/package manager di image final). MySQL & backend tidak pernah di-*expose* langsung ke internet. |

**Catatan jujur:** tidak ada sistem yang 100% aman. Daftar di atas adalah
mitigasi utama yang sudah diimplementasikan dan diuji, bukan jaminan mutlak.
Selalu lakukan review keamanan tambahan (mis. `npm audit`, `govulncheck`,
pentest) sebelum benar-benar go-live dengan data pengguna nyata.

**Advisory dependency yang diketahui:** `npm audit` melaporkan beberapa
kerentanan *high* pada `archiver`/`brace-expansion`/`minimatch` — ini adalah
dependency **build-time** dari Nitro (dipakai untuk membuat arsip saat
build), bukan kode yang berjalan di jalur request runtime aplikasi. Tetap
disarankan menjalankan `npm audit` secara berkala dan meng-update begitu
upstream Nuxt/Nitro merilis perbaikan.

---

## 5. Playground Matematika — Cakupan & Batasan

Playground **bukan** pengganti penuh Mathematica/Wolfram Language — melainkan
subset aman untuk latihan:

**Didukung:**
- Evaluasi ekspresi: `+ - * / % ^`, tanda kurung, fungsi (`sin`, `cos`, `tan`,
  `sqrt`, `ln`, `log`, `factorial`, `abs`, `floor`, `ceil`, `round`, dll),
  konstanta (`pi`, `e`), satu variabel bebas (`x`)
- Turunan numerik (metode *central difference*)
- Integral tentu numerik (aturan Simpson)
- Plot fungsi `f(x)` pada rentang tertentu

**Tidak didukung** (di luar cakupan proyek ini secara sengaja, demi keamanan
& kesederhanaan): komputasi simbolik penuh (`Simplify`, `Solve` simbolik,
`D[]`/`Integrate[]` simbolik), pendefinisian fungsi/variabel kustom, loop,
dan segala bentuk eksekusi kode umum.

Materi tutorial "Pemrograman Gaya Mathematica" (seed data) menjelaskan
perbedaan ini secara eksplisit ke pengguna.

---

## 6. Variabel Environment Penting

Lihat `.env.example` (root), `backend/.env.example`, dan
`frontend/.env.example` untuk daftar lengkap beserta penjelasannya. Yang
**wajib** diganti sebelum production:

- `JWT_ACCESS_SECRET`, `JWT_REFRESH_SECRET` — string acak ≥32 karakter
- `MYSQL_ROOT_PASSWORD`, `MYSQL_PASSWORD` — password kuat & unik
- `SEED_ADMIN_PASSWORD` — password admin awal
- `FRONTEND_URL`, `ALLOWED_ORIGINS`, `NUXT_PUBLIC_API_BASE` — domain asli Anda

---

## 7. Menambah Materi (Tanpa Coding)

1. Login sebagai admin → menu **Panel Admin**.
2. Buat **Course** baru (judul, deskripsi, level, status terbit).
3. Masuk ke **Kelola** course → tambah **Modul** → tambah **Materi**.
4. Isi materi dalam format Markdown; rumus matematika didukung lewat LaTeX:
   - Inline: `$x^2 + 1$`
   - Blok: `$$\int_0^1 x^2\,dx$$`
5. Tandai materi sebagai **Gratis** jika ingin bisa diakses tanpa login
   (halaman *preview* publik).

---

## 8. Pengembangan Tanpa Docker (opsional)

**Backend** (butuh Go ≥1.22 & MySQL berjalan lokal):
```bash
cd backend
cp .env.example .env   # sesuaikan DB_HOST=localhost dst.
go mod download
go run ./cmd/api
go run ./cmd/seed      # sekali, untuk admin + course contoh
```

**Frontend** (butuh Node ≥20):
```bash
cd frontend
cp .env.example .env
npm install --legacy-peer-deps
npm run dev
```

> Catatan: `--legacy-peer-deps` dipakai untuk menghindari bug resolver npm
> (arborist) yang muncul pada kombinasi peer-dependency tertentu di
> ekosistem saat ini — bukan pelonggaran keamanan, hanya strategi resolusi
> dependency graph.

---

## 9. Lisensi

Proyek starter ini dibangun khusus untuk Anda — silakan disesuaikan,
di-*rebrand*, dan dikembangkan bebas sesuai kebutuhan.
