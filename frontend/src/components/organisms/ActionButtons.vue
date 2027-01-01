<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'

import { makeBackup } from '@/api/actions'
import { useAction } from '@/api/useAction'
import { useWork } from '@/api/useWork'
import BaseButton from '@/components/atoms/BaseButton.vue'
import MessageText from '@/components/atoms/MessageText.vue'
import ProblemMessage from '@/components/molecules/ProblemMessage.vue'
import { saveFile } from '@/saveFile'
import { workText } from '@/workText'

const router = useRouter()
const { running, message, problem, run } = useAction()
const work = useWork(['email', 'jobs'], ({ kind, found }) => {
  // The list of all jobs starts with the ones that I just applied to, so the new ones are easy to miss there.
  if (kind === 'jobs' && found) void router.push({ path: '/', query: { show: 'to apply' } })
})
const { all, justEnded, problem: workProblem } = work
const shown = computed(() => all.value.filter((item) => item.running || justEnded.value.includes(item.kind)))

const backup = () =>
  run('backup', async () => {
    saveFile(await makeBackup(), `job-finder-${new Date().toISOString().slice(0, 10)}.dump`)
    return 'The backup is in your downloads. It contains your email, so do not share it.'
  })
</script>

<template>
  <div class="buttons">
    <BaseButton :disabled="work.isRunning('email')" @click="work.start('email')">Check email</BaseButton>
    <BaseButton :disabled="work.isRunning('jobs')" @click="work.start('jobs')">Find new jobs</BaseButton>
    <BaseButton :disabled="running !== ''" @click="backup">Make a backup</BaseButton>
  </div>
  <MessageText v-for="item in shown" :key="item.kind" class="message">{{ workText(item) }}</MessageText>
  <MessageText v-if="running || message" class="message">{{ message || 'Making a backup…' }}</MessageText>
  <ProblemMessage v-if="workProblem" class="message" :problem="workProblem" />
  <ProblemMessage v-if="problem" class="message" :problem="problem" />
</template>

<style scoped>
.buttons {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
}
.buttons button {
  border-color: var(--on-band);
  background: var(--on-band);
  color: #fff;
  font-weight: 600;
}
.message {
  flex-basis: 100%;
  margin: 0;
}
</style>
