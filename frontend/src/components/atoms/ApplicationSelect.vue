<script setup lang="ts">
import { computed } from 'vue'

import type { Application } from '@/api/applications'

const { applications, first, company } = defineProps<{
  applications: Application[]
  first: string[]
  company: string
}>()
const chosen = defineModel<string>({ required: true })

const byName = (a: Application, b: Application) => a.company.localeCompare(b.company, 'en')
const groups = computed(() => {
  const isFirst = (row: Application) => first.includes(row.id)
  return [
    { name: `At ${company}`, rows: applications.filter(isFirst) },
    { name: 'All others', rows: applications.filter((row) => !isFirst(row)).toSorted(byName) },
  ].filter((group) => group.rows.length)
})
</script>

<template>
  <select v-model="chosen" aria-label="Application">
    <option value="" disabled>Which application?</option>
    <optgroup v-for="group in groups" :key="group.name" :label="group.name">
      <option v-for="row in group.rows" :key="row.id" :value="row.id">
        {{ row.company }}: {{ row.role || '(no role)' }}, {{ row.stage }} {{ row.dateApplied }}
      </option>
    </optgroup>
  </select>
</template>

<style scoped>
select {
  width: 32rem;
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
