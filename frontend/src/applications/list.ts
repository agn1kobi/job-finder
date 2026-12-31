import { stages, type Application } from '@/api/applications'

export const groups = ['all', 'waits long', ...stages]
export const columns = ['company', 'role', 'stage', 'applied', 'days']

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
    case 'days':
      return row.daysWaiting
    default:
      return row.appliedAt || row.dateApplied
  }
}

const isMissing = (value: string | number | null) => value === null || value === ''

export function sorted(rows: Application[], order: string): Application[] {
  const down = order.startsWith('-')
  const column = down ? order.slice(1) : order
  return rows.toSorted((a, b) => {
    const x = valueOf(a, column)
    const y = valueOf(b, column)
    if (isMissing(x) || isMissing(y)) return Number(isMissing(x)) - Number(isMissing(y))
    const difference = String(x).localeCompare(String(y), 'en', { numeric: true })
    return down ? -difference : difference
  })
}
