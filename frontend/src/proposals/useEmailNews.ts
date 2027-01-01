import { computed } from 'vue'

import { changed } from '@/api/changes'
import { accept, getEmailNews, reject, type Proposal } from '@/api/proposals'
import { useAction } from '@/api/useAction'
import { useRequest } from '@/api/useRequest'

export const keyOf = (proposal: Proposal) => proposal.emails.map((email) => email.id).join()

const isRejection = ({ before, after }: Proposal) =>
  before !== null && before.stage !== 'rejected' && after.stage === 'rejected'

// sort keeps one rejection at its application, like any other change. More of them go together.
function sort(proposals: Proposal[]) {
  const all = proposals.filter(isRejection)
  const rejections = all.length > 1 ? all : []
  const changes = proposals.filter((proposal) => proposal.before && !rejections.includes(proposal))
  return {
    added: proposals.filter((proposal) => !proposal.before),
    rejections,
    changeOf: new Map(changes.map((proposal) => [proposal.applicationId, proposal])),
  }
}

export function useEmailNews() {
  const { data: news, problem: loadProblem } = useRequest(getEmailNews)
  const { running, message, problem: actionProblem, run } = useAction()

  const proposals = computed(() => news.value?.proposals ?? [])
  const sorted = computed(() => sort(proposals.value))
  const rejections = computed(() => sorted.value.rejections)

  function takeAway(proposal: Proposal) {
    if (news.value)
      news.value = { ...news.value, proposals: proposals.value.filter((other) => other !== proposal) }
  }

  const decide = (proposal: Proposal, work: () => Promise<string>) =>
    run(keyOf(proposal), async () => {
      const done = await work()
      takeAway(proposal)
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

  const acceptRejections = () =>
    run('rejections', async () => {
      const all = rejections.value
      try {
        for (const rejection of all) {
          await accept(rejection)
          takeAway(rejection)
        }
      } finally {
        changed()
      }
      return `Saved: ${String(all.length)} applications are now "rejected".`
    })

  return {
    added: computed(() => sorted.value.added),
    rejections,
    changeOf: computed(() => sorted.value.changeOf),
    unmatched: computed(() => news.value?.unmatched ?? []),
    deciding: computed(() => running.value !== ''),
    message,
    problem: computed(() => actionProblem.value ?? loadProblem.value),
    acceptIt,
    rejectIt,
    acceptRejections,
  }
}
