<script setup lang="ts">
import { computed } from 'vue'

import BaseButton from '@/components/atoms/BaseButton.vue'

const { page, size, total } = defineProps<{ page: number; size: number; total: number }>()
defineEmits<{ go: [page: number] }>()

const first = computed(() => (page - 1) * size + 1)
const last = computed(() => Math.min(page * size, total))
</script>

<template>
  <nav v-if="total > size" aria-label="More of the list">
    <BaseButton :disabled="page === 1" @click="$emit('go', page - 1)">Previous</BaseButton>
    <span>{{ first }}–{{ last }} of {{ total }}</span>
    <BaseButton :disabled="last === total" @click="$emit('go', page + 1)">Next</BaseButton>
  </nav>
</template>

<style scoped>
nav {
  display: flex;
  align-items: center;
  gap: 0.8rem;
  margin-top: 1rem;
}
</style>
