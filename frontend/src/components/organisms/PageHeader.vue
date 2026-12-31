<script setup lang="ts">
import { computed } from 'vue'

import { getStatus } from '@/api/status'
import { useRequest } from '@/api/useRequest'
import SignalLamp from '@/components/atoms/SignalLamp.vue'
import GmailStatus from '@/components/molecules/GmailStatus.vue'
import MainMenu from '@/components/molecules/MainMenu.vue'
import ProblemMessage from '@/components/molecules/ProblemMessage.vue'
import ActionButtons from '@/components/organisms/ActionButtons.vue'

const { data: status, problem } = useRequest(getStatus)

const warnings = computed(() => status.value?.data.filter((item) => item.bad) ?? [])
const showGmail = computed(
  () => status.value?.canUseGmail && (!status.value.gmailConnected || warnings.value.length > 0),
)
</script>

<template>
  <div class="top">
    <MainMenu :proposals="status?.proposals ?? 0" />
    <ActionButtons />
  </div>
  <ProblemMessage v-if="problem" :problem="problem" />
  <ul v-if="status && (warnings.length || showGmail)" class="status" aria-label="What needs attention">
    <li v-for="item in warnings" :key="item.text" class="bad">
      <SignalLamp signal="bad" />
      {{ item.text }}
    </li>
    <li v-if="showGmail"><GmailStatus :connected="status.gmailConnected" /></li>
  </ul>
</template>

<style scoped>
.top {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.8rem;
  /* From edge to edge, while the text stays in line with the page. */
  padding: 0.7rem max(1.25rem, calc((100vw - 1280px) / 2 + 1.25rem));
  background: var(--band);
  color: var(--on-band);
}
.status {
  display: flex;
  flex-wrap: wrap;
  gap: 0.3rem 1.5rem;
  margin: 0;
  padding: 0.6rem max(1.25rem, calc((100vw - 1280px) / 2 + 1.25rem));
  border-bottom: 1px solid var(--line);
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
