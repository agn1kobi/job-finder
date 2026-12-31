<script setup lang="ts">
import PageTitle from '@/components/atoms/PageTitle.vue'
import ApplicationHistory from '@/components/organisms/ApplicationHistory.vue'

defineProps<{ id: string }>()
</script>

<template>
  <PageTitle>One application</PageTitle>
  <ApplicationHistory :id="id" />
</template>
