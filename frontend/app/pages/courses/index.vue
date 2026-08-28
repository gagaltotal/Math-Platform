<script setup lang="ts">
interface Course {
  id: number
  slug: string
  title: string
  description: string
  level: 'dasar' | 'menengah' | 'lanjut' | 'expert'
  cover_image_url?: string | null
}

const { request } = useApi()
const activeLevel = ref<'' | 'dasar' | 'menengah' | 'lanjut' | 'expert'>('')

const { data: coursesRes, pending } = await useAsyncData(
  () => `courses-${activeLevel.value}`,
  () => request<{ data: Course[] }>('/courses', { query: activeLevel.value ? { level: activeLevel.value } : {} }),
  { watch: [activeLevel] },
)
const courses = computed(() => coursesRes.value?.data ?? [])

const levels: { value: typeof activeLevel.value; label: string }[] = [
  { value: '', label: 'Semua' },
  { value: 'dasar', label: 'Dasar' },
  { value: 'menengah', label: 'Menengah' },
  { value: 'lanjut', label: 'Lanjut' },
  { value: 'expert', label: 'Expert' },
]
</script>

<template>
  <div class="mx-auto max-w-6xl px-4 py-10 sm:px-6">
    <h1 class="font-display text-3xl font-semibold text-ink">Semua Materi</h1>
    <p class="mt-1 text-ink-light">Pilih jenjang yang sesuai dengan kemampuanmu saat ini.</p>

    <div class="mt-6 flex flex-wrap gap-2">
      <button
        v-for="lvl in levels"
        :key="lvl.value"
        class="rounded-full px-4 py-1.5 text-sm font-medium transition-colors"
        :class="activeLevel === lvl.value ? 'bg-ink text-white' : 'bg-paper-dark text-ink-light hover:bg-ink/10'"
        @click="activeLevel = lvl.value"
      >
        {{ lvl.label }}
      </button>
    </div>

    <div v-if="pending" class="mt-10 text-ink-light">Memuat materi...</div>
    <div v-else-if="courses.length" class="mt-8 grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
      <CourseCard v-for="c in courses" :key="c.id" :course="c" />
    </div>
    <p v-else class="mt-10 text-ink-light">Belum ada materi untuk jenjang ini.</p>
  </div>
</template>
