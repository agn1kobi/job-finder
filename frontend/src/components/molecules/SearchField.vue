<script setup lang="ts">
import { onUnmounted } from 'vue'

defineProps<{ label: string; text: string }>()
const emit = defineEmits<{ search: [text: string] }>()

const pause = 300
let timer: ReturnType<typeof setTimeout> | undefined

function typed(event: Event) {
  const { value } = event.target as HTMLInputElement
  clearTimeout(timer)
  timer = setTimeout(() => {
    emit('search', value.trim())
  }, pause)
}
onUnmounted(() => {
  clearTimeout(timer)
})
</script>

<template>
  <input type="search" :aria-label="label" :placeholder="label" :value="text" @input="typed" />
</template>

<style scoped>
input {
  width: min(100%, 22rem);
  margin-bottom: 1rem;
  padding: 0.5rem 0.8rem;
  border: 1px solid var(--line);
  border-radius: 4px;
  background: var(--panel);
  color: var(--ink);
  font: inherit;
}
</style>
