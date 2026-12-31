<script setup lang="ts">
import type { Proposal } from '@/api/proposals'
import BaseButton from '@/components/atoms/BaseButton.vue'
import EmailLine from '@/components/molecules/EmailLine.vue'
import StageLabel from '@/components/molecules/StageLabel.vue'

defineProps<{ proposal: Proposal; saving: boolean }>()
defineEmits<{ accept: []; reject: [] }>()
</script>

<template>
  <article>
    <template v-if="!proposal.before">
      <h2>{{ proposal.company }}: {{ proposal.role || '(no role)' }}</h2>
      <p>Your email says that you applied here, but it is not in your list yet. Add it?</p>
      <p><StageLabel :stage="proposal.after.stage" />, {{ proposal.after.dateApplied || 'date unknown' }}</p>
    </template>
    <template v-else>
      <p>Your email says that this changed:</p>
      <p v-if="proposal.before.role !== proposal.after.role">Role: unknown → {{ proposal.after.role }}</p>
      <p v-if="proposal.before.stage !== proposal.after.stage">
        <StageLabel :stage="proposal.before.stage" /> → <StageLabel :stage="proposal.after.stage" />
      </p>
      <p v-if="proposal.before.dateApplied !== proposal.after.dateApplied">
        Applied on: {{ proposal.before.dateApplied || 'unknown' }} → {{ proposal.after.dateApplied }}
      </p>
    </template>
    <template v-for="email in proposal.emails" :key="email.id">
      <EmailLine :email="email" />
      <details>
        <summary>Read it</summary>
        <div class="text" tabindex="0" role="region" aria-label="Text of the email">{{ email.text }}</div>
      </details>
    </template>
    <div class="buttons">
      <BaseButton :disabled="saving" @click="$emit('accept')">Accept</BaseButton>
      <BaseButton :disabled="saving" @click="$emit('reject')">Reject</BaseButton>
    </div>
  </article>
</template>

<style scoped>
article {
  margin-bottom: 1rem;
  padding: 1rem;
  border: 1px solid var(--line);
  background: var(--panel);
}
h2 {
  margin: 0;
  font-size: 1.05rem;
}
.text {
  max-height: 20rem;
  overflow-y: auto;
  padding: 0.6rem 1rem;
  background: var(--background);
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.buttons {
  display: flex;
  gap: 0.5rem;
  margin-top: 1rem;
}
</style>
