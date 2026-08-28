// https://nuxt.com/docs/api/configuration/nuxt-config
import tailwindcss from '@tailwindcss/vite'

export default defineNuxtConfig({
  compatibilityDate: '2025-07-15',
  devtools: { enabled: true },

  css: ['~/assets/css/main.css'],

  vite: {
    plugins: [tailwindcss()],
  },

  // runtimeConfig.public.apiBase dibaca di composables/useApi.ts. Nilai
  // default di sini HANYA untuk development; di production WAJIB
  // di-override lewat environment variable NUXT_PUBLIC_API_BASE (lihat
  // docker-compose.prod.yml) supaya tidak pernah ada URL backend internal
  // yang ter-hardcode ke dalam bundle JS publik.
  runtimeConfig: {
    public: {
      apiBase: process.env.NUXT_PUBLIC_API_BASE || 'http://localhost:8080/api/v1',
    },
  },

  app: {
    head: {
      title: 'Math Platform — Belajar Matematika dari Dasar hingga Expert',
      htmlAttrs: { lang: 'id' },
      meta: [
        { charset: 'utf-8' },
        { name: 'viewport', content: 'width=device-width, initial-scale=1' },
        {
          name: 'description',
          content:
            'Platform belajar matematika dari dasar sampai expert, dilengkapi playground evaluasi ekspresi bergaya Mathematica.',
        },
      ],
      link: [
        { rel: 'icon', type: 'image/x-icon', href: '/favicon.ico' },
        { rel: 'preconnect', href: 'https://fonts.googleapis.com' },
        { rel: 'preconnect', href: 'https://fonts.gstatic.com', crossorigin: '' },
        {
          rel: 'stylesheet',
          href: 'https://fonts.googleapis.com/css2?family=Fraunces:ital,opsz,wght@0,9..144,400;0,9..144,500;0,9..144,600;0,9..144,700;1,9..144,500&family=Inter:wght@400;500;600;700&family=JetBrains+Mono:wght@400;500;600&display=swap',
        },
      ],
    },
  },

  // Security headers dasar di level Nitro (lapisan tambahan di luar yang
  // sudah diset backend Fiber untuk API — ini menutup jalur langsung ke
  // halaman HTML yang dirender Nuxt/Nitro sendiri).
  routeRules: {
    '/**': {
      headers: {
        'X-Frame-Options': 'DENY',
        'X-Content-Type-Options': 'nosniff',
        'Referrer-Policy': 'strict-origin-when-cross-origin',
        'Permissions-Policy': 'geolocation=(), microphone=(), camera=()',
      },
    },
  },

  nitro: {
    compressPublicAssets: true,
  },

  typescript: {
    strict: true,
  },
})
