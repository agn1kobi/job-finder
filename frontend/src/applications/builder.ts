import type { Application } from '@/api/applications'

export function anApplication(part: Partial<Application> = {}): Application {
  return {
    id: '1',
    companyId: '7',
    company: 'Example',
    role: 'Developer',
    link: '',
    guessedWebsite: '',
    note: '',
    stage: 'applied',
    nextStages: ['in progress', 'rejected', 'to apply'],
    postedOn: '',
    dateApplied: '2026-12-02',
    appliedAt: '',
    daysWaiting: 28,
    waitsLong: false,
    emails: 0,
    duplicates: 0,
    stagesThere: null,
    similarId: '',
    similarRole: '',
    similarStage: '',
    ...part,
  }
}
