<script setup lang="ts">
const { login } = useAuth()
const route = useRoute()

const email = ref('')
const password = ref('')
const loading = ref(false)
const errorMsg = ref('')

async function handleSubmit() {
  errorMsg.value = ''
  loading.value = true
  try {
    await login(email.value, password.value)
    const redirect = (route.query.redirect as string) || '/dashboard'
    await navigateTo(redirect)
  } catch (err: any) {
    errorMsg.value = getApiErrorMessage(err, 'Gagal login, periksa kembali email dan kata sandi Anda')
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
      <h1 class="font-display text-2xl font-semibold text-ink">Masuk ke akun Anda</h1>
      <p class="mt-1 text-sm text-ink-light">Lanjutkan progres belajar Anda.</p>

      <form class="mt-6 space-y-4" @submit.prevent="handleSubmit">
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
            autocomplete="current-password"
            class="input-base"
            placeholder="••••••••"
          />
        </div>

        <p v-if="errorMsg" class="rounded-md bg-danger/10 px-3 py-2 text-sm text-danger">{{ errorMsg }}</p>

        <button type="submit" class="btn-primary w-full" :disabled="loading">
          {{ loading ? 'Memproses...' : 'Masuk' }}
        </button>
      </form>

      <p class="mt-6 text-center text-sm text-ink-light">
        Belum punya akun?
        <NuxtLink to="/register" class="font-medium text-graph-dark hover:underline">Daftar gratis</NuxtLink>
      </p>
    </div>
  </div>
</template>
