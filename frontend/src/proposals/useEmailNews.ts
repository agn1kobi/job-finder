import { computed } from 'vue'

import { changed } from '@/api/changes'
import { accept, getEmailNews, reject, type Proposal } from '@/api/proposals'
import { useAction } from '@/api/useAction'
import { useRequest } from '@/api/useRequest'

export const keyOf = (proposal: Proposal) => proposal.emails.map((email) => email.id).join()

export function useEmailNews() {
  const { data: news, problem: loadProblem } = useRequest(getEmailNews)
  const { running, message, problem: actionProblem, run } = useAction()

  const proposals = computed(() => news.value?.proposals ?? [])
  const added = computed(() => proposals.value.filter((proposal) => !proposal.before))
  const changeOf = computed(
    () =>
      new Map(
        proposals.value.filter(({ before }) => before).map((proposal) => [proposal.applicationId, proposal]),
      ),
  )

  const decide = (proposal: Proposal, work: () => Promise<string>) =>
    run(keyOf(proposal), async () => {
      const done = await work()
      if (news.value)
        news.value = { ...news.value, proposals: proposals.value.filter((other) => other !== proposal) }
      changed()
      return done
    })

  const acceptIt = (proposal: Proposal) =>
    decide(proposal, async () => {
      const now = await accept(proposal)
      return `Saved: ${now.company}: ${now.role} is now "${now.stage}".`
    })

  const rejectIt = (proposal: Proposal) =>
    decide(proposal, async () => {
      await reject(proposal)
      return 'Rejected. These emails will not propose this again.'
    })

  return {
    added,
    changeOf,
    unmatched: computed(() => news.value?.unmatched ?? []),
    deciding: computed(() => running.value !== ''),
    message,
    problem: computed(() => actionProblem.value ?? loadProblem.value),
    acceptIt,
    rejectIt,
  }
}
