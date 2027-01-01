import type { Email } from '@/api/applications'
import type { UnclearEmail } from '@/api/emails'

export function anEmail(part: Partial<Email> = {}): Email {
  return {
    id: 'no',
    sentAt: '2026-12-09T08:00:00Z',
    from: 'jobs@example.com',
    subject: 'Your application',
    result: 'rejected',
    ...part,
  }
}

export function anUnclearEmail(part: Partial<UnclearEmail> = {}): UnclearEmail {
  return {
    ...anEmail({ id: 'which', result: 'waiting' }),
    company: 'Example',
    role: '',
    applications: [],
    ...part,
  }
}
