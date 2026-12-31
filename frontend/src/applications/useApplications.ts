import { computed } from 'vue'

import { getApplications, moveTo, type Application, type Stage } from '@/api/applications'
import { useAction } from '@/api/useAction'
import { useRequest } from '@/api/useRequest'

export function useApplications() {
  const { data: rows, problem: loadProblem } = useRequest(getApplications)
  const { running: saving, message, problem: moveProblem, run } = useAction()

  const move = (row: Application, stage: Stage) =>
    run(row.id, async () => {
      const changed = await moveTo(row.id, stage)
      rows.value = rows.value?.map((old) => (old.id === changed.id ? changed : old))
      return `${changed.company}: ${changed.role} is now "${changed.stage}".`
    })

  const problem = computed(() => moveProblem.value ?? loadProblem.value)
  return { rows, problem, message, saving, move }
}
