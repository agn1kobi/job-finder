<script setup lang="ts">
import { ref } from 'vue'

import { getJobText, getLetter, type Letter } from '@/api/letters'
import { useAction } from '@/api/useAction'
import { useRequest } from '@/api/useRequest'
import BaseButton from '@/components/atoms/BaseButton.vue'
import MessageText from '@/components/atoms/MessageText.vue'
import OutsideLink from '@/components/atoms/OutsideLink.vue'
import ProblemMessage from '@/components/molecules/ProblemMessage.vue'

const { id } = defineProps<{ id: string }>()

const { data: letter, problem } = useRequest(() => getLetter(id))
const { running, message, problem: unreadable, run } = useAction()
const job = ref('')

const copy = ({ instructions }: Letter) =>
  run('copy', async () => {
    try {
      await navigator.clipboard.writeText(`${instructions}\n\n<job>\n${job.value}\n</job>`)
    } catch {
      return 'Your browser does not let this page copy.'
    }
    return 'Copied. Now paste it in your Claude chat.'
  })

void run('read', async () => {
  job.value = await getJobText(id)
  return ''
})
</script>

<template>
  <ProblemMessage v-if="problem" :problem="problem" />
  <template v-if="letter">
    <ProblemMessage v-if="unreadable" :problem="unreadable" />
    <MessageText v-if="message">{{ message }}</MessageText>
    <h2>
      {{ letter.company }}:
      <OutsideLink v-if="letter.link" :to="letter.link">{{ letter.role || '(no role)' }}</OutsideLink>
      <template v-else>{{ letter.role || '(no role)' }}</template>
    </h2>
    <p>
      Copy the question and paste it in a Claude chat that has your CVs, career-context.md and
      letter-standards.md. Claude writes the letter there.
    </p>
    <BaseButton :disabled="running !== '' || !job.trim()" @click="copy(letter)"
      >Copy the question for Claude</BaseButton
    >
    <label>
      The job, and the questions for applicants if there are any
      <textarea
        v-model="job"
        rows="20"
        :disabled="running === 'read'"
        :placeholder="running === 'read' ? 'Reading the job…' : 'Paste or describe the job here'"
      />
    </label>
  </template>
</template>

<style scoped>
h2 {
  margin: 0 0 1rem;
  font-size: 1.05rem;
}
label {
  display: block;
  margin-top: 1rem;
  color: var(--muted);
}
textarea {
  display: block;
  box-sizing: border-box;
  width: 100%;
  margin: 0.3rem 0 0.7rem;
  padding: 0.6rem 0.7rem;
  border: 1px solid var(--line);
  border-radius: 4px;
  background: var(--panel);
  color: var(--ink);
  font: inherit;
  resize: vertical;
}
</style>
