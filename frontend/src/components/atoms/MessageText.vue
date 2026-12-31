<template>
  <p role="status"><slot /></p>
</template>

<style scoped>
p {
  margin: 0 0 1rem;
  padding: 0.6rem 1rem;
  border-left: 4px solid var(--accent);
  background: var(--panel);
  color: var(--ink);
}
</style>
