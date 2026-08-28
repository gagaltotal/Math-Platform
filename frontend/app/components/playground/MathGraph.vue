<script setup lang="ts">
// MathGraph adalah SVG chart kustom ringan (tanpa dependency charting
// library) — cukup untuk kebutuhan plot f(x) sederhana dan konsisten
// dengan tema visual "grafik di atas kertas notebook".
const props = defineProps<{
  points: { x: number; y: number }[]
}>()

const width = 600
const height = 300
const margin = { top: 16, right: 16, bottom: 24, left: 44 }
const innerW = width - margin.left - margin.right
const innerH = height - margin.top - margin.bottom

const bounds = computed(() => {
  if (!props.points.length) return { xMin: -1, xMax: 1, yMin: -1, yMax: 1 }
  const xs = props.points.map((p) => p.x)
  const ys = props.points.map((p) => p.y)
  let xMin = Math.min(...xs)
  let xMax = Math.max(...xs)
  let yMin = Math.min(...ys)
  let yMax = Math.max(...ys)
  if (xMin === xMax) {
    xMin -= 1
    xMax += 1
  }
  if (yMin === yMax) {
    yMin -= 1
    yMax += 1
  }
  const yPad = (yMax - yMin) * 0.12
  return { xMin, xMax, yMin: yMin - yPad, yMax: yMax + yPad }
})

function toSvgX(x: number) {
  const { xMin, xMax } = bounds.value
  return margin.left + ((x - xMin) / (xMax - xMin)) * innerW
}
function toSvgY(y: number) {
  const { yMin, yMax } = bounds.value
  return margin.top + innerH - ((y - yMin) / (yMax - yMin)) * innerH
}

const pathD = computed(() => {
  if (!props.points.length) return ''
  return props.points
    .map((p, i) => `${i === 0 ? 'M' : 'L'} ${toSvgX(p.x).toFixed(2)} ${toSvgY(p.y).toFixed(2)}`)
    .join(' ')
})

const zeroX = computed(() => {
  const { xMin, xMax } = bounds.value
  return xMin <= 0 && 0 <= xMax ? toSvgX(0) : null
})
const zeroY = computed(() => {
  const { yMin, yMax } = bounds.value
  return yMin <= 0 && 0 <= yMax ? toSvgY(0) : null
})
</script>

<template>
  <svg :viewBox="`0 0 ${width} ${height}`" class="h-auto w-full">
    <rect
      :x="margin.left"
      :y="margin.top"
      :width="innerW"
      :height="innerH"
      fill="none"
      stroke="#1B2A4A"
      stroke-opacity="0.08"
    />
    <line
      v-if="zeroY !== null"
      :x1="margin.left"
      :y1="zeroY"
      :x2="margin.left + innerW"
      :y2="zeroY"
      stroke="#1B2A4A"
      stroke-opacity="0.3"
    />
    <line
      v-if="zeroX !== null"
      :x1="zeroX"
      :y1="margin.top"
      :x2="zeroX"
      :y2="margin.top + innerH"
      stroke="#1B2A4A"
      stroke-opacity="0.3"
    />
    <path :d="pathD" fill="none" stroke="#2F9E8F" stroke-width="2.5" stroke-linejoin="round" stroke-linecap="round" />
    <text :x="margin.left" :y="height - 6" font-size="10" fill="#5B6472">{{ bounds.xMin.toFixed(1) }}</text>
    <text :x="margin.left + innerW" :y="height - 6" font-size="10" fill="#5B6472" text-anchor="end">
      {{ bounds.xMax.toFixed(1) }}
    </text>
    <text :x="4" :y="margin.top + 10" font-size="10" fill="#5B6472">{{ bounds.yMax.toFixed(1) }}</text>
    <text :x="4" :y="margin.top + innerH" font-size="10" fill="#5B6472">{{ bounds.yMin.toFixed(1) }}</text>
  </svg>
</template>
