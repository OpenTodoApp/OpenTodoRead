import { useCallback, useEffect, useRef, useState } from 'react'
import { api, Refusal, type Route, type RoutePage, type Step } from '../api'
import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'
import { glide } from './glide'
import { RouteList } from './RouteList'
import { moved, RouteView, type StepPatch } from './RouteView'
import { Walk } from './Walk'

/** How long something removed can be had back. */
const REGRET = 6000

/** The routes (/routes) and one of them (/routes/ID): a page in place of the list and the article. What the person does
 * shows at once and is sent in the order they did it; what the server refuses is read again from it. */
export function RoutesPage({
  words,
  id,
  onRoute,
  onOpenKept,
  onMenu,
  onOut,
}: {
  words: Words
  /** The route in the address. */
  id?: number
  onRoute: (id?: number) => void
  /** Opens a kept article in the memory. */
  onOpenKept: (id: number) => void
  onMenu: () => void
  onOut: () => void
}) {
  const [ready, setReady] = useState(false)
  const [routes, setRoutes] = useState<Route[]>([])
  const [page, setPage] = useState<RoutePage>()
  const [walking, setWalking] = useState(false)
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')
  const [undo, setUndo] = useState<{ what: string; back: () => void }>()
  const main = useRef<HTMLElement>(null)
  const end = useRef<HTMLDivElement>(null)
  // The route on the page, for what answers later.
  const shown = useRef<number>(undefined)
  const queue = useRef<Promise<unknown>>(Promise.resolve())
  // Routes removed here, not listed even before the server knows; and what tells it, once there is no going back.
  const gone = useRef(new Set<number>())
  const settle = useRef<() => void>(undefined)

  const fail = useCallback(
    (e: unknown) => {
      if (e instanceof Refusal && e.status === 401) onOut()
      setProblem(e instanceof Refusal && e.message ? e.message : words.offline)
    },
    [onOut, words.offline],
  )
  const listed = useCallback(async () => (await api.routes()).routes.filter((r) => !gone.current.has(r.id)), [])
  const show = useCallback((p?: RoutePage, all?: Route[]) => {
    shown.current = p?.route.id
    glide(() => {
      if (all) setRoutes(all)
      setPage(p)
      setReady(true)
      setWalking(false)
      main.current?.scrollTo?.(0, 0)
      window.scrollTo(0, 0) // on a phone the page scrolls, not the pane
    })
  }, [])

  useEffect(() => {
    if (id !== undefined && shown.current === id) return
    let on = true
    async function load() {
      try {
        await queue.current
        const [p, all] = await Promise.all([id === undefined ? undefined : api.route(id), listed()])
        if (!on) return
        setProblem('')
        show(p, all)
      } catch (e) {
        if (!on) return
        fail(e)
        if (id === undefined) return setReady(true)
        // Not there any more: the others are.
        listed().then((all) => on && show(undefined, all), fail)
      }
    }
    void load()
    return () => {
      on = false
    }
  }, [id, listed, show, fail])

  const regretted = useCallback(() => {
    settle.current?.()
    settle.current = undefined
    setUndo(undefined)
  }, [])
  useEffect(() => {
    if (!undo) return
    const t = setTimeout(regretted, REGRET)
    return () => clearTimeout(t)
  }, [undo, regretted])
  useEffect(() => () => settle.current?.(), [])
  /** Says what was removed, and how to have it back; last is what makes it final. */
  function offer(what: string, back: () => void, last?: () => void) {
    settle.current?.()
    settle.current = last
    setUndo({ what, back })
  }

  /** Sends a change after those before it. */
  function send(work: () => Promise<unknown>) {
    const at = shown.current
    queue.current = queue.current.then(work).then(
      () => setProblem(''),
      async (e) => {
        fail(e)
        if (at !== undefined && shown.current === at) await api.route(at).then(setPage, () => {})
      },
    )
    return queue.current
  }
  const onSteps = (f: (steps: Step[]) => Step[]) => setPage((p) => p && { ...p, steps: f(p.steps) })

  function change(step: number, { place, ...c }: StepPatch) {
    onSteps((all) => {
      const words = 'bond' in c || 'text' in c
      const next = all.map((s) =>
        s.id === step
          ? { ...s, ...c, bond: ('bond' in c ? c.bond : s.bond) || undefined, addedBy: words ? '' : s.addedBy }
          : s,
      ) as Step[]
      return place === undefined ? next : moved(step, place)(next)
    })
    void send(() => api.changeStep(step, { ...c, place }))
  }

  async function add(s: { keptId?: number; text: string }) {
    if (!page) return
    const route = page.route.id
    setBusy(true)
    await send(async () => {
      const p = await api.addStep(route, s)
      if (shown.current !== route) return
      glide(() =>
        setPage((was) => {
          if (!was) return was
          const had = new Set(was.steps.map((x) => x.id))
          return { ...was, next: p.next, steps: [...was.steps, ...p.steps.filter((x) => !had.has(x.id))] }
        }),
      )
      setTimeout(() => end.current?.scrollIntoView?.({ block: 'end', behavior: 'smooth' }), 60)
    })
    setBusy(false)
  }

  function removeStep(step: number) {
    if (!page) return
    const route = page.route.id
    const place = page.steps.findIndex((s) => s.id === step)
    const s = page.steps[place]
    glide(() => onSteps((all) => all.filter((x) => x.id !== step)))
    void send(async () => {
      await api.removeStep(step)
      const p = await api.route(route)
      setPage((was) => (was?.route.id === route ? { ...was, next: p.next } : was))
    })
    offer(words.stopRemoved, () =>
      send(async () => {
        const p = await api.addStep(route, { keptId: s.kept?.id, bond: s.bond, text: s.text, place })
        if (shown.current === route) glide(() => setPage(p))
      }),
    )
  }

  function removeRoute() {
    if (!page) return
    const route = page.route.id
    gone.current.add(route)
    offer(
      words.routeRemoved,
      () => {
        gone.current.delete(route)
        onRoute(route)
      },
      () => void send(() => api.removeRoute(route)),
    )
    onRoute()
  }

  async function open(title: string) {
    try {
      const p = await api.addRoute(title)
      show(p)
      onRoute(p.route.id)
    } catch (e) {
      fail(e)
    }
  }

  return (
    <main
      ref={main}
      aria-label={words.routes}
      className="flex min-w-0 flex-1 flex-col bg-surface lg:min-h-0 lg:overflow-y-auto"
    >
      {ready && !page && (
        <RouteList
          words={words}
          routes={routes}
          problem={problem}
          onMenu={onMenu}
          onOpen={onRoute}
          onNew={(title) => void open(title)}
        />
      )}
      {page && (
        <RouteView
          key={page.route.id}
          words={words}
          page={page}
          routes={routes}
          busy={busy}
          problem={problem}
          onTitle={(title) => {
            setPage((p) => p && { ...p, route: { ...p.route, title } })
            void send(() => api.changeRoute(page.route.id, title))
          }}
          onSteps={onSteps}
          onChange={change}
          onRemoveStep={removeStep}
          onRemove={removeRoute}
          onAdd={(keptId) => void add({ keptId, text: '' })}
          onThink={(text) => void add({ text })}
          onFind={async (q) => {
            const { kept } = await api.memory({ q })
            const had = new Set(page.steps.map((s) => s.kept?.id))
            return kept.filter((k) => !had.has(k.id)).map((k) => ({ ...k, quote: k.marks[0]?.quote }))
          }}
          onBack={() => onRoute()}
          onCross={onRoute}
          onRead={onOpenKept}
          onWalk={() => setWalking(true)}
        />
      )}
      <div ref={end} />
      {page && walking && (
        <Walk
          onRead={onOpenKept}
          words={words}
          page={page}
          onThink={(text) => void add({ text })}
          onClose={() => setWalking(false)}
        />
      )}
      {undo && (
        <div
          role="status"
          className={`route-rise fixed left-1/2 ${page ? 'max-lg:bottom-[calc(16rem+env(safe-area-inset-bottom))]' : 'max-lg:bottom-[calc(6.5rem+env(safe-area-inset-bottom))]'} lg:top-4 z-tooltip flex -translate-x-1/2 items-center gap-2 rounded-card border border-default bg-pop py-1.5 pr-1.5 pl-4 text-body text-strong shadow-3`}
        >
          {undo.what}
          <Button
            variant="ghost"
            size="sm"
            className="max-lg:min-h-11"
            onClick={() => {
              settle.current = undefined
              setUndo(undefined)
              undo.back()
            }}
          >
            <Icon name="rotate-ccw" size="sm" />
            {words.undo}
          </Button>
        </div>
      )}
    </main>
  )
}
