import { ref, shallowRef, watch, type Ref, type ShallowRef } from 'vue'

import { changes } from '@/api/changes'
import { ApiError } from '@/api/client'

export interface Problem {
  message: string
  signedOut: boolean
}

export interface Request<T> {
  data: ShallowRef<T | undefined>
  problem: Ref<Problem | undefined>
  load: () => Promise<void>
}

export function useRequest<T>(ask: () => Promise<T>): Request<T> {
  const data = shallowRef<T>()
  const problem = ref<Problem>()

  let last = 0

  async function load() {
    const mine = ++last
    try {
      const answer = await ask()
      if (mine !== last) return
      data.value = answer
      problem.value = undefined
    } catch (error) {
      if (mine === last) problem.value = toProblem(error)
    }
  }

  void load()
  watch(changes, load)
  return { data, problem, load }
}

export function toProblem(error: unknown): Problem {
  if (error instanceof ApiError) return { message: error.message, signedOut: error.status === 401 }
  return { message: 'The server cannot be reached.', signedOut: false }
}
