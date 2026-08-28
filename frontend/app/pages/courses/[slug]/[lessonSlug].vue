<script setup lang="ts">
interface Lesson {
  id: number
  title: string
  slug: string
  content_markdown: string
  is_free_preview: boolean
}
interface LessonSummary {
  id: number
  title: string
  slug: string
  is_free_preview: boolean
}
interface ModuleItem {
  id: number
  title: string
  lessons: LessonSummary[]
}
interface CourseDetail {
  id: number
  slug: string
  title: string
  modules: ModuleItem[]
}
interface Progress {
  lesson_id: number
  completed: boolean
}

const route = useRoute()
const courseSlug = route.params.slug as string
const lessonSlug = route.params.lessonSlug as string
const { request } = useApi()
const { isAuthenticated } = useAuth()

const { data: courseRes } = await useAsyncData(`course-${courseSlug}`, () =>
  request<{ data: CourseDetail }>(`/courses/${courseSlug}`),
)
const course = computed(() => courseRes.value?.data)

const {
  data: lessonRes,
  error: lessonError,
  refresh: refreshLesson,
} = await useAsyncData(`lesson-${courseSlug}-${lessonSlug}`, () =>
  request<{ data: Lesson }>(`/courses/${courseSlug}/lessons/${lessonSlug}`),
)
const lesson = computed(() => lessonRes.value?.data)
const isLocked = computed(() => (lessonError.value as any)?.response?.status === 401 || (lessonError.value as any)?.status === 401)

const { data: progressRes, refresh: refreshProgress } = await useAsyncData(
  `progress-${courseSlug}`,
  () => (isAuthenticated.value ? request<{ data: Progress[] }>('/me/progress') : Promise.resolve(null)),
)
const isCompleted = computed(() =>
  (progressRes.value?.data ?? []).some((p) => p.lesson_id === lesson.value?.id && p.completed),
)

const flatLessons = computed(() => {
  if (!course.value) return []
  return course.value.modules.flatMap((m) => m.lessons)
})
const currentIndex = computed(() => flatLessons.value.findIndex((l) => l.slug === lessonSlug))
const prevLesson = computed(() => (currentIndex.value > 0 ? flatLessons.value[currentIndex.value - 1] : null))
const nextLesson = computed(() =>
  currentIndex.value >= 0 && currentIndex.value < flatLessons.value.length - 1
    ? flatLessons.value[currentIndex.value + 1]
    : null,
)

const marking = ref(false)
async function markComplete() {
  if (!lesson.value) return
  marking.value = true
  try {
    await request(`/lessons/${lesson.value.id}/complete`, { method: 'POST' })
    await refreshProgress()
  } finally {
    marking.value = false
  }
}

watch(
  () => route.fullPath,
  () => {
    refreshLesson()
  },
)
</script>

<template>
  <div class="mx-auto max-w-3xl px-4 py-10 sm:px-6">
    <NuxtLink :to="`/courses/${courseSlug}`" class="text-sm font-medium text-ink-light hover:text-ink">
      ← {{ course?.title }}
    </NuxtLink>

    <div v-if="isLocked" class="mt-8 card-base p-8 text-center">
      <h1 class="font-display text-xl font-semibold text-ink">Materi ini terkunci</h1>
      <p class="mt-2 text-ink-light">Silakan login untuk membuka materi ini.</p>
      <NuxtLink to="/login" class="btn-primary mt-4 inline-flex">Masuk</NuxtLink>
    </div>

    <template v-else-if="lesson">
      <div class="mt-4 flex items-start justify-between gap-4">
        <h1 class="font-display text-3xl font-semibold text-ink">{{ lesson.title }}</h1>
        <button
          v-if="isAuthenticated"
          class="shrink-0 text-sm"
          :class="isCompleted ? 'btn-secondary' : 'btn-accent'"
          :disabled="marking"
          @click="markComplete"
        >
          {{ isCompleted ? '✓ Selesai' : marking ? 'Menyimpan...' : 'Tandai Selesai' }}
        </button>
      </div>

      <MarkdownRenderer :content="lesson.content_markdown" class="mt-6" />

      <div class="mt-10 flex items-center justify-between border-t border-ink/10 pt-6">
        <NuxtLink
          v-if="prevLesson"
          :to="`/courses/${courseSlug}/${prevLesson.slug}`"
          class="text-sm font-medium text-ink-light hover:text-ink"
        >
          ← {{ prevLesson.title }}
        </NuxtLink>
        <span v-else />
        <NuxtLink
          v-if="nextLesson"
          :to="`/courses/${courseSlug}/${nextLesson.slug}`"
          class="text-sm font-medium text-graph-dark hover:underline"
        >
          {{ nextLesson.title }} →
        </NuxtLink>
      </div>
    </template>
  </div>
</template>
