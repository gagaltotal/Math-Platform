<template>
  <footer class="border-t border-ink/10 bg-paper-dark/40">
    <div class="mx-auto max-w-6xl px-4 py-10 sm:px-6">
      <div class="flex flex-col items-start justify-between gap-6 md:flex-row md:items-center">
        <div>
          <div class="flex items-center gap-2 font-display text-lg font-semibold text-ink">
            <span class="flex h-7 w-7 items-center justify-center rounded-md bg-ink font-mono text-xs font-bold text-amber">∑</span>
            Math Platform
          </div>
          <p class="mt-2 max-w-sm text-sm text-ink-light">
            Belajar matematika dari dasar hingga expert, dilengkapi playground
            evaluasi ekspresi bergaya notebook Mathematica.
          </p>
        </div>
        <div class="flex gap-8 text-sm">
          <div>
            <p class="mb-2 font-semibold text-ink">Belajar</p>
            <ul class="space-y-1.5 text-ink-light">
              <li><NuxtLink to="/courses" class="hover:text-ink">Semua Materi</NuxtLink></li>
              <li><NuxtLink to="/playground" class="hover:text-ink">Playground</NuxtLink></li>
            </ul>
          </div>
          <div>
            <p class="mb-2 font-semibold text-ink">Akun</p>
            <ul class="space-y-1.5 text-ink-light">
              <li><NuxtLink to="/login" class="hover:text-ink">Masuk</NuxtLink></li>
              <li><NuxtLink to="/register" class="hover:text-ink">Daftar</NuxtLink></li>
            </ul>
          </div>
        </div>
      </div>
      <p class="mt-8 border-t border-ink/10 pt-6 text-xs text-ink-light">
        © {{ new Date().getFullYear() }} Math Platform. Dibangun untuk belajar,
        bukan pengganti perangkat lunak Mathematica/Wolfram Language resmi.
      </p>
    </div>
  </footer>
</template>
