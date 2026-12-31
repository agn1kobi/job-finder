<script setup lang="ts">
defineProps<{ columns: string[] }>()
</script>

<template>
  <div class="scroll">
    <table>
      <thead>
        <tr>
          <th v-for="column in columns" :key="column">{{ column }}</th>
        </tr>
      </thead>
      <tbody>
        <slot />
      </tbody>
    </table>
  </div>
</template>

<style scoped>
.scroll {
  overflow-x: auto;
}
table {
  width: 100%;
  border-collapse: collapse;
  background: var(--panel);
}
th {
  padding: 0.5rem;
  color: var(--muted);
  font: 600 0.75rem var(--mono);
  letter-spacing: 0.05em;
  text-align: left;
  text-transform: uppercase;
}
:slotted(td) {
  padding: 0.5rem;
  border-top: 1px solid var(--line);
  vertical-align: top;
  overflow-wrap: anywhere;
}
</style>
