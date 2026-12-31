<script setup lang="ts">
import DataStatus from '@/components/organisms/DataStatus.vue'

defineProps<{ title: string }>()
</script>

<template>
  <header>
    <h1>{{ title }}</h1>
    <DataStatus />
  </header>
  <main>
    <slot />
  </main>
</template>

<style scoped>
header,
main {
  max-width: 1280px;
  margin: 0 auto;
  padding: 1rem 1.25rem;
}
header {
  border-bottom: 1px solid var(--line);
}
h1 {
  margin: 0 0 0.5rem;
  font: 600 1.05rem/1.2 var(--mono);
  letter-spacing: 0.06em;
  text-transform: uppercase;
}
</style>
