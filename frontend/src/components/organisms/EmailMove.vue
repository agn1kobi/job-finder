<script setup lang="ts">
import { getApplications, type Application, type Email } from '@/api/applications'
import { useRequest } from '@/api/useRequest'
import EmailPlace from '@/components/molecules/EmailPlace.vue'
import ProblemMessage from '@/components/molecules/ProblemMessage.vue'

const { from } = defineProps<{ email: Email; from: Application; saving: boolean }>()
defineEmits<{ place: [application: string]; add: [company: string, role: string] }>()

const { data: applications, problem } = useRequest(getApplications)
const others = (all: Application[]) => all.filter((row) => row.id !== from.id)
const atCompany = (all: Application[]) =>
  others(all)
    .filter((row) => row.companyId === from.companyId)
    .map((row) => row.id)
</script>

<template>
  <ProblemMessage v-if="problem" :problem="problem" />
  <EmailPlace
    v-if="applications"
    :email="{ ...email, company: from.company, role: '', applications: atCompany(applications) }"
    :applications="others(applications)"
    :saving="saving"
    @place="$emit('place', $event)"
    @add="(company, role) => $emit('add', company, role)"
  />
</template>
