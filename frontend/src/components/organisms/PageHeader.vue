<script setup lang="ts">
import { getStatus } from '@/api/status'
import { useRequest } from '@/api/useRequest'
import SignalLamp from '@/components/atoms/SignalLamp.vue'
import MainMenu from '@/components/molecules/MainMenu.vue'
import ProblemMessage from '@/components/molecules/ProblemMessage.vue'

const { data: status, problem } = useRequest(getStatus)
</script>

<template>
  <MainMenu :proposals="status?.proposals ?? 0" />
  <ProblemMessage v-if="problem" :problem="problem" />
  <ul v-if="status" class="status" aria-label="How fresh the data is">
    <li v-for="item in status.data" :key="item.text" :class="{ bad: item.bad }">
      <SignalLamp :signal="item.bad ? 'bad' : 'good'" />
      {{ item.text }}
    </li>
  </ul>
</template>

<style scoped>
.status {
  display: flex;
  flex-wrap: wrap;
  gap: 0.3rem 1.5rem;
  margin: 0.8rem 0 0;
  padding: 0;
  list-style: none;
  color: var(--muted);
  font-size: 0.85rem;
}
li {
  display: flex;
  align-items: center;
  gap: 0.5em;
}
.bad {
  color: var(--bad);
}
</style>
