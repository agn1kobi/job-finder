<script setup lang="ts">
defineProps<{ connected: string | null }>()

const day = new Intl.DateTimeFormat('en-GB', { day: 'numeric', month: 'long' })
</script>

<template>
  <span v-if="connected">Gmail connected since {{ day.format(new Date(connected)) }}</span>
  <strong v-else>Gmail is not connected.</strong>
  <a href="/gmail/connect">{{ connected ? 'Connect again' : 'Connect Gmail' }}</a>
</template>

<style scoped>
strong {
  color: var(--bad);
}
a {
  margin-left: 0.5em;
}
</style>
