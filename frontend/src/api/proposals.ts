import type { Application, Email, Stage } from '@/api/applications'
import { get, post, put } from '@/api/client'

interface State {
  role: string
  stage: Stage
  dateApplied: string
}

export interface ProposalEmail extends Email {
  text: string
}

export interface Proposal {
  applicationId: string
  company: string
  role: string
  before: State | null
  after: State
  emails: ProposalEmail[]
}

export interface UnmatchedEmail extends Email {
  company: string
  role: string
  applications: string[]
}

export interface EmailNews {
  proposals: Proposal[]
  unmatched: UnmatchedEmail[]
}

export const getEmailNews = () => get<EmailNews>('/proposals')

const seenIn = (proposal: Proposal) => ({ emails: proposal.emails.map((email) => email.id) })

export const accept = (proposal: Proposal) => post<Application>('/proposals/accept', seenIn(proposal))
export const reject = (proposal: Proposal) => post<unknown>('/proposals/reject', seenIn(proposal))

export const placeEmail = (id: string, application: string) =>
  put<Application>(`/emails/${id}/application`, { application })
export const addFromEmail = (id: string, company: string, role: string) =>
  post<Application>(`/emails/${id}/application`, { company, role })
export const ignoreEmail = (id: string) => post<unknown>('/proposals/reject', { emails: [id] })
