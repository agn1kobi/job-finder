<script setup lang="ts">
defineProps<{ tabs: { name: string; count: number }[]; current: string; label: string }>()
defineEmits<{ choose: [name: string] }>()
</script>

<template>
  <nav :aria-label="label">
    <button
      v-for="tab in tabs"
      :key="tab.name"
      type="button"
      :aria-current="tab.name === current ? 'page' : undefined"
      @click="$emit('choose', tab.name)"
    >
      {{ tab.name }} <span class="count">{{ tab.count }}</span>
    </button>
  </nav>
</template>

<style scoped>
nav {
  display: flex;
  flex-wrap: wrap;
}
button {
  padding: 0.5rem 0.9rem;
  border: 0;
  border-radius: 4px 4px 0 0;
  background: none;
  color: var(--muted);
  font: inherit;
  cursor: pointer;
}
button:hover {
  color: var(--ink);
}
button[aria-current] {
  background: var(--head);
  color: var(--on-head);
  font-weight: 600;
}
.count {
  font-size: 0.8rem;
  opacity: 0.8;
}
</style>
