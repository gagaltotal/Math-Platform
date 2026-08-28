<script setup lang="ts">
// NotebookCell adalah elemen visual tanda tangan platform ini: meniru gaya
// notebook Mathematica (In[n]:= / Out[n]=). Dipakai berulang di hero
// landing, contoh kode pada materi, dan sebagai inti halaman Playground —
// supaya identitas visual "belajar lewat notebook komputasi" terasa
// konsisten di seluruh produk, bukan cuma gimmick satu halaman.
withDefaults(
  defineProps<{
    index?: number
    input: string
  }>(),
  { index: 1 },
)
</script>

<template>
  <div class="notebook-cell">
    <div class="notebook-input">
      <span class="notebook-label-in">In[{{ index }}]:=</span>
      <span class="notebook-code">{{ input }}</span>
    </div>
    <div v-if="$slots.default" class="notebook-output">
      <span class="notebook-label-out">Out[{{ index }}]=</span>
      <div class="notebook-code flex-1">
        <slot />
      </div>
    </div>
  </div>
</template>
