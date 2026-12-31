<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { columns, groups, isIn, sorted } from '@/applications/list'
import { useApplications } from '@/applications/useApplications'
import BaseButton from '@/components/atoms/BaseButton.vue'
import ApplicationRow from '@/components/molecules/ApplicationRow.vue'
import ProblemMessage from '@/components/molecules/ProblemMessage.vue'
import SortHeader from '@/components/molecules/SortHeader.vue'
import TabList from '@/components/molecules/TabList.vue'

const firstRows = 50

const { rows, problem, message, saving, move } = useApplications()
const route = useRoute()
const router = useRouter()
const showAll = ref(false)

const group = computed(() => String(route.query.show ?? 'all'))
const order = computed(() => String(route.query.sort ?? '-applied'))
const tabs = computed(() =>
  groups.map((name) => ({ name, count: rows.value?.filter((row) => isIn(name, row)).length ?? 0 })),
)
const found = computed(() => sorted(rows.value?.filter((row) => isIn(group.value, row)) ?? [], order.value))
const shown = computed(() => (showAll.value ? found.value : found.value.slice(0, firstRows)))

function look(part: { show?: string; sort?: string }) {
  void router.replace({ query: { ...route.query, ...part } })
}
</script>

<template>
  <ProblemMessage v-if="problem" :problem="problem" />
  <p class="message" role="status">{{ message }}</p>
  <template v-if="rows">
    <TabList :tabs="tabs" :current="group" @choose="look({ show: $event })" />
    <div class="scroll">
      <table>
        <thead>
          <tr>
            <SortHeader
              v-for="name in columns"
              :key="name"
              :name="name"
              :order="order"
              @sort="look({ sort: $event })"
            />
            <th>Change</th>
          </tr>
        </thead>
        <tbody>
          <ApplicationRow
            v-for="row in shown"
            :key="row.id"
            :row="row"
            :saving="saving === row.id"
            @move="move(row, $event)"
          />
        </tbody>
      </table>
    </div>
    <p v-if="!found.length">Nothing here.</p>
    <BaseButton v-if="shown.length < found.length" @click="showAll = true"
      >Show all {{ found.length }}</BaseButton
    >
  </template>
</template>

<style scoped>
.message:empty {
  display: none;
}
.message {
  margin: 0 0 1rem;
  padding: 0.6rem 1rem;
  border-left: 4px solid var(--accent);
  background: var(--panel);
}
.scroll {
  overflow-x: auto;
  margin-bottom: 1rem;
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
</style>
