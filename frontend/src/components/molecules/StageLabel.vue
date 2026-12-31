<script setup lang="ts">
import type { Stage } from '@/api/applications'
import SignalLamp, { type Signal } from '@/components/atoms/SignalLamp.vue'

defineProps<{ stage: Stage }>()

const signals: Record<Stage, Signal> = {
  'to apply': 'waiting',
  applied: 'busy',
  'in progress': 'good',
  rejected: 'bad',
  closed: 'off',
  skipped: 'off',
}
</script>

<template>
  <span class="stage"><SignalLamp :signal="signals[stage]" /> {{ stage }}</span>
</template>

<style scoped>
.stage {
  display: inline-flex;
  align-items: center;
  gap: 0.5em;
  white-space: nowrap;
}
</style>
