<script setup lang="ts">
definePageMeta({ middleware: 'admin' })

interface UserRow {
  id: number
  name: string
  email: string
  role: 'student' | 'admin'
  is_active: boolean
  created_at: string
}

const { request } = useApi()
const { user: currentUser } = useAuth()

const { data: usersRes, refresh } = await useAsyncData('admin-users', () =>
  request<{ data: UserRow[] }>('/admin/users'),
)
const users = computed(() => usersRes.value?.data ?? [])

async function toggleRole(u: UserRow) {
  const newRole = u.role === 'admin' ? 'student' : 'admin'
  if (!confirm(`Ubah role ${u.name} menjadi "${newRole}"?`)) return
  await request(`/admin/users/${u.id}/role`, { method: 'PATCH', body: { role: newRole } })
  await refresh()
}
</script>

<template>
  <div class="mx-auto max-w-4xl px-4 py-10 sm:px-6">
    <NuxtLink to="/admin" class="text-sm font-medium text-ink-light hover:text-ink">← Panel Admin</NuxtLink>
    <h1 class="mt-4 font-display text-2xl font-semibold text-ink">Kelola Pengguna</h1>

    <div class="mt-6 overflow-x-auto card-base">
      <table class="w-full text-sm">
        <thead class="bg-paper-dark/60 text-left text-ink-light">
          <tr>
            <th class="px-4 py-2.5 font-medium">Nama</th>
            <th class="px-4 py-2.5 font-medium">Email</th>
            <th class="px-4 py-2.5 font-medium">Role</th>
            <th class="px-4 py-2.5 font-medium">Aksi</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="u in users" :key="u.id" class="border-t border-ink/10">
            <td class="px-4 py-3 font-medium text-ink">{{ u.name }}</td>
            <td class="px-4 py-3 text-ink-light">{{ u.email }}</td>
            <td class="px-4 py-3">
              <span class="rounded-full px-2 py-0.5 text-xs font-semibold" :class="u.role === 'admin' ? 'bg-ink text-white' : 'bg-paper-dark text-ink-light'">
                {{ u.role }}
              </span>
            </td>
            <td class="px-4 py-3">
              <button
                class="text-graph-dark hover:underline disabled:cursor-not-allowed disabled:text-ink-light disabled:no-underline"
                :disabled="u.id === currentUser?.id"
                :title="u.id === currentUser?.id ? 'Tidak bisa mengubah role akun sendiri' : ''"
                @click="toggleRole(u)"
              >
                {{ u.role === 'admin' ? 'Jadikan Student' : 'Jadikan Admin' }}
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
