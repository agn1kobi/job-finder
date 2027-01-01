type Value = string | number | null

const isMissing = (value: Value) => value === null || value === ''

export function inOrder<Row>(rows: Row[], valueOf: (row: Row) => Value, down: boolean): Row[] {
  return rows.toSorted((a, b) => {
    const x = valueOf(a)
    const y = valueOf(b)
    if (isMissing(x) || isMissing(y)) return Number(isMissing(x)) - Number(isMissing(y))
    const difference = String(x).localeCompare(String(y), 'en', { numeric: true })
    return down ? -difference : difference
  })
}
