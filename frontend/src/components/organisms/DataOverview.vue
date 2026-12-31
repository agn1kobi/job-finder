<script setup lang="ts">
import { getData } from '@/api/data'
import { useRequest } from '@/api/useRequest'
import DataTable from '@/components/atoms/DataTable.vue'
import OutsideLink from '@/components/atoms/OutsideLink.vue'
import EmailLine from '@/components/molecules/EmailLine.vue'
import ProblemMessage from '@/components/molecules/ProblemMessage.vue'

const { data, problem } = useRequest(getData)
</script>

<template>
  <ProblemMessage v-if="problem" :problem="problem" />
  <template v-if="data">
    <h2>Is the data fresh?</h2>
    <p>Websites change without telling us. The app would not crash: jobs would just stop to appear.</p>
    <DataTable :columns="['Data', 'Found last time', 'Could not be read']">
      <tr v-for="item in data.data" :key="item.text">
        <td :class="{ bad: item.bad }">{{ item.text }}</td>
        <td>{{ item.found }}</td>
        <td>{{ item.failed }}</td>
      </tr>
    </DataTable>

    <h2>Which websites seem broken?</h2>
    <p>
      These had jobs before and now have none, or keep failing. Open the address to see why. A company with
      only a few jobs may just have filled them.
    </p>
    <DataTable v-if="data.brokenPages.length" :columns="['Company', 'Jobs before', 'Problem', 'Since']">
      <tr v-for="page in data.brokenPages" :key="page.address">
        <td>
          <OutsideLink :to="page.address">{{ page.company }}</OutsideLink>
        </td>
        <td>{{ page.jobsBefore }}</td>
        <td>{{ page.problem || 'no jobs on the page' }}</td>
        <td>{{ page.since.slice(0, 10) }}</td>
      </tr>
    </DataTable>
    <p v-else>None.</p>

    <h2>What did I write about companies?</h2>
    <DataTable v-if="data.companyNotes.length" :columns="['Company', 'Note', 'Suggested']">
      <tr v-for="note in data.companyNotes" :key="note.company">
        <td>{{ note.company }}</td>
        <td>{{ note.note }}</td>
        <td>{{ note.avoid ? 'never' : 'yes' }}</td>
      </tr>
    </DataTable>
    <p v-else>Nothing yet.</p>

    <h2>Which emails could not be matched? ({{ data.unmatchedEmails.length }})</h2>
    <p>
      These say something about an application, but not clearly which one. Read them, and change the
      application yourself when needed.
    </p>
    <details v-if="data.unmatchedEmails.length">
      <summary>Show them</summary>
      <EmailLine v-for="email in data.unmatchedEmails" :key="email.id" :email="email" />
    </details>
  </template>
</template>

<style scoped>
h2 {
  margin: 2rem 0 0.5rem;
  font-size: 1.05rem;
}
.bad {
  color: var(--bad);
}
</style>
