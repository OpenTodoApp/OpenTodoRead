import { useCallback, useEffect, useState } from 'react'
import { api, type RoutePage } from '../api'
import type { Words } from '../i18n/words'
import { NewRoute, RouteView } from './RouteView'

/** The page of a route, or of a new one: it reads and changes it on the server, and says when the list of routes
 * has changed. */
export function RoutePane({
  words,
  lang,
  id,
  reason,
  onOpened,
  onChanged,
  onBack,
  onOpenKept,
}: {
  words: Words
  lang: string
  /** The route; undefined opens a new one. */
  id?: number
  /** What to say of a failure; it also signs out when the session is over. */
  reason: (e: unknown) => string
  onOpened: (id: number) => void
  onChanged: () => void
  onBack: () => void
  onOpenKept: (id: number) => void
}) {
  const [page, setPage] = useState<RoutePage>()
  const [problem, setProblem] = useState('')

  const load = useCallback(async () => {
    if (id === undefined) return
    try {
      setPage(await api.route(id))
    } catch (e) {
      setProblem(reason(e))
    }
  }, [id, reason])
  useEffect(() => {
    // Reading the server is the external system this effect follows; the state is set when it answers.
    // oxlint-disable-next-line react/set-state-in-effect
    void load()
  }, [load])

  /** Does something; its answer is the page when it is one, otherwise the page is read again. */
  async function change(work: () => Promise<RoutePage | void>) {
    try {
      const after = await work()
      if (after) setPage(after)
      else await load()
      setProblem('')
      onChanged()
    } catch (e) {
      setProblem(reason(e))
    }
  }

  if (id === undefined)
    return (
      <NewRoute
        words={words}
        problem={problem}
        onBack={onBack}
        onOpen={(route) =>
          void api.addRoute(route).then(
            (p) => {
              onChanged()
              onOpened(p.route.id)
            },
            (e) => setProblem(reason(e)),
          )
        }
      />
    )
  if (!page) return problem ? <p className="p-6 text-body text-muted">{problem}</p> : null
  return (
    <RouteView
      words={words}
      lang={lang}
      page={page}
      problem={problem}
      onBack={onBack}
      onOpenKept={onOpenKept}
      onReword={(route) => void change(() => api.changeRoute(id, route))}
      onRemove={() =>
        void api.removeRoute(id).then(
          () => {
            onChanged()
            onBack()
          },
          (e) => setProblem(reason(e)),
        )
      }
      onThink={(text) => void change(() => api.addStep(id, { text }))}
      onAdd={(keptId, s) => void change(() => api.addStep(id, { keptId, ...s }))}
      onChangeStep={(step, s) => void change(() => api.changeStep(step, s))}
      onRemoveStep={(step) => void change(() => api.removeStep(step))}
    />
  )
}
