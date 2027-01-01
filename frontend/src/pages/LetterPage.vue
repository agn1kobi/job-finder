<script setup lang="ts">
import PageTitle from '@/components/atoms/PageTitle.vue'
import LetterQuestion from '@/components/organisms/LetterQuestion.vue'

defineProps<{ id: string }>()
</script>

<template>
  <PageTitle>Cover letter</PageTitle>
  <LetterQuestion :id="id" :key="id" />
</template>
