<script setup lang="ts">
import { getHistory } from '@/api/applications'
import { useRequest } from '@/api/useRequest'
import EmailLine from '@/components/molecules/EmailLine.vue'
import ProblemMessage from '@/components/molecules/ProblemMessage.vue'
import StageLabel from '@/components/molecules/StageLabel.vue'

const { id } = defineProps<{ id: string }>()

const { data: history, problem } = useRequest(() => getHistory(id))
</script>

<template>
  <ProblemMessage v-if="problem" :problem="problem" />
  <template v-if="history">
    <h2>
      <RouterLink :to="`/companies/${history.application.companyId}`">{{
        history.application.company
      }}</RouterLink>: {{ history.application.role || '(no role)' }}
    </h2>
    <p>
      <StageLabel :stage="history.application.stage" />
      <template v-if="history.application.dateApplied"
        >, applied on {{ history.application.dateApplied }}</template
      >
    </p>
    <EmailLine v-for="email in history.emails" :key="email.id" :email="email" />
    <p v-if="!history.emails.length">No emails that are clearly about this application.</p>
    <p class="note">Emails that you sent are not here, because the app only stores what you receive.</p>
  </template>
</template>

<style scoped>
.note {
  color: var(--muted);
}
h2 {
  margin: 0;
  font-size: 1.05rem;
}
</style>
