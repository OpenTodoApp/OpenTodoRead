import { useEffect, useState, type FormEvent } from 'react'
import { api, Refusal, type Bond, type RouteFor } from '../api'
import type { Words } from '../i18n/words'
import { Button, hueOf, Icon, Problem } from '../ui'
import { BondChoice } from './StepForm'

/** Continuing a route with something kept: which one, the closest first, how it bears on it and why. A card at the
 * bottom of the page on a computer, a sheet on a phone. */
export function ContinueView({
  words,
  routes,
  problem,
  onAdd,
  onClose,
}: {
  words: Words
  /** Those it is not in yet, the closest first. */
  routes: RouteFor[]
  problem?: string
  /** Adds to a route by its id, or opens one with these words first. */
  onAdd: (to: number | string, s: { bond?: Bond; text: string }) => void
  onClose: () => void
}) {
  const [to, setTo] = useState<number | undefined>(routes[0]?.id)
  const [fresh, setFresh] = useState('')
  const [bond, setBond] = useState<Bond>()
  const [text, setText] = useState('')
  const ready = to !== undefined || fresh.trim() !== ''
  function add(e: FormEvent) {
    e.preventDefault()
    if (ready) onAdd(to ?? fresh.trim(), { bond, text: text.trim() })
  }
  const row = 'flex min-h-11 w-full cursor-pointer items-center gap-3 rounded-control px-2 text-left text-body'
  return (
    <form
      aria-label={words.continueRoute}
      onSubmit={add}
      onKeyDown={(e) => {
        if (e.key === 'Escape') onClose()
        e.stopPropagation() // the reader's own keys are for the article
      }}
      className="fixed inset-x-0 bottom-0 z-overlay flex max-h-[85dvh] flex-col gap-4 overflow-y-auto rounded-t-card border border-default bg-pop p-5 pb-[calc(1.25rem+env(safe-area-inset-bottom))] shadow-3 lg:inset-x-auto lg:right-6 lg:bottom-6 lg:w-[26rem] lg:rounded-card lg:pb-5"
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
      <ul className="-mx-2 -my-1 flex max-h-48 shrink-0 flex-col overflow-y-auto">
        {routes.map((q) => (
          <li key={q.id}>
            <button
              type="button"
              aria-pressed={to === q.id}
              onClick={() => setTo(q.id)}
              className={`${row} ${to === q.id ? 'bg-selected font-medium text-strong' : 'text-default hover:bg-hover'}`}
            >
              <span
                aria-hidden="true"
                data-hue={hueOf(q.title)}
                className="size-2 shrink-0 rounded-full bg-hue-solid"
              />
              <span className="min-w-0 flex-1">{q.title}</span>
              {to === q.id && <Icon name="check" size="sm" className="shrink-0 text-accent" />}
            </button>
          </li>
        ))}
        {routes.length > 0 && to !== undefined && (
          <li>
            <button type="button" onClick={() => setTo(undefined)} className={`${row} text-default hover:bg-hover`}>
              <Icon name="plus" size="xs" className="-mx-0.5 shrink-0 text-muted" />
              {words.newFromHere}
            </button>
          </li>
        )}
      </ul>
      {to === undefined && (
        <input
          autoFocus
          value={fresh}
          onChange={(e) => setFresh(e.target.value)}
          aria-label={words.newRoute}
          placeholder={words.routeHint}
          maxLength={200}
          className="ui-input w-full"
        />
      )}
      <BondChoice words={words} bond={bond} onBond={setBond} />
      <textarea
        value={text}
        onChange={(e) => setText(e.target.value)}
        aria-label={words.whyHint}
        placeholder={words.whyHint}
        maxLength={4000}
        rows={2}
        className="ui-input h-auto w-full shrink-0 resize-none py-2"
      />
      <Problem>{problem}</Problem>
      <Button variant="primary" type="submit" disabled={!ready} className="max-lg:min-h-11">
        {words.addToRoute}
      </Button>
    </form>
  )
}

/** The card for something kept, with its routes from the server. offer shows it only when there is a route to
 * continue: after keeping an article, nobody asked for it. */
export function ContinueRoute({
  words,
  keptId,
  offer,
  onAdded,
  onClose,
}: {
  words: Words
  keptId: number
  offer?: boolean
  onAdded?: () => void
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
  async function add(to: number | string, s: { bond?: Bond; text: string }) {
    try {
      const id = typeof to === 'number' ? to : (await api.addRoute(to)).route.id
      await api.addStep(id, { keptId, ...s })
      onAdded?.()
      onClose()
    } catch (e) {
      setProblem(e instanceof Refusal && e.message ? e.message : words.offline)
    }
  }
  return (
    <ContinueView
      words={words}
      routes={routes}
      problem={problem}
      onAdd={(to, s) => void add(to, s)}
      onClose={onClose}
    />
  )
}
