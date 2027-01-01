<script setup lang="ts">
import { computed, ref } from 'vue'

import type { Application } from '@/api/applications'
import ApplicationSelect from '@/components/atoms/ApplicationSelect.vue'
import BaseButton from '@/components/atoms/BaseButton.vue'

const { row, applications } = defineProps<{
  row: Application
  applications: Application[]
  saving: boolean
}>()
defineEmits<{ choose: [original: string]; cancel: [] }>()

const others = computed(() => applications.filter((other) => other.id !== row.id))
const atCompany = computed(() =>
  others.value.filter((other) => other.companyId === row.companyId).map((other) => other.id),
)
const chosen = ref('')
</script>

<template>
  <div class="choice">
    <span>Which one is the original?</span>
    <ApplicationSelect v-model="chosen" :applications="others" :first="atCompany" :company="row.company" />
    <BaseButton :disabled="saving || !chosen" @click="$emit('choose', chosen)">It is the same job</BaseButton>
    <BaseButton @click="$emit('cancel')">Cancel</BaseButton>
  </div>
</template>

<style scoped>
.choice {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem;
  padding: 0.8rem 0.5rem;
}
</style>
