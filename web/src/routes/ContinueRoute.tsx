import { useEffect, useState } from 'react'
import { api, Refusal, type RouteFor } from '../api'
import type { Words } from '../i18n/words'
import { Button, Icon, Problem } from '../ui'
import { hueOfRoute } from './line'

/** How many routes to offer: the closest. The field finds the others. */
const OFFERED = 4

/** Continuing a route with something kept: a touch on one puts it there, another takes it back; the field finds a route
 * or opens it. A card at the bottom of the page on a computer, a sheet on a phone. */
export function ContinueView({
  words,
  routes,
  problem,
  onToggle,
  onNew,
  onClose,
}: {
  words: Words
  /** The closest first; in says what it was put in here. */
  routes: RouteFor[]
  problem?: string
  onToggle: (r: RouteFor) => void
  onNew: (title: string) => void
  onClose: () => void
}) {
  const [text, setText] = useState('')
  const said = text.trim().toLowerCase()
  const shown = routes.filter((r) => r.title.toLowerCase().includes(said)).slice(0, OFFERED)
  const exact = routes.find((r) => r.title.toLowerCase() === said)
  return (
    <section
      aria-label={words.continueRoute}
      onKeyDown={(e) => {
        if (e.key === 'Escape') onClose()
        e.stopPropagation() // the reader's own keys are for the article
      }}
      data-holds-notice
      className="fixed inset-x-0 bottom-0 z-overlay flex max-h-[85dvh] flex-col gap-3 overflow-y-auto rounded-t-card border border-default bg-pop p-5 pb-[calc(1.25rem+env(safe-area-inset-bottom))] shadow-3 lg:inset-x-auto lg:right-6 lg:bottom-[calc(1.5rem+var(--player-room,0px))] lg:w-[24rem] lg:rounded-card lg:pb-5"
    >
      <div className="flex items-center justify-between">
        <h2 className="text-title text-strong">{words.continueRoute}</h2>
        <Button
          variant="ghost"
          size="sm"
          className="ui-btn--icon -my-2 -mr-2 max-lg:min-h-11 max-lg:min-w-11"
          aria-label={words.close}
          onClick={onClose}
        >
          <Icon name="x" />
        </Button>
      </div>
      {shown.length > 0 && (
        <ul className="-mx-2 flex shrink-0 flex-col">
          {shown.map((r) => (
            <li key={r.id}>
              <button
                type="button"
                data-hue={hueOfRoute(r.id)}
                aria-pressed={r.in}
                onClick={() => onToggle(r)}
                className="flex min-h-11 w-full cursor-pointer items-center gap-3 rounded-control px-2 text-left text-body text-strong hover:bg-hover"
              >
                <span
                  aria-hidden="true"
                  style={{ borderColor: 'var(--hue-solid)' }}
                  className={`size-4 shrink-0 rounded-full border-4 transition ${r.in ? 'bg-hue-solid' : 'bg-surface'}`}
                />
                <span className="min-w-0 flex-1 truncate">{r.title}</span>
                {r.in && <Icon name="check" size="sm" className="shrink-0 text-hue" />}
              </button>
            </li>
          ))}
        </ul>
      )}
      <form
        className="flex gap-2"
        onSubmit={(e) => {
          e.preventDefault()
          if (!said) return
          if (!exact) onNew(text.trim())
          else if (!exact.in) onToggle(exact)
          setText('')
        }}
      >
        <input
          value={text}
          onChange={(e) => setText(e.target.value)}
          aria-label={words.findOrOpenRoute}
          placeholder={routes.length ? words.findOrOpenRoute : words.routeHint}
          maxLength={200}
          className="ui-input max-lg:min-h-11"
        />
        {said && !exact && (
          <Button variant="primary" type="submit" className="max-lg:min-h-11">
            {words.openRoute}
          </Button>
        )}
      </form>
      <Problem>{problem}</Problem>
    </section>
  )
}

/** The card for something kept, with its routes from the server. offer shows it only when there is a route to
 * continue: after keeping an article, nobody asked for it. */
export function ContinueRoute({
  words,
  keptId,
  offer,
  onChanged,
  onClose,
}: {
  words: Words
  keptId: number
  offer?: boolean
  onChanged?: () => void
  onClose: () => void
}) {
  const [routes, setRoutes] = useState<RouteFor[]>()
  const [problem, setProblem] = useState('')
  useEffect(() => {
    let on = true
    api.routesFor(keptId).then(
      (r) => on && setRoutes(r.routes.filter((q) => !q.in)),
      () => on && setRoutes([]),
    )
    return () => {
      on = false
    }
  }, [keptId])
  if (!routes || (offer && routes.length === 0)) return null

  async function change(work: () => Promise<RouteFor[]>) {
    try {
      setRoutes(await work())
      setProblem('')
      onChanged?.()
    } catch (e) {
      setProblem(e instanceof Refusal && e.message ? e.message : words.offline)
    }
  }
  const all = routes
  return (
    <ContinueView
      words={words}
      routes={all}
      problem={problem}
      onToggle={(r) =>
        void change(async () => {
          if (!r.in) await api.addStep(r.id, { keptId, text: '' })
          else {
            const { steps } = await api.route(r.id)
            const s = steps.find((x) => x.kept?.id === keptId)
            if (s) await api.removeStep(s.id)
          }
          return all.map((x) => (x.id === r.id ? { ...x, in: !r.in } : x))
        })
      }
      onNew={(title) =>
        void change(async () => {
          const { route } = await api.addRoute(title)
          await api.addStep(route.id, { keptId, text: '' })
          return [{ ...route, in: true }, ...all]
        })
      }
      onClose={onClose}
    />
  )
}
