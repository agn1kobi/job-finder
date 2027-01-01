<script setup lang="ts">
import { computed } from 'vue'

const { name, order, downFirst } = defineProps<{ name: string; order: string; downFirst?: boolean }>()
const emit = defineEmits<{ sort: [order: string] }>()

const direction = computed(() => {
  if (order === name) return 'ascending'
  return order === `-${name}` ? 'descending' : 'none'
})
const arrows = { ascending: '▲', descending: '▼', none: '' }

function turn() {
  const down = direction.value === 'none' ? downFirst : direction.value === 'ascending'
  emit('sort', down ? `-${name}` : name)
}
</script>

<template>
  <th :aria-sort="direction">
    <button type="button" @click="turn">{{ name }} {{ arrows[direction] }}</button>
  </th>
</template>

<style scoped>
th {
  padding: 0.6rem 0.5rem;
  text-align: left;
}
button {
  padding: 0;
  border: 0;
  background: none;
  text-transform: capitalize;
  color: var(--on-head);
  font: inherit;
  font-weight: 600;
  cursor: pointer;
}
</style>
