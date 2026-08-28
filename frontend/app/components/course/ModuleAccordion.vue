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

const props = defineProps<{
  modules: ModuleItem[]
  courseSlug: string
  completedLessonIds?: number[]
}>()

const { isAuthenticated } = useAuth()
const openIndex = ref(0)

function toggle(i: number) {
  openIndex.value = openIndex.value === i ? -1 : i
}

function isLocked(lesson: Lesson) {
  return !lesson.is_free_preview && !isAuthenticated.value
}

function isCompleted(lessonId: number) {
  return props.completedLessonIds?.includes(lessonId) ?? false
}
</script>

<template>
  <div class="space-y-3">
    <div v-for="(mod, i) in modules" :key="mod.id" class="card-base overflow-hidden">
      <button
        class="flex w-full items-center justify-between px-4 py-3 text-left"
        @click="toggle(i)"
      >
        <span class="font-display font-semibold text-ink">{{ mod.title }}</span>
        <svg
          width="18"
          height="18"
          viewBox="0 0 20 20"
          fill="none"
          class="shrink-0 text-ink-light transition-transform"
          :class="{ 'rotate-180': openIndex === i }"
        >
          <path d="M5 7.5L10 12.5L15 7.5" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" />
        </svg>
      </button>
      <ul v-if="openIndex === i" class="border-t border-ink/10">
        <li v-for="lesson in mod.lessons" :key="lesson.id">
          <NuxtLink
            v-if="!isLocked(lesson)"
            :to="`/courses/${courseSlug}/${lesson.slug}`"
            class="flex items-center gap-3 px-4 py-2.5 text-sm text-ink hover:bg-paper-dark"
          >
            <span
              class="flex h-5 w-5 shrink-0 items-center justify-center rounded-full text-[10px]"
              :class="isCompleted(lesson.id) ? 'bg-success text-white' : 'bg-paper-dark text-ink-light'"
            >
              <svg v-if="isCompleted(lesson.id)" width="12" height="12" viewBox="0 0 20 20" fill="none">
                <path d="M5 10l3 3 7-7" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
              </svg>
              <template v-else>{{ '' }}</template>
            </span>
            <span class="flex-1">{{ lesson.title }}</span>
            <span v-if="lesson.is_free_preview" class="text-xs font-medium text-graph-dark">Gratis</span>
          </NuxtLink>
          <div v-else class="flex items-center gap-3 px-4 py-2.5 text-sm text-ink-light">
            <svg width="16" height="16" viewBox="0 0 20 20" fill="none" class="shrink-0">
              <rect x="4" y="9" width="12" height="8" rx="1.5" stroke="currentColor" stroke-width="1.5" />
              <path d="M6.5 9V6.5a3.5 3.5 0 0 1 7 0V9" stroke="currentColor" stroke-width="1.5" />
            </svg>
            <span class="flex-1">{{ lesson.title }}</span>
            <span class="text-xs">Login untuk membuka</span>
          </div>
        </li>
      </ul>
    </div>
  </div>
</template>
