<script setup lang="ts">
import PageTitle from '@/components/atoms/PageTitle.vue'
import CompanyOverview from '@/components/organisms/CompanyOverview.vue'

defineProps<{ id: string }>()
</script>

<template>
  <PageTitle>One company</PageTitle>
  <CompanyOverview :id="id" :key="id" />
</template>
