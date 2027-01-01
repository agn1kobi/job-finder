<script setup lang="ts">
import { ref } from 'vue'

import type { Application } from '@/api/applications'
import { changed } from '@/api/changes'
import { addFromEmail, ignoreEmail, placeEmail, type UnclearEmail } from '@/api/emails'
import { useAction } from '@/api/useAction'
import BaseButton from '@/components/atoms/BaseButton.vue'
import MessageText from '@/components/atoms/MessageText.vue'
import EmailLine from '@/components/molecules/EmailLine.vue'
import EmailPlace from '@/components/molecules/EmailPlace.vue'
import ProblemMessage from '@/components/molecules/ProblemMessage.vue'

defineProps<{ emails: UnclearEmail[]; applications: Application[] }>()

const opened = ref('')
const { running, message, problem, run } = useAction()

const decide = (email: UnclearEmail, work: () => Promise<string>) =>
  run(email.id, async () => {
    const done = await work()
    changed()
    return done
  })

const saved = ({ company, role, stage }: Application) =>
  `Saved at ${company}: ${role || '(no role)'}, which is "${stage}".`

const place = (email: UnclearEmail, application: string) =>
  decide(email, async () => saved(await placeEmail(email.id, application)))
const add = (email: UnclearEmail, company: string, role: string) =>
  decide(email, async () => saved(await addFromEmail(email.id, company, role)))
const ignore = (email: UnclearEmail) =>
  decide(email, async () => {
    await ignoreEmail(email.id)
    return 'Ignored.'
  })
</script>

<template>
  <ProblemMessage v-if="problem" :problem="problem" />
  <MessageText v-if="message">{{ message }}</MessageText>
  <details v-if="emails.length" class="unclear">
    <summary>
      {{ emails.length === 1 ? '1 email' : `${emails.length} emails` }} to review, because it is not clear
      which application it is about
    </summary>
    <div v-for="email in emails" :key="email.id" class="email">
      <EmailLine :email="email" />
      <EmailPlace
        v-if="opened === email.id"
        :email="email"
        :applications="applications"
        :saving="running !== ''"
        @place="place(email, $event)"
        @add="(company, role) => add(email, company, role)"
        @ignore="ignore(email)"
      />
      <BaseButton v-else @click="opened = email.id">Choose an application</BaseButton>
    </div>
  </details>
</template>

<style scoped>
.unclear {
  margin-bottom: 1rem;
}
summary {
  color: var(--muted);
  cursor: pointer;
}
.email {
  padding-bottom: 0.8rem;
  border-bottom: 1px solid var(--line);
}
</style>
