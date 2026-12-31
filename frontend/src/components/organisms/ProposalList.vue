<script setup lang="ts">
import { changed } from '@/api/changes'
import { accept, getProposals, reject, type Proposal } from '@/api/proposals'
import { useAction } from '@/api/useAction'
import { useRequest } from '@/api/useRequest'
import MessageText from '@/components/atoms/MessageText.vue'
import ProblemMessage from '@/components/molecules/ProblemMessage.vue'
import ProposalCard from '@/components/molecules/ProposalCard.vue'

const { data: proposals, problem: loadProblem } = useRequest(getProposals)
const { running, message, problem, run } = useAction()

const keyOf = (proposal: Proposal) => proposal.emails.map((email) => email.id).join()

const acceptIt = (proposal: Proposal) =>
  run(keyOf(proposal), async () => {
    const now = await accept(proposal)
    hide(proposal)
    return `Saved: ${now.company}: ${now.role} is now "${now.stage}".`
  })

const rejectIt = (proposal: Proposal) =>
  run(keyOf(proposal), async () => {
    await reject(proposal)
    hide(proposal)
    return 'Rejected. These emails will not propose this again.'
  })

function hide(proposal: Proposal) {
  proposals.value = proposals.value?.filter((other) => other !== proposal)
  changed()
}
</script>

<template>
  <p>Your email says that these applications changed. Nothing changes until you accept it.</p>
  <ProblemMessage v-if="problem ?? loadProblem" :problem="(problem ?? loadProblem)!" />
  <MessageText v-if="message">{{ message }}</MessageText>
  <ProposalCard
    v-for="proposal in proposals"
    :key="keyOf(proposal)"
    :proposal="proposal"
    :saving="running !== ''"
    @accept="acceptIt(proposal)"
    @reject="rejectIt(proposal)"
  />
  <p v-if="proposals?.length === 0">Nothing to decide.</p>
</template>
