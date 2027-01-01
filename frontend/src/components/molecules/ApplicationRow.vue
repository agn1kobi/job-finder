<script setup lang="ts">
import { computed } from 'vue'

import type { Application, Stage } from '@/api/applications'
import { countStages } from '@/applications/countStages'
import { momentApplied } from '@/applications/momentApplied'
import BaseButton from '@/components/atoms/BaseButton.vue'
import OutsideLink from '@/components/atoms/OutsideLink.vue'
import StageLabel from '@/components/molecules/StageLabel.vue'

const { row } = defineProps<{ row: Application; saving: boolean; showDays: boolean }>()
defineEmits<{ move: [stage: Stage]; duplicate: [] }>()

const applied = computed(() => momentApplied(row))
</script>

<template>
  <tr>
    <td>
      <RouterLink :to="`/companies/${row.companyId}`">{{ row.company }}</RouterLink>
      <small v-if="row.guessedWebsite">
        Found by name: check that <OutsideLink :to="row.guessedWebsite">this website</OutsideLink> is the
        company on the register
      </small>
      <small v-if="row.stagesThere">I already have there: {{ countStages(row.stagesThere) }}</small>
    </td>
    <td>
      <OutsideLink v-if="row.link" :to="row.link">{{ row.role }}</OutsideLink>
      <template v-else>
        {{ row.role || '(no role)' }}
        <small v-if="row.note">{{ row.note }}</small>
      </template>
      <small v-if="row.similarId">
        Looks like
        <RouterLink :to="`/applications/${row.similarId}`">{{ row.similarRole }}</RouterLink>
        ({{ row.similarStage }})
      </small>
      <small v-if="row.emails">
        <RouterLink :to="`/applications/${row.id}`"
          >{{ row.emails }} {{ row.emails === 1 ? 'email' : 'emails' }}</RouterLink
        >
      </small>
      <small v-if="row.duplicates">
        <RouterLink :to="`/applications/${row.id}`"
          >{{ row.duplicates }} {{ row.duplicates === 1 ? 'duplicate' : 'duplicates' }}</RouterLink
        >
      </small>
    </td>
    <td><StageLabel :stage="row.stage" /></td>
    <td class="number">{{ row.postedOn || 'unknown' }}</td>
    <td class="number">
      {{ applied.day }}
      <small v-if="applied.time">{{ applied.time }}</small>
    </td>
    <td v-if="showDays" class="number" :class="{ late: row.waitsLong }">{{ row.daysWaiting }}</td>
    <td>
      <div class="buttons">
        <RouterLink v-if="row.stage === 'to apply'" :to="`/applications/${row.id}/letter`">review</RouterLink>
        <BaseButton
          v-for="stage in row.nextStages"
          :key="stage"
          :disabled="saving"
          @click="$emit('move', stage)"
        >
          {{ stage }}
        </BaseButton>
        <BaseButton :disabled="saving" @click="$emit('duplicate')">duplicate</BaseButton>
      </div>
    </td>
  </tr>
</template>

<style scoped>
td {
  padding: 0.55rem 0.5rem;
  border-bottom: 1px solid var(--line);
  vertical-align: top;
}
small {
  display: block;
  color: var(--muted);
  overflow-wrap: anywhere;
}
.number {
  font-weight: 600;
  white-space: nowrap;
}
.late {
  color: var(--bad);
  font-weight: 700;
}
.buttons {
  display: flex;
  align-items: center;
  gap: 0.3rem;
}
</style>
