<script setup lang="ts">
import { computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { getCompanies, groups, type Group } from '@/api/companies'
import { useRequest } from '@/api/useRequest'
import DataTable from '@/components/atoms/DataTable.vue'
import CompanyRow from '@/components/molecules/CompanyRow.vue'
import PageButtons from '@/components/molecules/PageButtons.vue'
import ProblemMessage from '@/components/molecules/ProblemMessage.vue'
import SearchField from '@/components/molecules/SearchField.vue'
import TabList from '@/components/molecules/TabList.vue'

const names: Record<Group, string> = { all: 'all', mine: 'my companies', broken: 'jobs page broken' }

const route = useRoute()
const router = useRouter()

const group = computed(() => groups.find((name) => name === route.query.show) ?? 'all')
const search = computed(() => String(route.query.search ?? ''))
const page = computed(() => Math.max(1, Math.trunc(Number(route.query.page)) || 1))

const { data: list, problem, load } = useRequest(() => getCompanies(group.value, search.value, page.value))
watch([group, search, page], load)

const tabs = computed(() => groups.map((name) => ({ name: names[name], count: list.value?.[name] ?? 0 })))

function look(part: { show?: string | undefined; search?: string | undefined; page?: number }) {
  void router.replace({ query: { ...route.query, page: undefined, ...part } })
}
const choose = (tab: string) => {
  look({ show: groups.find((name) => names[name] === tab) })
}
</script>

<template>
  <SearchField label="Search by name" :text="search" @search="look({ search: $event || undefined })" />
  <ProblemMessage v-if="problem" :problem="problem" />
  <template v-if="list">
    <TabList label="Which companies" :tabs="tabs" :current="names[group]" @choose="choose" />
    <DataTable :columns="['Company', 'Website', 'Jobs page', 'My jobs there']">
      <CompanyRow v-for="company in list.companies" :key="company.id" :company="company" />
    </DataTable>
    <p v-if="!list.companies.length">Nothing here.</p>
    <PageButtons :page="page" :size="list.pageSize" :total="list[group]" @go="look({ page: $event })" />
  </template>
</template>
