<script setup lang="ts">
definePageMeta({ middleware: 'admin' })

interface Course {
  id: number
  slug: string
  title: string
  description: string
  level: 'dasar' | 'menengah' | 'lanjut' | 'expert'
  published: boolean
  order_index: number
}

const { request } = useApi()

const { data: coursesRes, refresh } = await useAsyncData('admin-courses', () =>
  request<{ data: Course[] }>('/admin/courses'),
)
const courses = computed(() => coursesRes.value?.data ?? [])

const showForm = ref(false)
const form = reactive({ title: '', description: '', level: 'dasar' as Course['level'], published: false, order_index: 0 })
const submitting = ref(false)
const errorMsg = ref('')

async function createCourse() {
  errorMsg.value = ''
  submitting.value = true
  try {
    await request('/admin/courses', { method: 'POST', body: form })
    form.title = ''
    form.description = ''
    form.level = 'dasar'
    form.published = false
    showForm.value = false
    await refresh()
  } catch (err: any) {
    errorMsg.value = getApiErrorMessage(err, 'Gagal membuat course')
  } finally {
    submitting.value = false
  }
}

async function togglePublish(c: Course) {
  await request(`/admin/courses/${c.id}`, {
    method: 'PUT',
    body: {
      title: c.title,
      description: c.description,
      level: c.level,
      published: !c.published,
      order_index: c.order_index,
    },
  })
  await refresh()
}

async function deleteCourse(c: Course) {
  if (!confirm(`Hapus course "${c.title}"? Semua modul & materi di dalamnya ikut terhapus.`)) return
  await request(`/admin/courses/${c.id}`, { method: 'DELETE' })
  await refresh()
}
</script>

<template>
  <div class="mx-auto max-w-5xl px-4 py-10 sm:px-6">
    <div class="flex items-center justify-between">
      <div>
        <h1 class="font-display text-2xl font-semibold text-ink">Panel Admin</h1>
        <p class="mt-1 text-ink-light">Kelola course, modul, dan materi.</p>
      </div>
      <div class="flex gap-2">
        <NuxtLink to="/admin/users" class="btn-secondary">Kelola Pengguna</NuxtLink>
        <button class="btn-primary" @click="showForm = !showForm">{{ showForm ? 'Batal' : '+ Course Baru' }}</button>
      </div>
    </div>

    <form v-if="showForm" class="card-base mt-6 space-y-3 p-5" @submit.prevent="createCourse">
      <div>
        <label class="mb-1 block text-sm font-medium text-ink">Judul</label>
        <input v-model="form.title" required class="input-base" placeholder="mis. Aljabar Dasar" />
      </div>
      <div>
        <label class="mb-1 block text-sm font-medium text-ink">Deskripsi</label>
        <textarea v-model="form.description" rows="3" class="input-base" />
      </div>
      <div class="flex gap-4">
        <div>
          <label class="mb-1 block text-sm font-medium text-ink">Level</label>
          <select v-model="form.level" class="input-base">
            <option value="dasar">Dasar</option>
            <option value="menengah">Menengah</option>
            <option value="lanjut">Lanjut</option>
            <option value="expert">Expert</option>
          </select>
        </div>
        <label class="flex items-center gap-2 self-end pb-2 text-sm text-ink">
          <input v-model="form.published" type="checkbox" class="rounded border-ink/30" />
          Terbitkan langsung
        </label>
      </div>
      <p v-if="errorMsg" class="rounded-md bg-danger/10 px-3 py-2 text-sm text-danger">{{ errorMsg }}</p>
      <button type="submit" class="btn-primary" :disabled="submitting">
        {{ submitting ? 'Menyimpan...' : 'Buat Course' }}
      </button>
    </form>

    <div class="mt-6 overflow-x-auto card-base">
      <table class="w-full text-sm">
        <thead class="bg-paper-dark/60 text-left text-ink-light">
          <tr>
            <th class="px-4 py-2.5 font-medium">Judul</th>
            <th class="px-4 py-2.5 font-medium">Level</th>
            <th class="px-4 py-2.5 font-medium">Status</th>
            <th class="px-4 py-2.5 font-medium">Aksi</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in courses" :key="c.id" class="border-t border-ink/10">
            <td class="px-4 py-3 font-medium text-ink">{{ c.title }}</td>
            <td class="px-4 py-3"><LevelBadge :level="c.level" /></td>
            <td class="px-4 py-3">
              <span :class="c.published ? 'text-success' : 'text-ink-light'">
                {{ c.published ? 'Terbit' : 'Draft' }}
              </span>
            </td>
            <td class="px-4 py-3">
              <div class="flex gap-3">
                <NuxtLink :to="`/admin/courses/${c.id}`" class="font-medium text-graph-dark hover:underline">Kelola</NuxtLink>
                <button class="text-ink-light hover:text-ink" @click="togglePublish(c)">
                  {{ c.published ? 'Batalkan Terbit' : 'Terbitkan' }}
                </button>
                <button class="text-danger hover:underline" @click="deleteCourse(c)">Hapus</button>
              </div>
            </td>
          </tr>
          <tr v-if="!courses.length">
            <td colspan="4" class="px-4 py-6 text-center text-ink-light">Belum ada course. Buat yang pertama!</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
