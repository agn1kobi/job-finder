<script setup lang="ts">
import type { Application, Stage } from '@/api/applications'
import BaseButton from '@/components/atoms/BaseButton.vue'
import OutsideLink from '@/components/atoms/OutsideLink.vue'
import StageLabel from '@/components/molecules/StageLabel.vue'

defineProps<{ row: Application; saving: boolean }>()
defineEmits<{ move: [stage: Stage] }>()
</script>

<template>
  <tr>
    <td>
      <RouterLink :to="`/companies/${row.companyId}`">{{ row.company }}</RouterLink>
      <small v-if="row.guessedWebsite">
        Found by name: check that <OutsideLink :to="row.guessedWebsite">this website</OutsideLink> is the
        company on the register
      </small>
    </td>
    <td>
      <OutsideLink v-if="row.link" :to="row.link">{{ row.role }}</OutsideLink>
      <template v-else>
        {{ row.role || '(no role)' }}
        <small v-if="row.note">{{ row.note }}</small>
      </template>
      <small v-if="row.emails">
        <RouterLink :to="`/applications/${row.id}`"
          >{{ row.emails }} {{ row.emails === 1 ? 'email' : 'emails' }}</RouterLink
        >
      </small>
    </td>
    <td><StageLabel :stage="row.stage" /></td>
    <td class="number">{{ row.dateApplied }}</td>
    <td class="number" :class="{ late: row.waitsLong }">{{ row.daysWaiting }}</td>
    <td>
      <div class="buttons">
        <BaseButton
          v-for="stage in row.nextStages"
          :key="stage"
          :disabled="saving"
          @click="$emit('move', stage)"
        >
          {{ stage }}
        </BaseButton>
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
  font: 0.85rem/1.7 var(--mono);
  white-space: nowrap;
}
.late {
  color: var(--bad);
  font-weight: 700;
}
.buttons {
  display: flex;
  gap: 0.3rem;
}
</style>
