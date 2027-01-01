<script setup lang="ts">
import { downloadRegister } from '@/api/actions'
import { changed } from '@/api/changes'
import { useAction } from '@/api/useAction'
import { useWork } from '@/api/useWork'
import BaseButton from '@/components/atoms/BaseButton.vue'
import MessageText from '@/components/atoms/MessageText.vue'
import ProblemMessage from '@/components/molecules/ProblemMessage.vue'
import { workText } from '@/workText'

const { running, message, problem, run } = useAction()
const { all, problem: workProblem, isRunning, start } = useWork(['websites'])

const register = () =>
  run('register', async () => {
    return `${String(await downloadRegister())} companies are on the register. Now find the websites of the new ones.`
  }).finally(changed)
</script>

<template>
  <section>
    <h2>Which companies can sponsor me?</h2>
    <p>
      Download the register now and then. After that, find the websites and jobs pages of the new companies.
      That also searches again for companies without jobs, when the search got better.
    </p>
    <div class="buttons">
      <BaseButton :disabled="running !== ''" @click="register">Download the register</BaseButton>
      <BaseButton :disabled="isRunning('websites')" @click="start('websites')">Find websites</BaseButton>
    </div>
    <MessageText v-if="running || message">{{ message || 'Downloading the register…' }}</MessageText>
    <MessageText v-for="item in all" :key="item.kind">{{ workText(item) }}</MessageText>
    <ProblemMessage v-if="workProblem" :problem="workProblem" />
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
