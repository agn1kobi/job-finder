<script setup lang="ts">
import type { Problem } from '@/api/useRequest'

defineProps<{ problem: Problem }>()
</script>

<template>
  <p class="problem" role="alert">
    {{ problem.message }}
    <a v-if="problem.signedOut" href="/login">Sign in again</a>
  </p>
</template>

<style scoped>
.problem {
  margin: 0;
  padding: 0.6rem 1rem;
  border-left: 4px solid var(--bad);
  background: var(--panel);
  color: var(--ink);
}
</style>
