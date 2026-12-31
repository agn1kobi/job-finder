<script setup lang="ts">
defineProps<{ proposals: number }>()
</script>

<template>
  <nav aria-label="Pages">
    <RouterLink to="/">Applications</RouterLink>
    <RouterLink to="/proposals"
      >Proposed changes <strong v-if="proposals">{{ proposals }}</strong></RouterLink
    >
    <RouterLink to="/data">Data</RouterLink>
  </nav>
</template>

<style scoped>
nav {
  display: flex;
  flex-wrap: wrap;
  gap: 1.2rem;
}
a {
  color: var(--muted);
  text-decoration: none;
}
a:hover,
a[aria-current] {
  color: var(--ink);
}
a[aria-current] {
  text-decoration: underline;
  text-decoration-color: var(--accent);
  text-decoration-thickness: 2px;
  text-underline-offset: 0.4em;
}
strong {
  padding: 0 0.45em;
  border-radius: 1em;
  background: var(--accent);
  color: var(--on-accent);
  font: 700 0.8rem var(--mono);
}
</style>
