<script setup lang="ts">
interface Lesson {
  id: number
  title: string
  slug: string
  is_free_preview: boolean
  duration_minutes?: number | null
}
interface ModuleItem {
  id: number
  title: string
  lessons: Lesson[]
}
interface CourseDetail {
  id: number
  slug: string
  title: string
  description: string
  level: 'dasar' | 'menengah' | 'lanjut' | 'expert'
  cover_image_url?: string | null
  modules: ModuleItem[]
}
interface Progress {
  lesson_id: number
  completed: boolean
}

const route = useRoute()
const slug = route.params.slug as string
const { request } = useApi()
const { isAuthenticated } = useAuth()

const { data: courseRes, error } = await useAsyncData(`course-${slug}`, () =>
  request<{ data: CourseDetail }>(`/courses/${slug}`),
)

if (error.value) {
  throw createError({ statusCode: 404, statusMessage: 'Course tidak ditemukan' })
}

const course = computed(() => courseRes.value!.data)

const { data: progressRes } = await useAsyncData(
  `course-progress-${slug}`,
  () => (isAuthenticated.value ? request<{ data: Progress[] }>('/me/progress') : Promise.resolve(null)),
)
const completedLessonIds = computed(
  () => (progressRes.value?.data ?? []).filter((p) => p.completed).map((p) => p.lesson_id),
)

const enrolling = ref(false)
async function enroll() {
  enrolling.value = true
  try {
    await request(`/courses/${course.value.id}/enroll`, { method: 'POST' })
    await navigateTo('/dashboard')
  } finally {
    enrolling.value = false
  }
}

const totalLessons = computed(() => course.value.modules.reduce((acc, m) => acc + m.lessons.length, 0))
</script>

<template>
  <div class="mx-auto max-w-4xl px-4 py-10 sm:px-6">
    <NuxtLink to="/courses" class="text-sm font-medium text-ink-light hover:text-ink">← Semua Materi</NuxtLink>

    <div class="mt-4 flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
      <div>
        <LevelBadge :level="course.level" />
        <h1 class="mt-3 font-display text-3xl font-semibold text-ink">{{ course.title }}</h1>
        <p class="mt-2 max-w-2xl text-ink-light">{{ course.description }}</p>
        <p class="mt-3 text-sm text-ink-light">{{ course.modules.length }} modul · {{ totalLessons }} materi</p>
      </div>
      <button v-if="isAuthenticated" class="btn-primary shrink-0" :disabled="enrolling" @click="enroll">
        {{ enrolling ? 'Memproses...' : '+ Ikuti Course Ini' }}
      </button>
      <NuxtLink v-else to="/login" class="btn-primary shrink-0">Login untuk Mengikuti</NuxtLink>
    </div>

    <div class="mt-8">
      <ModuleAccordion :modules="course.modules" :course-slug="course.slug" :completed-lesson-ids="completedLessonIds" />
    </div>
  </div>
</template>
