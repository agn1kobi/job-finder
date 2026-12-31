import type { Proposal, ProposalEmail, UnmatchedEmail } from '@/api/proposals'

export function anEmail(part: Partial<ProposalEmail> = {}): ProposalEmail {
  return {
    id: 'no',
    sentAt: '2026-12-09T08:00:00Z',
    from: 'jobs@example.com',
    subject: 'Your application',
    result: 'rejected',
    text: 'We regret to inform you.',
    ...part,
  }
}

export function aProposal(part: Partial<Proposal> = {}): Proposal {
  return {
    applicationId: '1',
    company: 'Example',
    role: 'Developer',
    before: { role: 'Developer', stage: 'applied', dateApplied: '2026-12-01' },
    after: { role: 'Developer', stage: 'rejected', dateApplied: '2026-12-01' },
    emails: [anEmail()],
    ...part,
  }
}

export function anUnmatchedEmail(part: Partial<UnmatchedEmail> = {}): UnmatchedEmail {
  return {
    id: 'which',
    sentAt: '2026-12-09T08:00:00Z',
    from: 'jobs@example.com',
    subject: 'Your application',
    result: 'waiting',
    company: 'Example',
    role: '',
    applications: [],
    ...part,
  }
}
