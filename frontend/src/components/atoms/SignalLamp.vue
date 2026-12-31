<script setup lang="ts">
export type Signal = 'good' | 'bad' | 'busy' | 'waiting' | 'off'

defineProps<{ signal: Signal }>()
</script>

<template>
  <span class="lamp" :class="signal" aria-hidden="true"></span>
</template>

<style scoped>
.lamp {
  display: inline-block;
  flex: none;
  width: 0.6em;
  height: 0.6em;
  border-radius: 50%;
  border: 1.5px solid currentColor;
  background: currentColor;
}
.good {
  color: var(--good);
}
.bad {
  color: var(--bad);
}
.busy {
  color: var(--busy);
}
.waiting {
  color: var(--accent);
}
.off {
  color: var(--muted);
  background: none;
}
</style>
