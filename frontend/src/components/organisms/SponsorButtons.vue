<script setup lang="ts">
import { ref } from 'vue'

import { downloadRegister, findWebsites } from '@/api/actions'
import { changed } from '@/api/changes'
import { useAction } from '@/api/useAction'
import BaseButton from '@/components/atoms/BaseButton.vue'
import MessageText from '@/components/atoms/MessageText.vue'
import ProblemMessage from '@/components/molecules/ProblemMessage.vue'

const { running, message, problem, run } = useAction()
const progress = ref('')

const start = (name: string, first: string, work: () => Promise<string>) => {
  progress.value = first
  return run(name, work).finally(changed)
}

const register = () =>
  start('register', 'Downloading the register…', async () => {
    return `${String(await downloadRegister())} companies are on the register. Now find the websites of the new ones.`
  })

const websites = () =>
  start('websites', 'Looking for websites. The first ones can take a minute…', async () => {
    const { checked, more } = await findWebsites((done, total) => {
      progress.value = `${String(done)} of ${String(total)} companies checked. Leave this page open.`
    })
    if (more)
      return `${String(checked)} companies checked, and there are more. Click "Find websites" again to go on.`
    return checked ? `Done: ${String(checked)} companies checked.` : 'Every company was already checked.'
  })
</script>

<template>
  <section>
    <h2>Which companies can sponsor me?</h2>
    <p>
      Download the register now and then. After that, find the websites and jobs pages of the new companies.
    </p>
    <div class="buttons">
      <BaseButton :disabled="running !== ''" @click="register">Download the register</BaseButton>
      <BaseButton :disabled="running !== ''" @click="websites">Find websites</BaseButton>
    </div>
    <MessageText v-if="running || message">{{ running ? progress : message }}</MessageText>
    <ProblemMessage v-if="problem" :problem="problem" />
  </section>
</template>

<style scoped>
h2 {
  margin: 2rem 0 0.5rem;
  font-size: 1.05rem;
}
.buttons {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
}
</style>
