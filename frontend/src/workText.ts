import type { Kind, Work } from '@/api/work'

const going: Record<Kind, [start: string, things: string]> = {
  email: ['Looking for new emails…', 'new emails stored'],
  jobs: ['Downloading the jobs of all companies…', 'companies done'],
  websites: ['Looking for websites and jobs pages…', 'companies checked'],
}

const done: Record<Kind, (found: number) => string> = {
  email: (found) => `Done: ${String(found)} new ${found === 1 ? 'email' : 'emails'}.`,
  jobs: (found) =>
    found
      ? `Done: jobs of ${String(found)} companies saved. "Find new jobs" picks from them.`
      : 'The jobs of every company were already saved in the last 12 hours.',
  websites: (found) =>
    found ? `Done: ${String(found)} companies checked.` : 'Every company was already checked.',
}

const names: Record<Kind, string> = { email: 'Check email', jobs: 'Refresh jobs', websites: 'Find websites' }

export function workText(work: Work): string {
  if (!work.running)
    return work.problem ? `"${names[work.kind]}" stopped: ${work.problem}` : done[work.kind](work.found)
  if (work.silent) return `"${names[work.kind]}" went quiet. Click it again to go on.`
  if (work.waiting) return `"${names[work.kind]}" waits until other work is done. You can close this page.`
  const [start, things] = going[work.kind]
  const progress = work.total ? `${String(work.done)} of ${String(work.total)} ${things}.` : start
  return work.problem
    ? `${progress} It tries again after a problem: ${work.problem}`
    : `${progress} You can close this page.`
}
