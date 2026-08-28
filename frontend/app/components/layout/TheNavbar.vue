<script setup lang="ts">
const { user, isAuthenticated, isAdmin, logout } = useAuth()
const mobileOpen = ref(false)
const userMenuOpen = ref(false)

async function handleLogout() {
  await logout()
  userMenuOpen.value = false
  await navigateTo('/')
}

const navLinks = [
  { to: '/courses', label: 'Materi' },
  { to: '/playground', label: 'Playground' },
]
</script>

<template>
  <header class="sticky top-0 z-40 border-b border-ink/10 bg-paper/90 backdrop-blur">
    <nav class="mx-auto flex max-w-6xl items-center justify-between px-4 py-3 sm:px-6">
      <NuxtLink to="/" class="flex items-center gap-2 font-display text-lg font-semibold text-ink">
        <span
          class="flex h-8 w-8 items-center justify-center rounded-md bg-ink font-mono text-sm font-bold text-amber"
          >∑</span
        >
        Math Platform
      </NuxtLink>

      <div class="hidden items-center gap-6 md:flex">
        <NuxtLink
          v-for="link in navLinks"
          :key="link.to"
          :to="link.to"
          class="text-sm font-medium text-ink-light transition-colors hover:text-ink"
          active-class="!text-ink"
        >
          {{ link.label }}
        </NuxtLink>
      </div>

      <div class="hidden items-center gap-3 md:flex">
        <template v-if="isAuthenticated">
          <div class="relative">
            <button
              class="flex items-center gap-2 rounded-md px-2 py-1.5 text-sm font-medium text-ink hover:bg-paper-dark"
              @click="userMenuOpen = !userMenuOpen"
            >
              <span
                class="flex h-7 w-7 items-center justify-center rounded-full bg-graph/15 text-xs font-semibold text-graph-dark"
              >
                {{ user?.name?.charAt(0).toUpperCase() }}
              </span>
              {{ user?.name }}
              <svg width="14" height="14" viewBox="0 0 20 20" fill="none">
                <path d="M5 7.5L10 12.5L15 7.5" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" />
              </svg>
            </button>
            <div
              v-if="userMenuOpen"
              class="absolute right-0 mt-2 w-48 rounded-md border border-ink/10 bg-white py-1 shadow-lg"
              @mouseleave="userMenuOpen = false"
            >
              <NuxtLink
                to="/dashboard"
                class="block px-4 py-2 text-sm text-ink hover:bg-paper-dark"
                @click="userMenuOpen = false"
                >Dashboard</NuxtLink
              >
              <NuxtLink
                v-if="isAdmin"
                to="/admin"
                class="block px-4 py-2 text-sm text-ink hover:bg-paper-dark"
                @click="userMenuOpen = false"
                >Panel Admin</NuxtLink
              >
              <button
                class="block w-full px-4 py-2 text-left text-sm text-danger hover:bg-paper-dark"
                @click="handleLogout"
              >
                Keluar
              </button>
            </div>
          </div>
        </template>
        <template v-else>
          <NuxtLink to="/login" class="btn-secondary">Masuk</NuxtLink>
          <NuxtLink to="/register" class="btn-primary">Daftar Gratis</NuxtLink>
        </template>
      </div>

      <button class="md:hidden" aria-label="Buka menu" @click="mobileOpen = !mobileOpen">
        <svg width="24" height="24" viewBox="0 0 24 24" fill="none">
          <path
            d="M4 6h16M4 12h16M4 18h16"
            stroke="currentColor"
            stroke-width="1.8"
            stroke-linecap="round"
          />
        </svg>
      </button>
    </nav>

    <div v-if="mobileOpen" class="border-t border-ink/10 bg-paper px-4 py-3 md:hidden">
      <div class="flex flex-col gap-1">
        <NuxtLink
          v-for="link in navLinks"
          :key="link.to"
          :to="link.to"
          class="rounded-md px-3 py-2 text-sm font-medium text-ink hover:bg-paper-dark"
          @click="mobileOpen = false"
        >
          {{ link.label }}
        </NuxtLink>

        <template v-if="isAuthenticated">
          <NuxtLink
            to="/dashboard"
            class="rounded-md px-3 py-2 text-sm font-medium text-ink hover:bg-paper-dark"
            @click="mobileOpen = false"
            >Dashboard</NuxtLink
          >
          <NuxtLink
            v-if="isAdmin"
            to="/admin"
            class="rounded-md px-3 py-2 text-sm font-medium text-ink hover:bg-paper-dark"
            @click="mobileOpen = false"
            >Panel Admin</NuxtLink
          >
          <button
            class="rounded-md px-3 py-2 text-left text-sm font-medium text-danger hover:bg-paper-dark"
            @click="handleLogout"
          >
            Keluar
          </button>
        </template>
        <template v-else>
          <NuxtLink to="/login" class="rounded-md px-3 py-2 text-sm font-medium text-ink hover:bg-paper-dark" @click="mobileOpen = false"
            >Masuk</NuxtLink
          >
          <NuxtLink to="/register" class="rounded-md px-3 py-2 text-sm font-medium text-ink hover:bg-paper-dark" @click="mobileOpen = false"
            >Daftar Gratis</NuxtLink
          >
        </template>
      </div>
    </div>
  </header>
</template>
