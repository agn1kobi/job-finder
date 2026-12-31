<script setup lang="ts">
import PageHeader from '@/components/organisms/PageHeader.vue'
</script>

<template>
  <header><PageHeader /></header>
  <main><slot /></main>
</template>

<style scoped>
main {
  max-width: 1280px;
  margin: 0 auto;
  padding: 1.4rem 1.25rem;
}
</style>
