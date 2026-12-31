<script setup lang="ts">
import { computed, ref } from 'vue'

import type { Application } from '@/api/applications'
import type { UnmatchedEmail } from '@/api/proposals'
import BaseButton from '@/components/atoms/BaseButton.vue'

const { email, applications } = defineProps<{
  email: UnmatchedEmail
  applications: Application[]
  saving: boolean
}>()
defineEmits<{ place: [application: string]; add: [company: string, role: string]; ignore: [] }>()

const byName = (a: Application, b: Application) => a.company.localeCompare(b.company, 'en')
const groups = computed(() => {
  const isThere = (row: Application) => email.applications.includes(row.id)
  return [
    { name: `At ${email.company}`, rows: applications.filter(isThere) },
    { name: 'All others', rows: applications.filter((row) => !isThere(row)).toSorted(byName) },
  ].filter((group) => group.rows.length)
})

const chosen = ref(email.applications[0] ?? '')
const company = ref(email.company)
const role = ref(email.role)
</script>

<template>
  <div class="place">
    <div class="choice">
      <select v-model="chosen" aria-label="Application">
        <option value="" disabled>Which application?</option>
        <optgroup v-for="group in groups" :key="group.name" :label="group.name">
          <option v-for="row in group.rows" :key="row.id" :value="row.id">
            {{ row.company }}: {{ row.role || '(no role)' }}, {{ row.stage }} {{ row.dateApplied }}
          </option>
        </optgroup>
      </select>
      <BaseButton :disabled="saving || !chosen" @click="$emit('place', chosen)">It is this one</BaseButton>
    </div>
    <div class="choice">
      <input v-model="company" aria-label="Company" placeholder="Company" />
      <input v-model="role" aria-label="Role" placeholder="Role" />
      <BaseButton :disabled="saving || !company.trim()" @click="$emit('add', company, role)"
        >Add as a new one</BaseButton
      >
    </div>
    <BaseButton :disabled="saving" @click="$emit('ignore')">Ignore this email</BaseButton>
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
select,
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
select {
  width: 32rem;
}
</style>
