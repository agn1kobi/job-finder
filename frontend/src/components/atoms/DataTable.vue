<script setup lang="ts">
defineProps<{ columns: string[] }>()
</script>

<template>
  <div class="scroll">
    <table>
      <thead>
        <tr>
          <th v-for="column in columns" :key="column">{{ column }}</th>
          <slot name="head" />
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
thead {
  background: var(--head);
}
th {
  padding: 0.6rem 0.5rem;
  color: var(--on-head);
  font-weight: 600;
  text-align: left;
}
:slotted(td) {
  padding: 0.5rem;
  border-top: 1px solid var(--line);
  vertical-align: top;
  overflow-wrap: anywhere;
}
</style>
