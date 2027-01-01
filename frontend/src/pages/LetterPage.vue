<script setup lang="ts">
import PageTitle from '@/components/atoms/PageTitle.vue'
import LetterEditor from '@/components/organisms/LetterEditor.vue'

defineProps<{ id: string }>()
</script>

<template>
  <PageTitle>Motivation letter</PageTitle>
  <LetterEditor :id="id" :key="id" />
</template>
