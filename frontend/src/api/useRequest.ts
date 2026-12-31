import { ref, shallowRef, type Ref, type ShallowRef } from 'vue'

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

  async function load() {
    try {
      data.value = await ask()
      problem.value = undefined
    } catch (error) {
      problem.value = toProblem(error)
    }
  }

  void load()
  return { data, problem, load }
}

export function toProblem(error: unknown): Problem {
  if (error instanceof ApiError) return { message: error.message, signedOut: error.status === 401 }
  return { message: 'The server cannot be reached.', signedOut: false }
}
