<script setup lang="ts">
import { ref } from 'vue'

import BaseButton from '@/components/atoms/BaseButton.vue'

const { website } = defineProps<{ website: string; busy: boolean }>()
const emit = defineEmits<{ save: [website: string] }>()

const typed = ref(website)
</script>

<template>
  <details>
    <summary>{{ website ? 'Correct it' : 'Fill it in' }}</summary>
    <form @submit.prevent="emit('save', typed)">
      <input v-model="typed" aria-label="Address of the website" placeholder="https://example.com" required />
      <BaseButton type="submit" :disabled="busy">{{ busy ? 'Looking for its jobs…' : 'Save' }}</BaseButton>
    </form>
    <small>The address of its jobs page is good too.</small>
  </details>
</template>

<style scoped>
summary {
  color: var(--muted);
  cursor: pointer;
}
form {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  margin: 0.4rem 0;
}
input {
  width: min(100%, 22rem);
  padding: 0.4rem 0.7rem;
  border: 1px solid var(--line);
  border-radius: 4px;
  background: var(--panel);
  color: var(--ink);
  font: inherit;
}
small {
  color: var(--muted);
}
</style>
