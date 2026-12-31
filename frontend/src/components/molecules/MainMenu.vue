<script setup lang="ts">
defineProps<{ proposals: number }>()
</script>

<template>
  <nav aria-label="Pages">
    <RouterLink to="/">Applications</RouterLink>
    <RouterLink to="/companies">Companies</RouterLink>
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
  gap: 0.25rem;
}
a {
  padding: 0.35rem 0.8rem;
  border-radius: 4px;
  color: var(--on-band);
  font-weight: 600;
  text-decoration: none;
}
a:hover {
  text-decoration: underline;
}
a[aria-current] {
  background: var(--on-band);
  color: var(--band);
}
strong {
  padding: 0 0.45em;
  border-radius: 1em;
  background: var(--bad);
  color: var(--panel);
  font-size: 0.8rem;
}
</style>
