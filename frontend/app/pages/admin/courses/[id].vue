<script setup lang="ts">
definePageMeta({ middleware: 'admin' })

interface Lesson {
  id: number
  title: string
  slug: string
  content_markdown: string
  order_index: number
  is_free_preview: boolean
}
interface ModuleItem {
  id: number
  title: string
  order_index: number
  lessons: Lesson[]
}
interface CourseDetail {
  id: number
  title: string
  description: string
  level: string
  published: boolean
  cover_image_url?: string | null
  modules: ModuleItem[]
}

const route = useRoute()
const courseId = route.params.id as string
const { request } = useApi()
const config = useRuntimeConfig()
const { accessToken } = useAuth()

const { data: courseRes, refresh } = await useAsyncData(`admin-course-${courseId}`, () =>
  request<{ data: CourseDetail }>(`/admin/courses/${courseId}`),
)
const course = computed(() => courseRes.value!.data)

// --- Modul baru ---
const newModuleTitle = ref('')
const creatingModule = ref(false)
async function addModule() {
  if (!newModuleTitle.value.trim()) return
  creatingModule.value = true
  try {
    await request(`/admin/courses/${courseId}/modules`, {
      method: 'POST',
      body: { title: newModuleTitle.value, order_index: course.value.modules.length },
    })
    newModuleTitle.value = ''
    await refresh()
  } finally {
    creatingModule.value = false
  }
}
async function deleteModule(moduleId: number) {
  if (!confirm('Hapus modul ini beserta seluruh materinya?')) return
  await request(`/admin/modules/${moduleId}`, { method: 'DELETE' })
  await refresh()
}

// --- Materi (lesson) ---
const editingLesson = ref<Lesson | null>(null)
const editingModuleId = ref<number | null>(null)
const lessonForm = reactive({ title: '', content_markdown: '', is_free_preview: false })
const savingLesson = ref(false)

function openNewLesson(moduleId: number) {
  editingLesson.value = null
  editingModuleId.value = moduleId
  lessonForm.title = ''
  lessonForm.content_markdown = ''
  lessonForm.is_free_preview = false
}
function openEditLesson(lesson: Lesson, moduleId: number) {
  editingLesson.value = lesson
  editingModuleId.value = moduleId
  lessonForm.title = lesson.title
  lessonForm.content_markdown = lesson.content_markdown
  lessonForm.is_free_preview = lesson.is_free_preview
}
function closeLessonForm() {
  editingLesson.value = null
  editingModuleId.value = null
}

async function saveLesson() {
  savingLesson.value = true
  try {
    if (editingLesson.value) {
      await request(`/admin/lessons/${editingLesson.value.id}`, {
        method: 'PUT',
        body: { ...lessonForm, order_index: editingLesson.value.order_index },
      })
    } else {
      const mod = course.value.modules.find((m) => m.id === editingModuleId.value)
      await request(`/admin/modules/${editingModuleId.value}/lessons`, {
        method: 'POST',
        body: { ...lessonForm, order_index: mod?.lessons.length ?? 0 },
      })
    }
    closeLessonForm()
    await refresh()
  } finally {
    savingLesson.value = false
  }
}
async function deleteLesson(lessonId: number) {
  if (!confirm('Hapus materi ini?')) return
  await request(`/admin/lessons/${lessonId}`, { method: 'DELETE' })
  await refresh()
}

// --- Upload cover ---
const uploadingCover = ref(false)
async function uploadCover(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (!file) return
  uploadingCover.value = true
  try {
    const formData = new FormData()
    formData.append('file', file)
    const res = await $fetch<{ data: { url: string } }>('/admin/upload', {
      method: 'POST',
      baseURL: config.public.apiBase,
      credentials: 'include',
      headers: accessToken.value ? { Authorization: `Bearer ${accessToken.value}` } : {},
      body: formData,
    })
    await request(`/admin/courses/${courseId}`, {
      method: 'PUT',
      body: {
        title: course.value.title,
        description: course.value.description,
        level: course.value.level,
        published: course.value.published,
        order_index: 0,
        cover_image_url: res.data.url,
      },
    })
    await refresh()
  } finally {
    uploadingCover.value = false
  }
}
</script>

<template>
  <div class="mx-auto max-w-4xl px-4 py-10 sm:px-6">
    <NuxtLink to="/admin" class="text-sm font-medium text-ink-light hover:text-ink">← Panel Admin</NuxtLink>

    <div class="mt-4 flex items-start justify-between gap-4">
      <div>
        <h1 class="font-display text-2xl font-semibold text-ink">{{ course.title }}</h1>
        <p class="mt-1 text-sm text-ink-light">{{ course.description }}</p>
      </div>
      <label class="btn-secondary cursor-pointer text-sm">
        {{ uploadingCover ? 'Mengunggah...' : 'Ganti Cover' }}
        <input type="file" accept="image/jpeg,image/png,image/webp" class="hidden" @change="uploadCover" />
      </label>
    </div>

    <div class="mt-8 space-y-4">
      <div v-for="mod in course.modules" :key="mod.id" class="card-base p-4">
        <div class="flex items-center justify-between">
          <h2 class="font-display font-semibold text-ink">{{ mod.title }}</h2>
          <div class="flex gap-3 text-sm">
            <button class="font-medium text-graph-dark hover:underline" @click="openNewLesson(mod.id)">+ Materi</button>
            <button class="text-danger hover:underline" @click="deleteModule(mod.id)">Hapus Modul</button>
          </div>
        </div>

        <ul class="mt-3 divide-y divide-ink/10">
          <li v-for="lesson in mod.lessons" :key="lesson.id" class="flex items-center justify-between py-2 text-sm">
            <span class="text-ink">{{ lesson.title }} <span v-if="lesson.is_free_preview" class="ml-1 text-xs text-graph-dark">(gratis)</span></span>
            <div class="flex gap-3">
              <button class="text-ink-light hover:text-ink" @click="openEditLesson(lesson, mod.id)">Edit</button>
              <button class="text-danger hover:underline" @click="deleteLesson(lesson.id)">Hapus</button>
            </div>
          </li>
          <li v-if="!mod.lessons.length" class="py-2 text-sm text-ink-light">Belum ada materi di modul ini.</li>
        </ul>

        <!-- Form materi (create/edit) khusus modul ini -->
        <form
          v-if="editingModuleId === mod.id"
          class="mt-4 space-y-3 rounded-md border border-ink/10 bg-paper-dark/40 p-4"
          @submit.prevent="saveLesson"
        >
          <div>
            <label class="mb-1 block text-sm font-medium text-ink">Judul Materi</label>
            <input v-model="lessonForm.title" required class="input-base" />
          </div>
          <div>
            <label class="mb-1 block text-sm font-medium text-ink">Konten (Markdown + LaTeX $...$)</label>
            <textarea v-model="lessonForm.content_markdown" rows="8" class="input-base font-mono text-xs" />
          </div>
          <label class="flex items-center gap-2 text-sm text-ink">
            <input v-model="lessonForm.is_free_preview" type="checkbox" class="rounded border-ink/30" />
            Gratis (bisa diakses tanpa login)
          </label>
          <div class="flex gap-2">
            <button type="submit" class="btn-primary" :disabled="savingLesson">
              {{ savingLesson ? 'Menyimpan...' : 'Simpan Materi' }}
            </button>
            <button type="button" class="btn-secondary" @click="closeLessonForm">Batal</button>
          </div>
        </form>
      </div>

      <div class="card-base flex gap-2 p-4">
        <input v-model="newModuleTitle" placeholder="Judul modul baru" class="input-base" />
        <button class="btn-primary shrink-0" :disabled="creatingModule" @click="addModule">+ Modul</button>
      </div>
    </div>
  </div>
</template>
