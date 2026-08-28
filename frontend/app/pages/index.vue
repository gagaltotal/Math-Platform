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

const { data: coursesRes } = await useAsyncData('home-courses', () =>
  request<{ data: Course[] }>('/courses'),
)
const courses = computed(() => coursesRes.value?.data ?? [])

const tracks = [
  {
    level: 'dasar' as const,
    title: 'Dasar',
    desc: 'Bilangan, operasi hitung, dan aljabar pengantar — fondasi yang kokoh sebelum melangkah lebih jauh.',
  },
  {
    level: 'menengah' as const,
    title: 'Menengah',
    desc: 'Fungsi, persamaan, dan trigonometri — menghubungkan konsep aljabar dengan geometri.',
  },
  {
    level: 'lanjut' as const,
    title: 'Lanjut',
    desc: 'Kalkulus diferensial & integral, limit, dan penerapan turunan dalam masalah nyata.',
  },
  {
    level: 'expert' as const,
    title: 'Expert',
    desc: 'Pemrograman gaya Mathematica: notebook, evaluasi ekspresi, analisis numerik.',
  },
]
</script>

<template>
  <div>
    <!-- HERO -->
    <section class="mx-auto max-w-6xl px-4 pt-14 pb-20 sm:px-6">
      <div class="grid items-center gap-12 lg:grid-cols-2">
        <div>
          <p class="mb-3 font-mono text-sm font-medium text-amber-dark">// belajar_matematika.mp</p>
          <h1 class="font-display text-4xl font-semibold leading-tight text-ink sm:text-5xl">
            Dari operasi hitung dasar, sampai
            <span class="text-graph-dark">notebook komputasi</span> gaya Mathematica.
          </h1>
          <p class="mt-5 max-w-lg text-base text-ink-light">
            Kurikulum berjenjang — Dasar, Menengah, Lanjut, hingga Expert — dilengkapi
            playground evaluasi ekspresi yang aman untuk langsung mencoba setiap konsep.
          </p>
          <div class="mt-8 flex flex-wrap gap-3">
            <NuxtLink to="/register" class="btn-primary">Mulai Belajar Gratis</NuxtLink>
            <NuxtLink to="/playground" class="btn-secondary">Coba Playground</NuxtLink>
          </div>
        </div>

        <div class="space-y-3">
          <NotebookCell :index="1" input="2 + 3 * 4">14</NotebookCell>
          <NotebookCell :index="2" input="d/dx: turunan(x^2, at=3)">6</NotebookCell>
          <NotebookCell :index="3" input="integral(sin(x), 0, pi)">≈ 2.0</NotebookCell>
        </div>
      </div>
    </section>

    <!-- LEVEL TRACKS -->
    <section class="border-y border-ink/10 bg-white/60 py-16">
      <div class="mx-auto max-w-6xl px-4 sm:px-6">
        <h2 class="font-display text-2xl font-semibold text-ink">Empat jenjang, satu jalur belajar</h2>
        <p class="mt-2 max-w-2xl text-ink-light">
          Setiap level dibangun di atas level sebelumnya, supaya kamu tidak pernah
          merasa "meloncat" ke materi yang belum siap kamu pahami.
        </p>
        <div class="mt-8 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <div v-for="t in tracks" :key="t.level" class="card-base p-5">
            <LevelBadge :level="t.level" />
            <h3 class="mt-3 font-display text-lg font-semibold text-ink">{{ t.title }}</h3>
            <p class="mt-1.5 text-sm text-ink-light">{{ t.desc }}</p>
          </div>
        </div>
      </div>
    </section>

    <!-- FEATURED COURSES -->
    <section class="mx-auto max-w-6xl px-4 py-16 sm:px-6">
      <div class="flex items-end justify-between">
        <div>
          <h2 class="font-display text-2xl font-semibold text-ink">Materi tersedia</h2>
          <p class="mt-1 text-ink-light">Pilih dari materi yang sudah diterbitkan.</p>
        </div>
        <NuxtLink to="/courses" class="hidden text-sm font-medium text-graph-dark sm:block">Lihat semua →</NuxtLink>
      </div>

      <div v-if="courses.length" class="mt-8 grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
        <CourseCard v-for="c in courses.slice(0, 6)" :key="c.id" :course="c" />
      </div>
      <p v-else class="mt-8 text-ink-light">Belum ada materi yang diterbitkan.</p>
    </section>

    <!-- CTA -->
    <section class="mx-auto max-w-6xl px-4 pb-20 sm:px-6">
      <div class="card-base flex flex-col items-start gap-4 bg-ink p-8 text-white sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h3 class="font-display text-xl font-semibold">Siap mulai?</h3>
          <p class="mt-1 text-white/70">Daftar gratis dan lanjutkan progres belajarmu kapan saja.</p>
        </div>
        <NuxtLink to="/register" class="btn-accent shrink-0">Daftar Sekarang</NuxtLink>
      </div>
    </section>
  </div>
</template>
