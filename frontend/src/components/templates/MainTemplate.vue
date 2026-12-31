<script setup lang="ts">
import PageHeader from '@/components/organisms/PageHeader.vue'
</script>

<template>
  <header><PageHeader /></header>
  <main><slot /></main>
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
</style>
