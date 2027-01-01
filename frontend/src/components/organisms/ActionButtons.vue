<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'

import { findJobs, makeBackup, roleTypes, type RoleType } from '@/api/actions'
import { changed } from '@/api/changes'
import { useAction } from '@/api/useAction'
import { useWork } from '@/api/useWork'
import BaseButton from '@/components/atoms/BaseButton.vue'
import MessageText from '@/components/atoms/MessageText.vue'
import ProblemMessage from '@/components/molecules/ProblemMessage.vue'
import { saveFile } from '@/saveFile'
import { workText } from '@/workText'

const router = useRouter()
const { running, message, problem, run } = useAction()
const work = useWork(['email', 'jobs'])
const roleType = ref<RoleType>('')
const dates = ref<'latest' | 'undated'>('latest')
const { all, justEnded, problem: workProblem } = work
const shown = computed(() => all.value.filter((item) => item.running || justEnded.value.includes(item.kind)))

const nothingFound = (undatedLeft: number) => {
  const refresh = 'Click "Refresh jobs" to look for more.'
  if (dates.value === 'undated') return `No jobs of this type without a date could be added. ${refresh}`
  const left = undatedLeft
    ? `Without a date: ${String(undatedLeft)} left, choose "without a date" to see them. `
    : ''
  return `No jobs of this type from the last 90 days are left. ${left}${refresh}`
}

const find = () =>
  run('find', async () => {
    const { added, undatedLeft } = await findJobs(roleType.value, dates.value === 'undated')
    if (!added) return nothingFound(undatedLeft)
    changed()
    // The list of all jobs starts with the ones that I just applied to, so the new ones are easy to miss there.
    await router.push({ path: '/', query: { show: 'to apply' } })
    return `${String(added)} new ${added === 1 ? 'job' : 'jobs'} added under "to apply".`
  })

const backup = () =>
  run('backup', async () => {
    saveFile(await makeBackup(), `job-finder-${new Date().toISOString().slice(0, 10)}.dump`)
    return 'The backup is in your downloads. It contains your email, so do not share it.'
  })
</script>

<template>
  <div class="buttons">
    <BaseButton :disabled="work.isRunning('email')" @click="work.start('email')">Check email</BaseButton>
    <BaseButton :disabled="work.isRunning('jobs')" @click="work.start('jobs')">Refresh jobs</BaseButton>
    <BaseButton :disabled="running !== ''" @click="find">Find new jobs</BaseButton>
    <select v-model="roleType" aria-label="Type of role">
      <option v-for="(name, type) in roleTypes" :key="type" :value="type">{{ name }}</option>
    </select>
    <select v-model="dates" aria-label="Date of the job">
      <option value="latest">latest</option>
      <option value="undated">without a date</option>
    </select>
    <BaseButton :disabled="running !== ''" @click="backup">Make a backup</BaseButton>
  </div>
  <MessageText v-for="item in shown" :key="item.kind" class="message">{{ workText(item) }}</MessageText>
  <MessageText v-if="running || message" class="message">{{
    message || (running === 'find' ? 'Looking for new jobs…' : 'Making a backup…')
  }}</MessageText>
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
select {
  padding: 0 0.4rem;
  border: 1px solid var(--on-band);
  border-radius: 4px;
  background: var(--band);
  color: var(--on-band);
  font: inherit;
}
.message {
  flex-basis: 100%;
  margin: 0;
}
</style>
