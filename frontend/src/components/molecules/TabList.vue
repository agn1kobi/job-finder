<script setup lang="ts">
defineProps<{ tabs: { name: string; count: number }[]; current: string }>()
defineEmits<{ choose: [name: string] }>()
</script>

<template>
  <nav aria-label="Which applications">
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
  border-bottom: 1px solid var(--line);
}
button {
  padding: 0.5rem 0.8rem;
  border: 0;
  border-bottom: 3px solid transparent;
  background: none;
  color: var(--muted);
  font: inherit;
  cursor: pointer;
}
button:hover {
  color: var(--ink);
}
button[aria-current] {
  border-bottom-color: var(--accent);
  color: var(--ink);
  font-weight: 600;
}
.count {
  color: var(--muted);
  font: 0.8rem var(--mono);
}
</style>
