import { stages, type Stage } from '@/api/applications'

export const countStages = (found: Stage[]) =>
  stages
    .map((stage) => ({ stage, count: found.filter((one) => one === stage).length }))
    .filter(({ count }) => count)
    .map(({ stage, count }) => `${String(count)} ${stage}`)
    .join(', ')
