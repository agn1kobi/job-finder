<script setup lang="ts">
import { computed } from 'vue'

const { name, order } = defineProps<{ name: string; order: string }>()
const emit = defineEmits<{ sort: [order: string] }>()

const direction = computed(() => {
  if (order === name) return 'ascending'
  return order === `-${name}` ? 'descending' : 'none'
})
const arrows = { ascending: '▲', descending: '▼', none: '' }

function turn() {
  emit('sort', direction.value === 'ascending' ? `-${name}` : name)
}
</script>

<template>
  <th :aria-sort="direction">
    <button type="button" @click="turn">{{ name }} {{ arrows[direction] }}</button>
  </th>
</template>

<style scoped>
th {
  padding: 0.5rem;
  text-align: left;
}
button {
  padding: 0;
  border: 0;
  background: none;
  color: var(--muted);
  font: 600 0.75rem var(--mono);
  letter-spacing: 0.05em;
  text-transform: uppercase;
  cursor: pointer;
}
</style>
