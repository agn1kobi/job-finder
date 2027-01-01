<script setup lang="ts">
import { ref } from 'vue'

import type { Application } from '@/api/applications'
import type { UnclearEmail } from '@/api/emails'
import ApplicationSelect from '@/components/atoms/ApplicationSelect.vue'
import BaseButton from '@/components/atoms/BaseButton.vue'

const { email } = defineProps<{
  email: UnclearEmail
  applications: Application[]
  saving: boolean
  canIgnore?: boolean
}>()
defineEmits<{ place: [application: string]; add: [company: string, role: string]; ignore: [] }>()

const chosen = ref(email.applications[0] ?? '')
const company = ref(email.company)
const role = ref(email.role)
</script>

<template>
  <div class="place">
    <div class="choice">
      <ApplicationSelect
        v-model="chosen"
        :applications="applications"
        :first="email.applications"
        :company="email.company"
      />
      <BaseButton :disabled="saving || !chosen" @click="$emit('place', chosen)">It is this one</BaseButton>
    </div>
    <div class="choice">
      <input v-model="company" aria-label="Company" placeholder="Company" />
      <input v-model="role" aria-label="Role" placeholder="Role" />
      <BaseButton :disabled="saving || !company.trim()" @click="$emit('add', company, role)"
        >Add as a new one</BaseButton
      >
    </div>
    <BaseButton v-if="canIgnore" :disabled="saving" @click="$emit('ignore')">Ignore this email</BaseButton>
  </div>
</template>

<style scoped>
.place {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 0.6rem;
  justify-items: start;
  padding: 0.8rem 1rem;
  border: 1px solid var(--line);
  background: var(--panel);
}
.choice {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  max-width: 100%;
}
input {
  max-width: 100%;
  padding: 0.3rem 0.5rem;
  border: 1px solid var(--line);
  border-radius: 4px;
  background: var(--background);
  color: var(--ink);
  font: inherit;
  font-size: 0.9rem;
}
</style>
