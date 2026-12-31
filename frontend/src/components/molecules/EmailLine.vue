<script setup lang="ts">
import type { Email } from '@/api/applications'
import OutsideLink from '@/components/atoms/OutsideLink.vue'

defineProps<{ email: Email }>()

const time = new Intl.DateTimeFormat('en-GB', { dateStyle: 'medium', timeStyle: 'short' })
</script>

<template>
  <p>
    <time :datetime="email.sentAt">{{ time.format(new Date(email.sentAt)) }}</time>, {{ email.from }}:
    <OutsideLink :to="`https://mail.google.com/mail/#all/${email.id}`">{{
      email.subject || '(no subject)'
    }}</OutsideLink>
    <template v-if="email.result">, seems to say "{{ email.result }}"</template>
  </p>
</template>

<style scoped>
p {
  margin: 0.8rem 0 0.4rem;
}
time {
  font: 0.85rem var(--mono);
}
</style>
