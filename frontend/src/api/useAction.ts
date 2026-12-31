import { ref } from 'vue'

import { toProblem, type Problem } from '@/api/useRequest'

export function useAction() {
  const running = ref('')
  const message = ref('')
  const problem = ref<Problem>()

  async function run(name: string, work: () => Promise<string>) {
    running.value = name
    message.value = ''
    problem.value = undefined
    try {
      message.value = await work()
    } catch (error) {
      problem.value = toProblem(error)
    } finally {
      running.value = ''
    }
  }

  return { running, message, problem, run }
}
