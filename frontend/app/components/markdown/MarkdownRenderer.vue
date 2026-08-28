<script setup lang="ts">
import MarkdownIt from 'markdown-it'
import katex from 'katex'
import 'katex/dist/katex.min.css'

const props = defineProps<{ content: string }>()

// html: false ADALAH KUNCI KEAMANAN di sini: markdown-it akan meng-escape
// (bukan menjalankan) tag HTML literal apa pun yang muncul di teks sumber,
// sehingga walau isi materi berasal dari database, tidak mungkin ada tag
// <script>/onerror=/dst. yang lolos ke DOM lewat v-html di bawah. Backend
// juga sudah menyanitasi HTML saat disimpan (defense-in-depth berlapis).
const md = new MarkdownIt({
  html: false,
  linkify: true,
  breaks: false,
})

function safeKatex(expr: string, displayMode: boolean): string {
  try {
    // trust TIDAK diset true (default false) — KaTeX menolak perintah
    // berbahaya seperti \href/\includegraphics secara default, sehingga
    // hasil renderToString aman disuntikkan sebagai HTML.
    return katex.renderToString(expr, { displayMode, throwOnError: false, output: 'html' })
  } catch {
    return `<code>${expr}</code>`
  }
}

// Ekspresi matematika ($...$ dan $$...$$) dilindungi sebagai token SEBELUM
// diproses markdown-it, lalu dikembalikan setelah render — supaya karakter
// khusus LaTeX (_, ^, \, {}) tidak disalahartikan sebagai sintaks Markdown.
function renderContent(raw: string): string {
  const blocks: string[] = []
  let text = raw.replace(/\$\$([\s\S]+?)\$\$/g, (_m, expr: string) => {
    const token = `@@MATHBLOCK${blocks.length}@@`
    blocks.push(safeKatex(expr, true))
    return token
  })

  const inlines: string[] = []
  text = text.replace(/\$([^$\n]+?)\$/g, (_m, expr: string) => {
    const token = `@@MATHINLINE${inlines.length}@@`
    inlines.push(safeKatex(expr, false))
    return token
  })

  let html = md.render(text)
  html = html.replace(/@@MATHBLOCK(\d+)@@/g, (_m, i: string) => blocks[Number(i)] ?? '')
  html = html.replace(/@@MATHINLINE(\d+)@@/g, (_m, i: string) => inlines[Number(i)] ?? '')
  return html
}

const rendered = computed(() => renderContent(props.content || ''))
</script>

<template>
  <!-- eslint-disable-next-line vue/no-v-html -->
  <div class="prose-lesson" v-html="rendered" />
</template>
