<script setup lang="ts">
import { ref } from 'vue'

import type { Application } from '@/api/applications'
import { changed } from '@/api/changes'
import { addFromEmail, ignoreEmail, placeEmail, type UnmatchedEmail } from '@/api/proposals'
import { useAction } from '@/api/useAction'
import BaseButton from '@/components/atoms/BaseButton.vue'
import MessageText from '@/components/atoms/MessageText.vue'
import EmailLine from '@/components/molecules/EmailLine.vue'
import EmailPlace from '@/components/molecules/EmailPlace.vue'
import ProblemMessage from '@/components/molecules/ProblemMessage.vue'

defineProps<{ emails: UnmatchedEmail[]; applications: Application[] }>()

const opened = ref('')
const { running, message, problem, run } = useAction()

const decide = (email: UnmatchedEmail, work: () => Promise<string>) =>
  run(email.id, async () => {
    const done = await work()
    changed()
    return done
  })

const saved = ({ company, role, stage }: Application) =>
  `Saved at ${company}: ${role || '(no role)'}, which is "${stage}".`

const place = (email: UnmatchedEmail, application: string) =>
  decide(email, async () => saved(await placeEmail(email.id, application)))
const add = (email: UnmatchedEmail, company: string, role: string) =>
  decide(email, async () => saved(await addFromEmail(email.id, company, role)))
const ignore = (email: UnmatchedEmail) =>
  decide(email, async () => {
    await ignoreEmail(email.id)
    return 'Ignored.'
  })
</script>

<template>
  <ProblemMessage v-if="problem" :problem="problem" />
  <MessageText v-if="message">{{ message }}</MessageText>
  <details v-if="emails.length" class="unmatched">
    <summary>
      {{ emails.length }} {{ emails.length === 1 ? 'email' : 'emails' }} about an application, but not clear
      which one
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
.unmatched {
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
