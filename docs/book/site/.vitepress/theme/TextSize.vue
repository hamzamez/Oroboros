<script setup>
// The reader's text size: a scale on the chapter's body, kept in the browser between visits.
import { ref, onMounted } from 'vue'

const steps = [0.85, 1, 1.15, 1.3, 1.5]
const at = ref(1)

function apply() {
  const s = steps[at.value]
  if (s === 1) document.documentElement.style.removeProperty('--book-scale')
  else document.documentElement.style.setProperty('--book-scale', String(s))
  try {
    if (s === 1) localStorage.removeItem('book-scale')
    else localStorage.setItem('book-scale', String(s))
  } catch (e) {}
}

function move(d) {
  const n = at.value + d
  if (n < 0 || n >= steps.length) return
  at.value = n
  apply()
}

onMounted(() => {
  try {
    const i = steps.indexOf(Number(localStorage.getItem('book-scale')))
    if (i >= 0) at.value = i
  } catch (e) {}
})
</script>

<template>
  <div class="text-size" role="group" aria-label="Text size">
    <button type="button" class="ts-small" :disabled="at === 0" title="Smaller text" aria-label="Smaller text" @click="move(-1)">A</button>
    <button type="button" class="ts-large" :disabled="at === steps.length - 1" title="Larger text" aria-label="Larger text" @click="move(1)">A</button>
  </div>
</template>
