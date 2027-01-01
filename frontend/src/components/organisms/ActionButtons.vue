<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'

import { checkEmail, findJobs, makeBackup } from '@/api/actions'
import { changed } from '@/api/changes'
import { useAction } from '@/api/useAction'
import BaseButton from '@/components/atoms/BaseButton.vue'
import MessageText from '@/components/atoms/MessageText.vue'
import ProblemMessage from '@/components/molecules/ProblemMessage.vue'
import { saveFile } from '@/saveFile'

const router = useRouter()
const { running, message, problem, run } = useAction()
const progress = ref('')

const start = (name: string, first: string, work: () => Promise<string>) => {
  progress.value = first
  return run(name, work).finally(changed)
}

const email = () =>
  start('email', 'Looking for new emails…', async () => {
    const { added, more } = await checkEmail((done, total) => {
      progress.value = `${String(done)} of ${String(total)} new emails stored. Google allows about 100 a minute, so leave this page open.`
    })
    if (more) return `${String(added)} emails stored, and there are more. Click "Check email" again to go on.`
    return `Done: ${String(added)} new ${added === 1 ? 'email' : 'emails'}.`
  })

const jobs = () =>
  start('jobs', 'Downloading the jobs of all companies. This can take a minute…', async () => {
    const added = await findJobs()
    // The list of all jobs starts with the ones that I just applied to, so the new ones are easy to miss there.
    if (added) void router.push({ path: '/', query: { show: 'to apply' } })
    return `${String(added)} new jobs added under "to apply".`
  })

const backup = () =>
  start('backup', 'Making a backup…', async () => {
    saveFile(await makeBackup(), `job-finder-${new Date().toISOString().slice(0, 10)}.dump`)
    return 'The backup is in your downloads. It contains your email, so do not share it.'
  })
</script>

<template>
  <div class="buttons">
    <BaseButton :disabled="running !== ''" @click="email">Check email</BaseButton>
    <BaseButton :disabled="running !== ''" @click="jobs">Find new jobs</BaseButton>
    <BaseButton :disabled="running !== ''" @click="backup">Make a backup</BaseButton>
  </div>
  <MessageText v-if="running || message" class="message">{{ running ? progress : message }}</MessageText>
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
