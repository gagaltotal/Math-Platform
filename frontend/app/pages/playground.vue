<script setup lang="ts">
type Mode = 'evaluate' | 'derivative' | 'integral'

interface PlotPoint {
  x: number
  y: number
}
interface HistoryItem {
  input: string
  outputText: string
  plot?: PlotPoint[]
  isError?: boolean
}

const { request } = useApi()

const mode = ref<Mode>('evaluate')
const expression = ref('x^2 - 3*x + 2')
const showPlot = ref(true)
const xMin = ref(-10)
const xMax = ref(10)
const atPoint = ref(3)
const boundA = ref(0)
const boundB = ref(3.14159265358979)

const loading = ref(false)
const history = ref<HistoryItem[]>([])

const modes: { value: Mode; label: string }[] = [
  { value: 'evaluate', label: 'Evaluasi & Plot' },
  { value: 'derivative', label: 'Turunan' },
  { value: 'integral', label: 'Integral' },
]

const examples = [
  { label: 'Aritmetika', expr: '2 + 3 * 4' },
  { label: 'Akar & trig', expr: 'sqrt(2) + sin(pi/2)' },
  { label: 'Fungsi kuadrat', expr: 'x^2 - 3*x + 2' },
  { label: 'Faktorial', expr: 'factorial(5)' },
  { label: 'Logaritma basis 2', expr: 'log(2, 8)' },
]

const reference = [
  { fn: 'sqrt(x), cbrt(x)', desc: 'Akar kuadrat & pangkat tiga' },
  { fn: 'sin, cos, tan', desc: 'Trigonometri (radian)' },
  { fn: 'ln(x), log(x), log(basis, x)', desc: 'Logaritma' },
  { fn: 'factorial(n)', desc: 'Faktorial bilangan bulat' },
  { fn: 'abs, floor, ceil, round', desc: 'Pembulatan' },
  { fn: 'pi, e', desc: 'Konstanta' },
  { fn: 'x', desc: 'Variabel bebas (untuk plot/turunan/integral)' },
]

function useExample(expr: string) {
  expression.value = expr
}

async function submit() {
  loading.value = true
  try {
    if (mode.value === 'evaluate') {
      const res = await request<{ data: { expression: string; result?: number; plot?: PlotPoint[] } }>(
        '/playground/evaluate',
        {
          method: 'POST',
          body: {
            expression: expression.value,
            with_plot: showPlot.value,
            x_min: xMin.value,
            x_max: xMax.value,
          },
        },
      )
      const out = res.data.result !== undefined ? String(res.data.result) : '(lihat grafik di bawah)'
      history.value.unshift({ input: expression.value, outputText: out, plot: res.data.plot })
    } else if (mode.value === 'derivative') {
      const res = await request<{ data: { result: number } }>('/playground/derivative', {
        method: 'POST',
        body: { expression: expression.value, at: atPoint.value },
      })
      history.value.unshift({
        input: `turunan(${expression.value}, pada x=${atPoint.value})`,
        outputText: String(res.data.result),
      })
    } else {
      const res = await request<{ data: { result: number } }>('/playground/integral', {
        method: 'POST',
        body: { expression: expression.value, a: boundA.value, b: boundB.value },
      })
      history.value.unshift({
        input: `integral(${expression.value}, ${boundA.value}, ${boundB.value})`,
        outputText: String(res.data.result),
      })
    }
  } catch (err: any) {
    history.value.unshift({
      input: expression.value,
      outputText: getApiErrorMessage(err, 'Ekspresi tidak valid'),
      isError: true,
    })
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="mx-auto max-w-6xl px-4 py-10 sm:px-6">
    <h1 class="font-display text-3xl font-semibold text-ink">Playground</h1>
    <p class="mt-1 max-w-2xl text-ink-light">
      Evaluasi ekspresi matematika secara aman — gaya notebook Mathematica, dengan dukungan
      turunan &amp; integral numerik serta plot fungsi. Ini subset aman untuk latihan, bukan
      pengganti penuh Mathematica/Wolfram Language.
    </p>

    <div class="mt-8 grid gap-6 lg:grid-cols-[280px_1fr]">
      <!-- SIDEBAR -->
      <aside class="space-y-6">
        <div class="card-base p-4">
          <p class="mb-2 text-sm font-semibold text-ink">Contoh cepat</p>
          <div class="flex flex-wrap gap-2">
            <button
              v-for="ex in examples"
              :key="ex.expr"
              class="rounded-md bg-paper-dark px-2.5 py-1 text-xs font-medium text-ink-light hover:bg-ink/10"
              @click="useExample(ex.expr)"
            >
              {{ ex.label }}
            </button>
          </div>
        </div>

        <div class="card-base p-4">
          <p class="mb-2 text-sm font-semibold text-ink">Referensi fungsi</p>
          <ul class="space-y-2 text-xs">
            <li v-for="r in reference" :key="r.fn" class="flex flex-col">
              <span class="font-mono font-medium text-ink">{{ r.fn }}</span>
              <span class="text-ink-light">{{ r.desc }}</span>
            </li>
          </ul>
        </div>
      </aside>

      <!-- MAIN -->
      <div>
        <div class="flex gap-1 border-b border-ink/10">
          <button
            v-for="m in modes"
            :key="m.value"
            class="border-b-2 px-4 py-2 text-sm font-medium transition-colors"
            :class="mode === m.value ? 'border-ink text-ink' : 'border-transparent text-ink-light hover:text-ink'"
            @click="mode = m.value"
          >
            {{ m.label }}
          </button>
        </div>

        <form class="mt-4 space-y-3 card-base p-4" @submit.prevent="submit">
          <div>
            <label class="mb-1 block text-sm font-medium text-ink">Ekspresi</label>
            <input v-model="expression" type="text" class="input-base font-mono" placeholder="mis. x^2 - 3*x + 2" />
          </div>

          <div v-if="mode === 'evaluate'" class="flex flex-wrap items-end gap-3">
            <label class="flex items-center gap-2 text-sm text-ink">
              <input v-model="showPlot" type="checkbox" class="rounded border-ink/30" />
              Tampilkan grafik
            </label>
            <template v-if="showPlot">
              <div>
                <label class="mb-1 block text-xs text-ink-light">x minimum</label>
                <input v-model.number="xMin" type="number" class="input-base w-28" />
              </div>
              <div>
                <label class="mb-1 block text-xs text-ink-light">x maksimum</label>
                <input v-model.number="xMax" type="number" class="input-base w-28" />
              </div>
            </template>
          </div>

          <div v-else-if="mode === 'derivative'">
            <label class="mb-1 block text-xs text-ink-light">Titik x</label>
            <input v-model.number="atPoint" type="number" step="any" class="input-base w-32" />
          </div>

          <div v-else class="flex gap-3">
            <div>
              <label class="mb-1 block text-xs text-ink-light">Batas bawah (a)</label>
              <input v-model.number="boundA" type="number" step="any" class="input-base w-32" />
            </div>
            <div>
              <label class="mb-1 block text-xs text-ink-light">Batas atas (b)</label>
              <input v-model.number="boundB" type="number" step="any" class="input-base w-32" />
            </div>
          </div>

          <button type="submit" class="btn-primary" :disabled="loading || !expression.trim()">
            {{ loading ? 'Menghitung...' : 'Evaluasi' }}
          </button>
        </form>

        <div class="mt-6 space-y-4">
          <div v-for="(h, i) in history" :key="i">
            <NotebookCell :index="history.length - i" :input="h.input">
              <span :class="h.isError ? 'text-danger' : ''">{{ h.outputText }}</span>
            </NotebookCell>
            <div v-if="h.plot?.length" class="notebook-cell mt-1 p-3">
              <MathGraph :points="h.plot" />
            </div>
          </div>
          <p v-if="!history.length" class="text-sm text-ink-light">
            Belum ada riwayat. Coba salah satu contoh cepat di samping, lalu klik Evaluasi.
          </p>
        </div>
      </div>
    </div>
  </div>
</template>
