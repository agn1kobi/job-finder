export class ApiError extends Error {
  constructor(
    readonly status: number,
    message: string,
  ) {
    super(message)
  }
}

export const get = <T>(path: string) => request<T>('GET', path)
export const post = <T>(path: string, body?: unknown) => request<T>('POST', path, body)
export const put = <T>(path: string, body: unknown) => request<T>('PUT', path, body)

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  return (await (await ask(method, path, body)).json()) as T
}

export const remove = <T>(path: string) => request<T>('DELETE', path)

export const postForFile = async (path: string) => (await ask('POST', path)).blob()

export async function postForLines(path: string, onLine: (line: unknown) => void): Promise<void> {
  const { body } = await ask('POST', path)
  if (!body) return
  let rest = ''
  for await (const part of body.pipeThrough(new TextDecoderStream())) {
    const lines = (rest + part).split('\n')
    rest = lines.pop() ?? ''
    for (const line of lines) onLine(JSON.parse(line))
  }
}

async function ask(method: string, path: string, body?: unknown): Promise<Response> {
  const answer = await fetch(
    `/api${path}`,
    body === undefined ? { method } : { method, body: JSON.stringify(body) },
  )
  if (!answer.ok) throw new ApiError(answer.status, await problemOf(answer))
  return answer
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
