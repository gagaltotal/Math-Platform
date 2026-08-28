<script setup lang="ts">
const props = defineProps<{ error: { statusCode: number; statusMessage?: string } }>()

function goHome() {
  clearError({ redirect: '/' })
}
</script>

<template>
  <div class="mx-auto flex min-h-[70vh] max-w-md flex-col items-center justify-center px-4 text-center">
    <p class="font-mono text-sm text-amber-dark">Error {{ error.statusCode }}</p>
    <h1 class="mt-2 font-display text-2xl font-semibold text-ink">
      {{ error.statusCode === 404 ? 'Halaman tidak ditemukan' : 'Terjadi kesalahan' }}
    </h1>
    <p class="mt-2 text-ink-light">{{ error.statusMessage || 'Silakan kembali ke beranda.' }}</p>
    <button class="btn-primary mt-6" @click="goHome">Kembali ke Beranda</button>
  </div>
</template>
