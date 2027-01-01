import { onUnmounted, ref, shallowRef } from 'vue'

import { changed } from '@/api/changes'
import { toProblem, type Problem } from '@/api/useRequest'
import { getWork, startWork, type Kind, type Work } from '@/api/work'

const askAgainAfter = 3000

/** Follows the work at the server, and calls onDone for what ends while this page is open. */
export function useWork(kinds: Kind[], onDone: (work: Work) => void = () => undefined) {
  const all = shallowRef<Work[]>([])
  const justEnded = ref<Kind[]>([])
  const problem = ref<Problem>()
  let timer: ReturnType<typeof setTimeout> | undefined
  let closed = false

  const isRunning = (kind: Kind) => all.value.some((work) => work.kind === kind && work.running)

  async function update(ask: () => Promise<Work[]>) {
    clearTimeout(timer)
    try {
      show((await ask()).filter((work) => kinds.includes(work.kind)))
      problem.value = undefined
    } catch (error) {
      problem.value = toProblem(error)
    }
    if (!closed && all.value.some((work) => work.running))
      timer = setTimeout(() => void update(getWork), askAgainAfter)
  }

  function show(now: Work[]) {
    const ended = now.filter((work) => !work.running && isRunning(work.kind))
    all.value = now
    justEnded.value = [
      ...justEnded.value.filter((kind) => !isRunning(kind)),
      ...ended.map((work) => work.kind),
    ]
    if (ended.length) changed()
    for (const work of ended) onDone(work)
  }

  void update(getWork)
  onUnmounted(() => {
    closed = true
    clearTimeout(timer)
  })
  return {
    all,
    justEnded,
    problem,
    isRunning,
    update,
    start: (kind: Parameters<typeof startWork>[0]) => update(() => startWork(kind)),
  }
}
