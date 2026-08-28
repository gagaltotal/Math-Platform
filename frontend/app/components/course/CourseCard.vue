<script setup lang="ts">
defineProps<{
  course: {
    slug: string
    title: string
    description: string
    level: 'dasar' | 'menengah' | 'lanjut' | 'expert'
    cover_image_url?: string | null
  }
}>()
</script>

<template>
  <NuxtLink
    :to="`/courses/${course.slug}`"
    class="card-base group flex flex-col overflow-hidden transition-shadow hover:shadow-md"
  >
    <div class="flex h-32 items-center justify-center bg-gradient-to-br from-ink to-ink-dark">
      <img
        v-if="course.cover_image_url"
        :src="course.cover_image_url"
        :alt="course.title"
        class="h-full w-full object-cover"
      />
      <span v-else class="font-display text-3xl font-semibold text-amber/90">
        {{ course.title.charAt(0) }}
      </span>
    </div>
    <div class="flex flex-1 flex-col gap-2 p-4">
      <LevelBadge :level="course.level" class="w-fit" />
      <h3 class="font-display text-lg font-semibold text-ink group-hover:underline">
        {{ course.title }}
      </h3>
      <p class="line-clamp-2 flex-1 text-sm text-ink-light">{{ course.description }}</p>
      <span class="mt-2 text-sm font-medium text-graph-dark">Lihat materi →</span>
    </div>
  </NuxtLink>
</template>
