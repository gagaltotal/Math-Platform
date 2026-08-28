<script setup lang="ts">
const props = defineProps<{
  level: 'dasar' | 'menengah' | 'lanjut' | 'expert'
}>()

const labels: Record<string, string> = {
  dasar: 'Dasar',
  menengah: 'Menengah',
  lanjut: 'Lanjut',
  expert: 'Expert',
}

const badgeClass = computed(() => `level-badge-${props.level}`)
</script>

<template>
  <span :class="badgeClass">{{ labels[level] ?? level }}</span>
</template>
