export class ApiError extends Error {
  constructor(
    readonly status: number,
    message: string,
  ) {
    super(message)
  }
}

export const get = <T>(path: string) => request<T>('GET', path)
export const post = <T>(path: string, body: unknown) => request<T>('POST', path, body)
export const put = <T>(path: string, body: unknown) => request<T>('PUT', path, body)

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const answer = await fetch(
    `/api${path}`,
    body === undefined ? { method } : { method, body: JSON.stringify(body) },
  )
  if (!answer.ok) throw new ApiError(answer.status, await problemOf(answer))
  return (await answer.json()) as T
}

async function problemOf(answer: Response): Promise<string> {
  if (answer.status === 401) return 'You are signed out.'
  try {
    const { problem } = (await answer.json()) as { problem?: string }
    return problem ?? unclear(answer)
  } catch {
    return unclear(answer)
  }
}

function unclear(answer: Response): string {
  return `The server answered with ${String(answer.status)}.`
}
