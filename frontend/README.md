# Math Platform — Frontend

Nuxt 4 + Tailwind CSS v4. Lihat README.md di root proyek untuk dokumentasi
lengkap (cara menjalankan lewat Docker, ringkasan keamanan, dll).

## Pengembangan lokal tanpa Docker

```bash
cp .env.example .env
npm install --legacy-peer-deps
npm run dev
```

Buka http://localhost:3000 — pastikan backend juga berjalan di
http://localhost:8080 (lihat ../backend/README di root proyek utama).

## Build production

```bash
npm run build
node .output/server/index.mjs
```
