import { computed } from 'vue'

import { getApplications, markDuplicate, moveTo, type Application, type Stage } from '@/api/applications'
import { changed } from '@/api/changes'
import { useAction } from '@/api/useAction'
import { useRequest } from '@/api/useRequest'

export function useApplications() {
  const { data: rows, problem: loadProblem } = useRequest(getApplications)
  const { running: saving, message, problem: moveProblem, run } = useAction()

  const move = (row: Application, stage: Stage) =>
    run(row.id, async () => {
      const moved = await moveTo(row.id, stage)
      rows.value = rows.value?.map((old) => (old.id === moved.id ? moved : old))
      return `${moved.company}: ${moved.role} is now "${moved.stage}".`
    })

  const mark = (row: Application, original: string) =>
    run(row.id, async () => {
      const kept = await markDuplicate(row.id, original)
      changed()
      return `${row.company}: ${row.role} is now a duplicate of ${kept.company}: ${kept.role}.`
    })

  const problem = computed(() => moveProblem.value ?? loadProblem.value)
  return { rows, problem, message, saving, move, mark }
}
