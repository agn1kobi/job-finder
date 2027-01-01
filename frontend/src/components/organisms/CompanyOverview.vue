<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { correctWebsite, forgetLook, getCompany, join, lookAt } from '@/api/companies'
import { useAction } from '@/api/useAction'
import { useRequest } from '@/api/useRequest'
import { pageStatus } from '@/companies/pageStatus'
import BaseButton from '@/components/atoms/BaseButton.vue'
import DataTable from '@/components/atoms/DataTable.vue'
import OutsideLink from '@/components/atoms/OutsideLink.vue'
import ProblemMessage from '@/components/molecules/ProblemMessage.vue'
import SortHeader from '@/components/molecules/SortHeader.vue'
import StageLabel from '@/components/molecules/StageLabel.vue'
import WebsiteForm from '@/components/molecules/WebsiteForm.vue'
import { inOrder } from '@/inOrder'

const { id } = defineProps<{ id: string }>()

const { data: company, problem, load } = useRequest(() => getCompany(id))
const status = computed(() => company.value && pageStatus(company.value))

const route = useRoute()
const router = useRouter()
const order = computed(() => String(route.query.sort ?? '-posted'))
const jobs = computed(() =>
  inOrder(company.value?.jobs ?? [], (job) => job.postedOn, order.value === '-posted'),
)
const { running, problem: refused, run } = useAction()

const setLook = (send: typeof lookAt) =>
  run('look', async () => {
    company.value = await send(id)
    return ''
  })

// Reading the website can fail after the address is saved, so show what is known then.
const saveWebsite = (website: string) =>
  run('website', async () => {
    try {
      company.value = await correctWebsite(id, website)
    } catch (error) {
      await load()
      throw error
    }
    return ''
  })

const joinInto = (into: string) =>
  run(into, async () => {
    await join(id, into)
    await router.replace(`/companies/${into}`)
    return ''
  })
</script>

<template>
  <ProblemMessage v-if="problem" :problem="problem" />
  <ProblemMessage v-if="refused" :problem="refused" />
  <template v-if="company">
    <h2>{{ company.name }}</h2>
    <dl>
      <template v-if="company.otherNames.length">
        <dt>Also called</dt>
        <dd>{{ company.otherNames.join(', ') }}</dd>
      </template>
      <dt>Sponsor register</dt>
      <dd>{{ company.onRegister ? `yes, KvK ${company.kvk}` : 'not on it, or under another name' }}</dd>
      <dt>Website</dt>
      <dd>
        <OutsideLink v-if="company.website" :to="company.website">{{ company.website }}</OutsideLink>
        <template v-else>not known</template>
        <small v-if="company.websiteIsGuess">Found by name, so check that it is this company.</small>
        <WebsiteForm
          :key="company.website"
          :website="company.website"
          :busy="running === 'website'"
          @save="saveWebsite"
        />
      </dd>
      <dt>Jobs page</dt>
      <dd>
        <OutsideLink v-if="company.jobsPage" :to="company.jobsPage.address">{{
          company.jobsPage.address
        }}</OutsideLink>
        <small :class="{ bad: status?.bad }">{{ status?.text }}</small>
      </dd>
      <template v-if="company.needsCheck || company.lookedAt">
        <dt>Checked by hand</dt>
        <dd>
          {{ company.lookedAt ? `on ${company.lookedAt.slice(0, 10)}` : 'not yet' }}
          <BaseButton v-if="company.needsCheck" :disabled="running !== ''" @click="setLook(lookAt)"
            >I looked</BaseButton
          >
          <BaseButton v-else :disabled="running !== ''" @click="setLook(forgetLook)">Undo</BaseButton>
        </dd>
      </template>
      <template v-if="company.note">
        <dt>Note</dt>
        <dd>{{ company.note }}</dd>
      </template>
    </dl>

    <template v-if="company.similar.length">
      <h3>Is it one of these on the register?</h3>
      <p>Its applications move to the company you choose. You cannot undo this here.</p>
      <DataTable :columns="['Name', 'KvK', '']">
        <tr v-for="other in company.similar" :key="other.id">
          <td>{{ other.name }}</td>
          <td>{{ other.kvk }}</td>
          <td>
            <BaseButton :disabled="running !== ''" @click="joinInto(other.id)">Same company</BaseButton>
          </td>
        </tr>
      </DataTable>
    </template>

    <h3>My applications ({{ company.applications.length }})</h3>
    <DataTable v-if="company.applications.length" :columns="['Role', 'Stage', 'Applied', 'Note']">
      <tr v-for="row in company.applications" :key="row.id">
        <td>
          <RouterLink :to="`/applications/${row.id}`">{{ row.role || '(no role)' }}</RouterLink>
        </td>
        <td><StageLabel :stage="row.stage" /></td>
        <td>{{ row.dateApplied }}</td>
        <td>{{ row.note }}</td>
      </tr>
    </DataTable>
    <p v-else>None.</p>

    <h3>Open jobs ({{ company.jobs.length }})</h3>
    <DataTable v-if="company.jobs.length" :columns="['Role', 'Place']">
      <template #head>
        <SortHeader
          name="posted"
          :order="order"
          down-first
          @sort="router.replace({ query: { ...route.query, sort: $event } })"
        />
      </template>
      <tr v-for="job in jobs" :key="job.id">
        <td>
          <OutsideLink :to="job.link">{{ job.role }}</OutsideLink>
        </td>
        <td>{{ job.location }}</td>
        <td>{{ job.postedOn || 'unknown' }}</td>
      </tr>
    </DataTable>
    <p v-else>None that we know of.</p>
  </template>
</template>

<style scoped>
h2 {
  margin: 0 0 1rem;
  font-size: 1.05rem;
}
h3 {
  margin: 2rem 0 0.5rem;
  font-size: 1rem;
}
dl {
  display: grid;
  grid-template-columns: max-content 1fr;
  gap: 0.6rem 1.5rem;
  margin: 0;
}
dt {
  color: var(--muted);
}
dd {
  margin: 0;
  overflow-wrap: anywhere;
}
small {
  display: block;
  color: var(--muted);
}
small.bad {
  color: var(--bad);
}
</style>
