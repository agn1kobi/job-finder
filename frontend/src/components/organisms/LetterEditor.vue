<script setup lang="ts">
import { computed, ref, shallowRef } from 'vue'

import { getLetter, readJob, saveLetter, type Letter } from '@/api/letters'
import { useAction } from '@/api/useAction'
import BaseButton from '@/components/atoms/BaseButton.vue'
import MessageText from '@/components/atoms/MessageText.vue'
import OutsideLink from '@/components/atoms/OutsideLink.vue'
import ProblemMessage from '@/components/molecules/ProblemMessage.vue'

const { id } = defineProps<{ id: string }>()

const saved = shallowRef<Letter>()
const job = ref('')
const text = ref('')
const { running, message, problem, run } = useAction()

const isChanged = computed(() => job.value !== saved.value?.job || text.value !== saved.value.text)

const readPage = async () => {
  saved.value = await readJob(id)
  job.value = saved.value.job
  return ''
}

const open = () =>
  run('open', async () => {
    saved.value = await getLetter(id)
    job.value = saved.value.job
    text.value = saved.value.text
    return saved.value.job || !saved.value.link ? '' : readPage()
  })

const save = async () => {
  saved.value = await saveLetter(id, job.value, text.value)
  return saved.value
}

const saveAll = () =>
  run('save', async () => {
    await save()
    return 'Saved.'
  })

const copyQuestion = () =>
  run('copy', async () => {
    const { question } = await save()
    try {
      await navigator.clipboard.writeText(question)
    } catch {
      return 'Your browser does not let this page copy.'
    }
    return 'Copied. Paste it in a chat that has your CV and your guidance, and put the letter below.'
  })

void open()
</script>

<template>
  <ProblemMessage v-if="problem" :problem="problem" />
  <MessageText v-if="message">{{ message }}</MessageText>
  <p v-if="running === 'open'">Reading the job…</p>
  <template v-if="saved">
    <h2>
      {{ saved.company }}:
      <OutsideLink v-if="saved.link" :to="saved.link">{{ saved.role || '(no role)' }}</OutsideLink>
      <template v-else>{{ saved.role || '(no role)' }}</template>
    </h2>
    <label>
      The job, and the questions of the company if it has any
      <textarea v-model="job" name="job" rows="14" placeholder="Paste or describe the job here" />
    </label>
    <div class="buttons">
      <BaseButton :disabled="running !== '' || !job.trim()" @click="copyQuestion"
        >Copy the question for Claude</BaseButton
      >
      <BaseButton v-if="saved.link" :disabled="running !== ''" @click="run('read', readPage)"
        >Read the page again</BaseButton
      >
    </div>
    <label>
      My letter
      <textarea v-model="text" name="letter" rows="20" />
    </label>
    <div class="buttons">
      <BaseButton :disabled="running !== '' || !isChanged" @click="saveAll">Save</BaseButton>
      <span v-if="isChanged">Not saved yet</span>
    </div>
  </template>
</template>

<style scoped>
h2 {
  margin: 0 0 1rem;
  font-size: 1.05rem;
}
label {
  display: block;
  color: var(--muted);
}
textarea {
  display: block;
  box-sizing: border-box;
  width: 100%;
  margin-top: 0.3rem;
  padding: 0.6rem 0.7rem;
  border: 1px solid var(--line);
  border-radius: 4px;
  background: var(--panel);
  color: var(--ink);
  font: inherit;
  resize: vertical;
}
.buttons {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem;
  margin: 0.5rem 0 1.5rem;
  color: var(--muted);
}
</style>
