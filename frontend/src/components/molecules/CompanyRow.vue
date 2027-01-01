<script setup lang="ts">
import { computed } from 'vue'

import type { Company } from '@/api/companies'
import BaseButton from '@/components/atoms/BaseButton.vue'
import OutsideLink from '@/components/atoms/OutsideLink.vue'
import StageLabel from '@/components/molecules/StageLabel.vue'
import { pageStatus } from '@/companies/pageStatus'

const { company } = defineProps<{ company: Company; busy?: boolean }>()
defineEmits<{ looked: [] }>()

const status = computed(() => pageStatus(company))
</script>

<template>
  <tr>
    <td>
      <RouterLink :to="`/companies/${company.id}`">{{ company.name }}</RouterLink>
      <small v-if="company.note">{{ company.note }}</small>
    </td>
    <td>
      <OutsideLink v-if="company.website" :to="company.website">{{ company.website }}</OutsideLink>
      <template v-else>not known</template>
      <small v-if="company.websiteIsGuess">Found by name, so check it.</small>
    </td>
    <td>
      <OutsideLink v-if="company.jobsPage" :to="company.jobsPage.address">Open</OutsideLink>
      <small>{{ status.text }}</small>
      <BaseButton v-if="company.needsCheck" :disabled="busy" @click="$emit('looked')">I looked</BaseButton>
    </td>
    <td>
      <ul v-if="company.applications.length">
        <li v-for="row in company.applications" :key="row.id">
          <StageLabel :stage="row.stage" />
          <RouterLink :to="`/applications/${row.id}`">{{ row.role || '(no role)' }}</RouterLink>
        </li>
      </ul>
      <details v-if="company.jobs.length">
        <summary>{{ company.jobs.length }} more that could fit</summary>
        <ul>
          <li v-for="job in company.jobs" :key="job.id">
            <OutsideLink :to="job.link">{{ job.role }}</OutsideLink>
          </li>
        </ul>
      </details>
    </td>
  </tr>
</template>

<style scoped>
td {
  width: 25%;
  padding: 0.55rem 0.5rem;
  border-top: 1px solid var(--line);
  vertical-align: top;
  overflow-wrap: anywhere;
}
small {
  display: block;
  color: var(--muted);
}
ul {
  margin: 0;
  padding: 0;
  list-style: none;
}
li {
  display: flex;
  gap: 0.6em;
}
summary {
  color: var(--muted);
  cursor: pointer;
}
</style>
