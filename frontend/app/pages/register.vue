<script setup lang="ts">
const { register } = useAuth()

const name = ref('')
const email = ref('')
const password = ref('')
const confirmPassword = ref('')
const loading = ref(false)
const errorMsg = ref('')
const successMsg = ref('')

async function handleSubmit() {
  errorMsg.value = ''
  successMsg.value = ''

  if (password.value !== confirmPassword.value) {
    errorMsg.value = 'Konfirmasi kata sandi tidak cocok'
    return
  }
  if (password.value.length < 8) {
    errorMsg.value = 'Kata sandi minimal 8 karakter'
    return
  }

  loading.value = true
  try {
    await register(name.value, email.value, password.value)
    successMsg.value = 'Akun berhasil dibuat! Mengalihkan ke halaman login...'
    setTimeout(() => navigateTo('/login'), 1200)
  } catch (err: any) {
    errorMsg.value = getApiErrorMessage(err, 'Gagal membuat akun, silakan coba lagi')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="mx-auto flex min-h-[80vh] max-w-md flex-col justify-center px-4 py-12 sm:px-6">
    <div class="mb-6 text-center">
      <NuxtLink to="/" class="inline-flex items-center gap-2 font-display text-lg font-semibold text-ink">
        <span class="flex h-8 w-8 items-center justify-center rounded-md bg-ink font-mono text-sm font-bold text-amber">∑</span>
        Math Platform
      </NuxtLink>
    </div>

    <div class="card-base p-6 sm:p-8">
      <h1 class="font-display text-2xl font-semibold text-ink">Buat akun baru</h1>
      <p class="mt-1 text-sm text-ink-light">Gratis, dan bisa langsung mulai belajar.</p>

      <form class="mt-6 space-y-4" @submit.prevent="handleSubmit">
        <div>
          <label for="name" class="mb-1 block text-sm font-medium text-ink">Nama Lengkap</label>
          <input id="name" v-model="name" type="text" required minlength="2" class="input-base" placeholder="Nama Anda" />
        </div>
        <div>
          <label for="email" class="mb-1 block text-sm font-medium text-ink">Email</label>
          <input id="email" v-model="email" type="email" required autocomplete="email" class="input-base" placeholder="nama@email.com" />
        </div>
        <div>
          <label for="password" class="mb-1 block text-sm font-medium text-ink">Kata Sandi</label>
          <input
            id="password"
            v-model="password"
            type="password"
            required
            minlength="8"
            autocomplete="new-password"
            class="input-base"
            placeholder="Minimal 8 karakter"
          />
        </div>
        <div>
          <label for="confirmPassword" class="mb-1 block text-sm font-medium text-ink">Konfirmasi Kata Sandi</label>
          <input
            id="confirmPassword"
            v-model="confirmPassword"
            type="password"
            required
            autocomplete="new-password"
            class="input-base"
            placeholder="Ulangi kata sandi"
          />
        </div>

        <p v-if="errorMsg" class="rounded-md bg-danger/10 px-3 py-2 text-sm text-danger">{{ errorMsg }}</p>
        <p v-if="successMsg" class="rounded-md bg-success/10 px-3 py-2 text-sm text-success">{{ successMsg }}</p>

        <button type="submit" class="btn-primary w-full" :disabled="loading">
          {{ loading ? 'Memproses...' : 'Daftar' }}
        </button>
      </form>

      <p class="mt-6 text-center text-sm text-ink-light">
        Sudah punya akun?
        <NuxtLink to="/login" class="font-medium text-graph-dark hover:underline">Masuk</NuxtLink>
      </p>
    </div>
  </div>
</template>
