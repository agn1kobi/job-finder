<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { getUnclearEmails } from '@/api/emails'
import { useRequest } from '@/api/useRequest'
import { columns as allColumns, groups, isIn, sorted } from '@/applications/list'
import { useApplications } from '@/applications/useApplications'
import BaseButton from '@/components/atoms/BaseButton.vue'
import MessageText from '@/components/atoms/MessageText.vue'
import ApplicationRow from '@/components/molecules/ApplicationRow.vue'
import DuplicateChoice from '@/components/molecules/DuplicateChoice.vue'
import ProblemMessage from '@/components/molecules/ProblemMessage.vue'
import SortHeader from '@/components/molecules/SortHeader.vue'
import TabList from '@/components/molecules/TabList.vue'
import UnclearEmails from '@/components/organisms/UnclearEmails.vue'

const firstRows = 50

const { rows, problem, message, saving, move, mark } = useApplications()
const { data: unclear, problem: emailProblem } = useRequest(getUnclearEmails)
const route = useRoute()
const router = useRouter()
const showAll = ref(false)
const choosing = ref('')

const group = computed(() => String(route.query.show ?? 'all'))
const order = computed(() => String(route.query.sort ?? '-posted'))
const tabs = computed(() =>
  groups.map((name) => ({ name, count: rows.value?.filter((row) => isIn(name, row)).length ?? 0 })),
)
const found = computed(() => sorted(rows.value?.filter((row) => isIn(group.value, row)) ?? [], order.value))
const showDays = computed(() => found.value.some((row) => row.daysWaiting !== null))
const columns = computed(() => allColumns.filter((name) => name !== 'days' || showDays.value))
const shown = computed(() => (showAll.value ? found.value : found.value.slice(0, firstRows)))

function look(part: { show?: string; sort?: string }) {
  void router.replace({ query: { ...route.query, ...part } })
}
</script>

<template>
  <ProblemMessage v-if="problem" :problem="problem" />
  <MessageText v-if="message">{{ message }}</MessageText>
  <ProblemMessage v-if="emailProblem" :problem="emailProblem" />
  <UnclearEmails :emails="unclear ?? []" :applications="rows ?? []" />
  <template v-if="rows">
    <TabList label="Which applications" :tabs="tabs" :current="group" @choose="look({ show: $event })" />
    <div class="scroll">
      <table>
        <thead>
          <tr>
            <SortHeader
              v-for="name in columns"
              :key="name"
              :name="name"
              :order="order"
              :down-first="name === 'posted'"
              @sort="look({ sort: $event })"
            />
            <th>Change</th>
          </tr>
        </thead>
        <tbody>
          <template v-for="row in shown" :key="row.id">
            <ApplicationRow
              :row="row"
              :saving="saving === row.id"
              :show-days="showDays"
              @move="move(row, $event)"
              @duplicate="choosing = choosing === row.id ? '' : row.id"
            />
            <tr v-if="choosing === row.id" class="below">
              <td :colspan="columns.length + 1">
                <DuplicateChoice
                  :row="row"
                  :applications="rows"
                  :saving="saving === row.id"
                  @choose="mark(row, $event)"
                  @cancel="choosing = ''"
                />
              </td>
            </tr>
          </template>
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
.scroll {
  overflow-x: auto;
  margin-bottom: 1rem;
}
.below td {
  padding: 0 0.5rem;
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
</style>
