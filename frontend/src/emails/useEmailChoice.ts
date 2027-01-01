import type { Application } from '@/api/applications'
import { changed } from '@/api/changes'
import { addFromEmail, ignoreEmail, placeEmail } from '@/api/emails'
import { useAction } from '@/api/useAction'

const saved = ({ company, role, stage }: Application) =>
  `Saved at ${company}: ${role || '(no role)'}, which is "${stage}".`

// What you can decide about an email, by its id.
export function useEmailChoice() {
  const { running, message, problem, run } = useAction()

  const decide = (id: string, work: () => Promise<string>) =>
    run(id, async () => {
      const done = await work()
      changed()
      return done
    })

  return {
    running,
    message,
    problem,
    place: (id: string, application: string) =>
      decide(id, async () => saved(await placeEmail(id, application))),
    add: (id: string, company: string, role: string) =>
      decide(id, async () => saved(await addFromEmail(id, company, role))),
    ignore: (id: string) =>
      decide(id, async () => {
        await ignoreEmail(id)
        return 'Ignored.'
      }),
  }
}
