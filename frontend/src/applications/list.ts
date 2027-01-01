import { stages, type Application } from '@/api/applications'
import { inOrder } from '@/inOrder'

export const groups = ['all', 'waits long', ...stages]
export const columns = ['company', 'role', 'stage', 'posted', 'applied', 'days']

export function isIn(group: string, row: Application): boolean {
  if (group === 'waits long') return row.waitsLong
  return group === 'all' || group === row.stage
}

function valueOf(row: Application, column: string): string | number | null {
  switch (column) {
    case 'company':
      return row.company
    case 'role':
      return row.role
    case 'stage':
      return row.stage
    case 'posted':
      return row.postedOn
    case 'days':
      return row.daysWaiting
    default:
      return row.appliedAt || row.dateApplied
  }
}

export function sorted(rows: Application[], order: string): Application[] {
  const down = order.startsWith('-')
  const column = down ? order.slice(1) : order
  const newestFirst = inOrder(rows, (row) => valueOf(row, 'applied'), true)
  return inOrder(newestFirst, (row) => valueOf(row, column), down)
}
