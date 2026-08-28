<script setup lang="ts">
definePageMeta({ middleware: 'auth' })

interface Course {
  id: number
  slug: string
  title: string
  description: string
  level: 'dasar' | 'menengah' | 'lanjut' | 'expert'
  cover_image_url?: string | null
}
interface Enrollment {
  id: number
  course_id: number
  enrolled_at: string
}
interface Progress {
  lesson_id: number
  completed: boolean
}

const { user } = useAuth()
const { request } = useApi()

const { data: coursesRes } = await useAsyncData('dash-courses', () => request<{ data: Course[] }>('/courses'))
const { data: enrollRes, refresh: refreshEnroll } = await useAsyncData('dash-enrollments', () =>
  request<{ data: Enrollment[] }>('/me/enrollments'),
)
const { data: progressRes } = await useAsyncData('dash-progress', () => request<{ data: Progress[] }>('/me/progress'))

const allCourses = computed(() => coursesRes.value?.data ?? [])
const enrollments = computed(() => enrollRes.value?.data ?? [])
const completedCount = computed(() => (progressRes.value?.data ?? []).filter((p) => p.completed).length)

const enrolledCourses = computed(() => {
  const ids = new Set(enrollments.value.map((e) => e.course_id))
  return allCourses.value.filter((c) => ids.has(c.id))
})
const otherCourses = computed(() => {
  const ids = new Set(enrollments.value.map((e) => e.course_id))
  return allCourses.value.filter((c) => !ids.has(c.id))
})

const enrolling = ref<number | null>(null)
async function enroll(courseId: number) {
  enrolling.value = courseId
  try {
    await request(`/courses/${courseId}/enroll`, { method: 'POST' })
    await refreshEnroll()
  } finally {
    enrolling.value = null
  }
}
</script>

<template>
  <div class="mx-auto max-w-6xl px-4 py-10 sm:px-6">
    <h1 class="font-display text-2xl font-semibold text-ink">Halo, {{ user?.name }} 👋</h1>
    <p class="mt-1 text-ink-light">Ini progres belajarmu sejauh ini.</p>

    <div class="mt-6 grid gap-4 sm:grid-cols-3">
      <div class="card-base p-5">
        <p class="text-sm text-ink-light">Course diikuti</p>
        <p class="mt-1 font-display text-3xl font-semibold text-ink">{{ enrolledCourses.length }}</p>
      </div>
      <div class="card-base p-5">
        <p class="text-sm text-ink-light">Materi selesai</p>
        <p class="mt-1 font-display text-3xl font-semibold text-ink">{{ completedCount }}</p>
      </div>
      <NuxtLink to="/playground" class="card-base flex flex-col justify-between p-5 hover:shadow-md">
        <p class="text-sm text-ink-light">Playground</p>
        <p class="mt-1 font-display text-lg font-semibold text-graph-dark">Buka Playground →</p>
      </NuxtLink>
    </div>

    <section class="mt-10">
      <h2 class="font-display text-xl font-semibold text-ink">Course yang diikuti</h2>
      <div v-if="enrolledCourses.length" class="mt-4 grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
        <CourseCard v-for="c in enrolledCourses" :key="c.id" :course="c" />
      </div>
      <p v-else class="mt-4 text-ink-light">Kamu belum mengikuti course apa pun. Yuk mulai dari daftar di bawah.</p>
    </section>

    <section v-if="otherCourses.length" class="mt-10">
      <h2 class="font-display text-xl font-semibold text-ink">Jelajahi materi lain</h2>
      <div class="mt-4 grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
        <div v-for="c in otherCourses" :key="c.id" class="relative">
          <CourseCard :course="c" />
          <button
            class="btn-accent absolute right-3 top-3 !px-3 !py-1.5 text-xs"
            :disabled="enrolling === c.id"
            @click.prevent="enroll(c.id)"
          >
            {{ enrolling === c.id ? '...' : '+ Ikuti' }}
          </button>
        </div>
      </div>
    </section>
  </div>
</template>
