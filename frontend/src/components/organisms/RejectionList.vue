<script setup lang="ts">
import type { Proposal } from '@/api/proposals'
import BaseButton from '@/components/atoms/BaseButton.vue'
import ProposalCard from '@/components/molecules/ProposalCard.vue'
import { keyOf } from '@/proposals/useEmailNews'

defineProps<{ rejections: Proposal[]; saving: boolean }>()
defineEmits<{ acceptAll: []; accept: [proposal: Proposal]; reject: [proposal: Proposal] }>()
</script>

<template>
  <section>
    <details>
      <summary>Your email says that {{ rejections.length }} applications were rejected</summary>
      <template v-for="rejection in rejections" :key="keyOf(rejection)">
        <h3>{{ rejection.company }}: {{ rejection.role || '(no role)' }}</h3>
        <ProposalCard
          :proposal="rejection"
          :saving="saving"
          @accept="$emit('accept', rejection)"
          @reject="$emit('reject', rejection)"
        />
      </template>
    </details>
    <BaseButton :disabled="saving" @click="$emit('acceptAll')">Accept all {{ rejections.length }}</BaseButton>
  </section>
</template>

<style scoped>
section {
  display: flex;
  flex-wrap: wrap;
  align-items: start;
  justify-content: space-between;
  gap: 0.5rem;
  margin-bottom: 1rem;
  padding: 0.7rem 1rem;
  border: 1px solid var(--line);
  background: var(--panel);
}
details {
  flex: 1;
}
summary {
  cursor: pointer;
}
h3 {
  margin: 1rem 0 0.4rem;
  font-size: 1rem;
}
</style>
