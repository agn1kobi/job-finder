<script setup lang="ts">
import { ref } from 'vue'

import { getHistory, unmarkDuplicate, type Application } from '@/api/applications'
import { changed } from '@/api/changes'
import { useAction } from '@/api/useAction'
import { useRequest } from '@/api/useRequest'
import BaseButton from '@/components/atoms/BaseButton.vue'
import MessageText from '@/components/atoms/MessageText.vue'
import OutsideLink from '@/components/atoms/OutsideLink.vue'
import EmailLine from '@/components/molecules/EmailLine.vue'
import ProblemMessage from '@/components/molecules/ProblemMessage.vue'
import StageLabel from '@/components/molecules/StageLabel.vue'
import EmailMove from '@/components/organisms/EmailMove.vue'
import { useEmailChoice } from '@/emails/useEmailChoice'

const { id } = defineProps<{ id: string }>()

const { data: history, problem } = useRequest(() => getHistory(id))
const { running, message, problem: undoProblem, run } = useAction()
const choice = useEmailChoice()
const { message: moved, problem: moveProblem } = choice
const moving = ref('')

const undo = (duplicate: Application) =>
  run(duplicate.id, async () => {
    await unmarkDuplicate(duplicate.id)
    changed()
    return `${duplicate.company}: ${duplicate.role} is back in your list.`
  })
</script>

<template>
  <ProblemMessage v-if="problem" :problem="problem" />
  <ProblemMessage v-if="undoProblem" :problem="undoProblem" />
  <MessageText v-if="message">{{ message }}</MessageText>
  <ProblemMessage v-if="moveProblem" :problem="moveProblem" />
  <MessageText v-if="moved">{{ moved }}</MessageText>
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
    <p><RouterLink :to="`/applications/${id}/letter`">Motivation letter</RouterLink></p>
    <section v-if="history.duplicates.length">
      <h3>Duplicates</h3>
      <p v-for="duplicate in history.duplicates" :key="duplicate.id" class="duplicate">
        <span>
          {{ duplicate.company }}:
          <OutsideLink v-if="duplicate.link" :to="duplicate.link">{{ duplicate.role }}</OutsideLink>
          <template v-else>{{ duplicate.role || '(no role)' }}</template>
        </span>
        <BaseButton :disabled="running !== ''" @click="undo(duplicate)">Not a duplicate</BaseButton>
      </p>
    </section>
    <div v-for="email in history.emails" :key="email.id">
      <EmailLine :email="email" />
      <EmailMove
        v-if="moving === email.id"
        :email="email"
        :from="history.application"
        :saving="choice.running.value !== ''"
        @place="choice.place(email.id, $event)"
        @add="(company, role) => choice.add(email.id, company, role)"
      />
      <BaseButton v-else-if="email.result" @click="moving = email.id">Not about this application</BaseButton>
    </div>
    <p v-if="!history.emails.length">No emails that are clearly about this application.</p>
    <p class="note">Emails that you sent are not here, because the app only stores what you receive.</p>
  </template>
</template>

<style scoped>
.note {
  color: var(--muted);
}
.duplicate {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.6rem;
}
h3 {
  margin: 1rem 0 0;
  font-size: 1rem;
}
h2 {
  margin: 0;
  font-size: 1.05rem;
}
</style>
