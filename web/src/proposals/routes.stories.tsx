import type { Meta, StoryObj } from '@storybook/react-vite'
import { useEffect, useLayoutEffect, useMemo, useRef, useState, type KeyboardEvent, type ReactNode } from 'react'
import { flushSync } from 'react-dom'
import { Button, Icon, type Hue } from '../ui'

// Routes to play with ("Rotte"): a prototype to touch, not a picture. The maintainer chose the content of a route
// (Proposals/threads, A) and then asked that making, reading, keeping and playing with routes be a pleasure
// (2026-12-21). One idea carries all four: a route is a line, and at its end the road forks. Three doors (near, to the
// side, far) are found by the search model, without an AI; walking through one makes it a stop. An article that
// contradicts turns the line, so its shape is the shape of the thinking. All the routes are a map, and an article in
// two of them is where they cross. The data is a sample, and nothing is saved.
const meta: Meta = { title: 'Proposals/routes', parameters: { layout: 'fullscreen' } }
export default meta

/* ---- the sample ---- */

type Topic = 'simple' | 'repair' | 'food' | 'france' | 'history' | 'nature' | 'tech' | 'craft' | 'slow' | 'learn'
type Kept = {
  id: string
  title: string
  source: string
  category: string
  quote: string
  v: Partial<Record<Topic, number>>
}

const K = (
  id: string,
  category: string,
  source: string,
  title: string,
  quote: string,
  v: Partial<Record<Topic, number>>,
): Kept => ({ id, category, source, title, quote, v })

const library: Kept[] = [
  K(
    'sqlite',
    'Tecnologia',
    'Field Notes',
    'Perché SQLite basta per la maggior parte delle app',
    'La complessità che togli è quella che non devi più sorvegliare.',
    { tech: 3, simple: 3 },
  ),
  K(
    'ponti',
    'Storia',
    'Pietre',
    'I ponti romani che portano ancora i camion',
    'Nessuno li progettò per durare duemila anni. Non avevano pezzi che si potessero rompere.',
    { history: 3, simple: 2, craft: 1, slow: 1 },
  ),
  K(
    'motore',
    'Tecnologia',
    'Officina',
    'Il motore del 1962 che i meccanici non vogliono cambiare',
    'Ogni vite si raggiunge con una mano sola. Chi lo disegnò pensava a chi lo avrebbe aperto.',
    { repair: 3, craft: 2, tech: 1, simple: 1 },
  ),
  K(
    'monolite',
    'Tecnologia',
    'Changelog',
    'Quando il monolite non basta più',
    'Per quattro anni la semplicità ci ha fatto correre. Il quinto è stata il muro.',
    { tech: 3, simple: 2 },
  ),
  K(
    'foreste',
    'Scienza',
    'Radici',
    'Le foreste miste resistono meglio al caldo',
    'Dove una specie cede, un’altra tiene. Quello che sembrava disordine era la riserva.',
    { nature: 3, repair: 1, slow: 1 },
  ),
  K(
    'citta',
    'Storia',
    'Pietre',
    'Perché le città medievali si riparano meglio',
    'Una strada storta si aggiusta un sasso alla volta, senza fermare nessuno.',
    { history: 3, repair: 3 },
  ),
  K(
    'burro',
    'Cucina',
    'Tegami',
    'Il burro bianco, spiegato da chi lo sbaglia',
    'La salsa non impazzisce per il calore, ma per la fretta.',
    { food: 3, france: 3, slow: 1 },
  ),
  K(
    'brodo',
    'Cucina',
    'Tegami',
    'Un fondo bruno in due giorni',
    'Il primo giorno non succede niente. È il giorno più importante.',
    { food: 3, france: 2, slow: 3 },
  ),
  K(
    'coltelli',
    'Cucina',
    'Lame',
    'Imparare a tagliare una cipolla, per un mese',
    'Quando la mano smette di pensare al coltello, comincia a pensare alla cipolla.',
    { food: 2, craft: 3, learn: 3, france: 1 },
  ),
  K(
    'formaggio',
    'Cucina',
    'Alpeggi',
    'La cantina dove il Comté aspetta tre anni',
    'L’affinatore batte la forma e ascolta. Il suono gli dice se tornare fra un mese o fra un anno.',
    { food: 2, france: 2, slow: 3, craft: 2 },
  ),
  K(
    'mercato',
    'Cucina',
    'Quartiere',
    'Il mercato di Lione alle cinque di mattina',
    'Gli chef non chiedono cosa c’è. Chiedono cosa è arrivato male.',
    { food: 3, france: 3 },
  ),
  K(
    'liutaio',
    'Arti',
    'Bottega',
    'Il liutaio che impara dai violini rotti',
    'Un violino intero non ti dice niente. Uno aperto ti racconta trecento anni di riparazioni.',
    { craft: 3, repair: 3, learn: 2 },
  ),
  K(
    'apprendista',
    'Arti',
    'Bottega',
    'Perché gli apprendisti spazzavano il pavimento',
    'Dal pavimento si vede tutto quello che cade, e chi lo lascia cadere.',
    { learn: 3, craft: 2, history: 1 },
  ),
  K(
    'ghiacciai',
    'Scienza',
    'Radici',
    'Leggere un ghiacciaio come un diario',
    'Ogni strato è un inverno che qualcuno ha dimenticato.',
    { nature: 3, slow: 3, history: 1 },
  ),
  K(
    'orologio',
    'Tecnologia',
    'Field Notes',
    'L’orologio che batte una volta l’anno',
    'Per costruirlo hanno dovuto chiedersi chi lo avrebbe caricato fra mille anni.',
    { slow: 3, craft: 2, tech: 2 },
  ),
  K(
    'semi',
    'Scienza',
    'Radici',
    'I semi che aspettano trent’anni il fuoco',
    'La pazienza, per una pianta, è una strategia.',
    { nature: 3, slow: 3 },
  ),
  K(
    'giappone',
    'Storia',
    'Pietre',
    'Il tempio che ricostruiscono da capo ogni vent’anni',
    'Non conservano l’edificio. Conservano chi sa costruirlo.',
    { history: 2, craft: 3, learn: 2, repair: 2, slow: 2 },
  ),
  K(
    'errori',
    'Scienza',
    'Quaderni',
    'Si impara di più quando si sbaglia una volta su sei',
    'Se riesce sempre, stai ripetendo. Se non riesce mai, stai indovinando.',
    { learn: 3 },
  ),
  K(
    'bistrot',
    'Storia',
    'Quartiere',
    'Come nacque il menù fisso',
    'La libertà di scegliere arrivò dopo. Prima c’era la libertà di non pensarci.',
    { food: 2, france: 3, history: 2, simple: 1 },
  ),
  K(
    'unix',
    'Tecnologia',
    'Changelog',
    'Piccoli programmi che si parlano',
    'Fai una cosa sola, e lascia una porta aperta.',
    { tech: 3, simple: 3, craft: 1 },
  ),
  K(
    'micelio',
    'Scienza',
    'Radici',
    'La rete sotto il bosco',
    'Gli alberi più vecchi danno zucchero a piante che non vedranno crescere.',
    { nature: 3, learn: 1 },
  ),
  K(
    'calligrafia',
    'Arti',
    'Bottega',
    'Mille volte la stessa lettera',
    'Alla centesima la scrivi bene. Alla millesima la scrivi tu.',
    { craft: 3, learn: 3, slow: 1 },
  ),
]
const by = Object.fromEntries(library.map((k) => [k.id, k]))

type Bond = 'supports' | 'deepens' | 'contradicts'
/** A stop is a kept article or, with no article, a thought. */
type Stop = { id: number; kept?: string; bond?: Bond; text: string; at: string }
type Route = { id: number; hue: Hue; title: string; stops: Stop[] }

const bonds: Record<Bond, { label: string; word: string }> = {
  supports: { label: 'conferma', word: 'Infatti' },
  deepens: { label: 'approfondisce', word: 'Più a fondo' },
  contradicts: { label: 'contraddice', word: 'Ma' },
}
const hues: Hue[] = ['orange', 'blue', 'violet', 'teal', 'pink', 'lime', 'cyan', 'red']

let uid = 100
const S = (kept: string | undefined, text = '', bond?: Bond, at = 'ott 2026'): Stop => ({
  id: uid++,
  kept,
  text,
  bond,
  at,
})
const sample = (): Route[] => [
  {
    id: 1,
    hue: 'orange',
    title: 'Le cose semplici durano di più?',
    stops: [
      S('sqlite', '', undefined, 'mar 2025'),
      S(undefined, 'Sì: meno parti, meno guasti.', undefined, 'mar 2025'),
      S('ponti', 'Stessa idea, senza computer: dura chi non ha giunti.', 'supports', 'nov 2025'),
      S('monolite', 'Semplice da avviare non vuol dire semplice da far crescere.', 'contradicts', 'giu 2026'),
      S('motore', '', 'deepens', 'set 2026'),
      S(undefined, 'Dura ciò che è facile da riparare, non ciò che ha meno parti.', undefined, 'ott 2026'),
    ],
  },
  {
    id: 2,
    hue: 'violet',
    title: 'Imparare con le mani',
    stops: [
      S('apprendista', '', undefined, 'feb 2026'),
      S('coltelli', 'La ripetizione non è noia, è attenzione che si sposta.', 'supports', 'apr 2026'),
      S('liutaio', '', 'deepens', 'mag 2026'),
      S('motore', 'Si impara dalle cose che si lasciano aprire.', 'supports', 'set 2026'),
    ],
  },
  {
    id: 3,
    hue: 'blue',
    title: 'La pazienza in cucina',
    stops: [
      S('brodo'),
      S('coltelli', '', undefined, 'ott 2026'),
      S('formaggio', 'Aspettare è un ingrediente.', 'deepens', 'nov 2026'),
    ],
  },
]

/* ---- what is near what: the search model's work, here on a handful of topics ---- */

const dot = (a: Kept['v'], b: Kept['v']) =>
  (Object.keys(a) as Topic[]).reduce((n, t) => n + (a[t] ?? 0) * (b[t] ?? 0), 0)
const near = (a: Kept['v'], b: Kept['v']) => dot(a, b) / (Math.sqrt(dot(a, a) * dot(b, b)) || 1)

type Door = { kind: 'near' | 'side' | 'far'; kept: Kept }
const doorName = { near: 'Vicino', side: 'Di lato', far: 'Lontano' }

/** Three ways on from the last article: the closest, a close one of another category, and one that shares little but
 * something. turn gives others. */
function fork(route: Route, turn: number): Door[] {
  const inside = route.stops.flatMap((s) => (s.kept ? [by[s.kept]] : []))
  const last = inside.at(-1)
  if (!last) return meet(route.title, turn)
  const rest = library
    .filter((k) => !inside.includes(k))
    .map((k) => ({ k, n: near(k.v, last.v) * 0.7 + Math.max(...inside.map((i) => near(k.v, i.v))) * 0.3 }))
    .sort((a, b) => b.n - a.n)
    .map((x) => x.k)
  const out: Door[] = []
  const take = (kind: Door['kind'], from: Kept[]) => {
    const free = from.filter((k) => !out.some((d) => d.kept === k))
    if (free.length) out.push({ kind, kept: free[turn % free.length] })
  }
  take('near', rest.slice(0, 5))
  take('side', rest.filter((k) => k.category !== last.category).slice(1, 7))
  take('far', rest.slice(-7).reverse())
  return out
}

/** Where to start from words: what speaks of them, then what is close to that. */
function meet(words: string, turn = 0): Door[] {
  const asked = words
    .toLowerCase()
    .split(/[^\p{L}\d]+/u)
    .filter((w) => w.length > 3)
    .map((w) => w.slice(0, 5))
  const hits = library
    .map((k) => {
      const text =
        `${k.title} ${k.category} ${k.quote} ${k.v.france ? 'francese francia' : ''} ${k.v.slow ? 'tempo lento pazienza' : ''} ${k.v.repair ? 'riparare aggiustare' : ''} ${k.v.learn ? 'imparare studiare' : ''} ${k.v.nature ? 'natura' : ''}`.toLowerCase()
      return { k, n: asked.filter((w) => text.includes(w)).length }
    })
    .sort((a, b) => b.n - a.n)
  const good = hits.filter((h) => h.n > 0).map((h) => h.k)
  const pool = asked.length && good.length ? good : library.filter((_, i) => i % 5 === 1)
  const size = Math.max(pool.length, 1)
  return [0, 1, 2]
    .map((i) => pool[(turn * 3 + i) % size])
    .filter((k, i, all) => k && all.indexOf(k) === i)
    .map((kept) => ({ kind: 'near', kept }))
}

/** A change that glides: what was a door flies to its place on the line. */
function glide(change: () => void) {
  if (!document.startViewTransition || matchMedia('(prefers-reduced-motion: reduce)').matches) return change()
  void document.startViewTransition(() => flushSync(change)).finished.catch(() => {})
}

const motion = `
@keyframes route-draw { from { stroke-dashoffset: 1 } to { stroke-dashoffset: 0 } }
@keyframes route-rise { from { opacity: 0; transform: translateY(12px) } to { opacity: 1; transform: none } }
.route-line { stroke-dasharray: 1; animation: route-draw 400ms ease-out both; transition: d 250ms ease-out }
.route-rise { animation: route-rise 400ms cubic-bezier(.22,1,.36,1) both }
.route-dim { transition: opacity 250ms }
@media (prefers-reduced-motion: reduce) { .route-line, .route-rise { animation: none; transition: none } }
`

/* ---- the whole ---- */

type Place = { at: 'map' } | { at: 'new' } | { at: 'route'; id: number; stop?: number }

function Routes({ start = { at: 'map' }, walking }: { start?: Place; walking?: number }) {
  const [routes, setRoutes] = useState(sample)
  const [place, setPlace] = useState<Place>(start)
  const [walk, setWalk] = useState<number | undefined>(walking)
  const [undo, setUndo] = useState<{ what: string; back: Route[] }>()
  const route = place.at === 'route' ? routes.find((r) => r.id === place.id) : undefined

  useEffect(() => {
    if (!undo) return
    const t = setTimeout(() => setUndo(undefined), 6000)
    return () => clearTimeout(t)
  }, [undo])

  const go = (to: Place) =>
    glide(() => {
      setPlace(to)
      window.scrollTo(0, 0)
    })
  const change = (id: number, f: (r: Route) => Route) => setRoutes((all) => all.map((r) => (r.id === id ? f(r) : r)))

  return (
    <div className="min-h-dvh bg-surface text-default">
      <style>{motion}</style>
      {place.at === 'map' && (
        <MapView routes={routes} onOpen={(id, stop) => go({ at: 'route', id, stop })} onNew={() => go({ at: 'new' })} />
      )}
      {place.at === 'new' && (
        <Begin
          onBack={() => go({ at: 'map' })}
          onStart={(title, first) => {
            const id = uid++
            glide(() => {
              setRoutes((all) => [
                ...all,
                {
                  id,
                  hue: hues.find((h) => !all.some((r) => r.hue === h)) ?? 'slate',
                  title: title || (first ? by[first].title : ''),
                  stops: first ? [S(first, '', undefined, 'oggi')] : [],
                },
              ])
              setPlace({ at: 'route', id })
              window.scrollTo(0, 0)
            })
          }}
        />
      )}
      {route && (
        <RouteView
          key={route.id}
          route={route}
          routes={routes}
          arrive={place.at === 'route' ? place.stop : undefined}
          onChange={(f) => change(route.id, f)}
          onRemoveStop={(stop) => {
            setUndo({ what: 'Tappa tolta', back: routes })
            glide(() => change(route.id, (r) => ({ ...r, stops: r.stops.filter((s) => s.id !== stop) })))
          }}
          onRemove={() => {
            setUndo({ what: 'Rotta tolta', back: routes })
            setRoutes((all) => all.filter((r) => r.id !== route.id))
            go({ at: 'map' })
          }}
          onBack={() => go({ at: 'map' })}
          onCross={(id, stop) => go({ at: 'route', id, stop })}
          onWalk={setWalk}
        />
      )}
      {route && walk !== undefined && (
        <Walk
          route={route}
          from={walk}
          onClose={() => setWalk(undefined)}
          onThink={(text) =>
            change(route.id, (r) => ({ ...r, stops: [...r.stops, S(undefined, text, undefined, 'oggi')] }))
          }
        />
      )}
      {undo && (
        <div
          role="status"
          className="route-rise fixed bottom-6 left-1/2 z-tooltip flex -translate-x-1/2 items-center gap-2 rounded-card border border-default bg-pop py-1.5 pr-1.5 pl-4 text-body text-strong shadow-3"
        >
          {undo.what}
          <Button
            variant="ghost"
            size="sm"
            className="max-lg:min-h-11"
            onClick={() => {
              const back = undo.back
              setUndo(undefined)
              glide(() => setRoutes(back))
            }}
          >
            <Icon name="rotate-ccw" size="sm" />
            Annulla
          </Button>
        </div>
      )}
    </div>
  )
}

/* ---- the map: every route a line, an article in two is where they cross ---- */

/** The least width of a step: a label on each side of a bend. */
const COL = 190
const ROW = 176
const TOP = 64
/** How far a line runs straight on each side of a stop, so that it never crosses the stop's name. */
const FLAT = 66

function chart(routes: Route[], room: number) {
  const lines = routes.map((r) => r.stops.flatMap((s) => (s.kept ? [s.kept] : [])))
  const col: Record<string, number> = {}
  // Each article stands after the one before it in every route it is in; opposite orders stop at the cap.
  for (let pass = 0; pass < 12; pass++)
    for (const line of lines)
      line.forEach((k, i) => {
        col[k] = Math.max(col[k] ?? 0, i ? Math.min((col[line[i - 1]] ?? 0) + 1, 14) : 0)
      })
  const rows: Record<string, number[]> = {}
  lines.forEach((line, row) => line.forEach((k) => (rows[k] ??= []).push(row)))
  const steps = Math.max(0, ...Object.values(col)) + 1
  // Every line leaves from a sign with the route's name.
  const sign = room < 600 ? 150 : 216
  const from = sign + 96
  const wide = Math.max(COL, Math.min(280, (room - from) / steps))
  const x = (k: string) => from + col[k] * wide
  const y = (k: string) => TOP + (rows[k].reduce((a, b) => a + b, 0) / rows[k].length) * ROW
  /** Where a line passes a stop: beside the others it meets there. */
  const pass = (k: string, row: number) => y(k) + (rows[k].indexOf(row) - (rows[k].length - 1) / 2) * 9
  return {
    lines,
    rows,
    x,
    y,
    pass,
    sign,
    wide,
    width: from + steps * wide,
    height: TOP + (routes.length - 1) * ROW + 120,
  }
}

/** A metro line between two stops: straight past the names, bending in between. */
const curve = (x1: number, y1: number, x2: number, y2: number, out = FLAT) => {
  const [a, b] = [x1 + out, Math.max(x1 + out + 14, x2 - FLAT)]
  return `M${x1} ${y1} H${a} C${(a + b) / 2} ${y1} ${(a + b) / 2} ${y2} ${b} ${y2} H${x2}`
}

function MapView({
  routes,
  onOpen,
  onNew,
}: {
  routes: Route[]
  onOpen: (id: number, stop?: number) => void
  onNew: () => void
}) {
  const box = useRef<HTMLDivElement>(null)
  const [room, setRoom] = useState(0)
  useLayoutEffect(() => {
    const el = box.current
    if (!el) return
    const ro = new ResizeObserver(() => setRoom(el.clientWidth - 2 * parseFloat(getComputedStyle(el).paddingLeft)))
    ro.observe(el)
    return () => ro.disconnect()
  }, [])
  const c = useMemo(() => chart(routes, room), [routes, room])
  const [lit, setLit] = useState<number>()
  const [stop, setStop] = useState<string>()
  const dim = (...ids: number[]) => (lit !== undefined && !ids.includes(lit) ? 0.18 : 1)
  const here = stop ? by[stop] : undefined

  return (
    <main className="flex min-h-dvh flex-col">
      <header className="flex items-center justify-between px-5 pt-6 lg:px-10 lg:pt-8">
        <h1 className="text-display text-strong">Rotte</h1>
        <Button variant="primary" onClick={onNew} className="max-lg:min-h-11">
          <Icon name="plus" size="sm" />
          Nuova rotta
        </Button>
      </header>
      <div
        ref={box}
        className="mt-4 flex-1 overflow-x-auto px-5 pb-28 lg:px-10"
        tabIndex={0}
        role="group"
        aria-label="Mappa delle rotte"
      >
        <div className="relative" style={{ width: c.width, height: c.height }}>
          <svg aria-hidden="true" className="absolute inset-0" width={c.width} height={c.height} fill="none">
            {routes.map((r, row) => {
              const line = c.lines[row]
              const y0 = TOP + row * ROW
              const end = line.at(-1)
              const ex = end ? c.x(end) : c.sign
              const ey = end ? c.pass(end, row) : y0
              return (
                <g
                  key={r.id}
                  data-hue={r.hue}
                  className="route-dim"
                  style={{ opacity: dim(r.id) }}
                  stroke="var(--hue-solid)"
                  strokeLinecap="round"
                >
                  {line[0] && <path strokeWidth={8} d={curve(c.sign - 4, y0, c.x(line[0]), c.pass(line[0], row), 4)} />}
                  {line.slice(1).map((k, i) => (
                    <path
                      key={k}
                      pathLength={1}
                      className="route-line"
                      style={{ animationDelay: `${row * 80 + i * 110}ms` }}
                      strokeWidth={8}
                      d={curve(c.x(line[i]), c.pass(line[i], row), c.x(k), c.pass(k, row))}
                    />
                  ))}
                  <path d={curve(ex, ey, ex + c.wide - 34, y0)} strokeWidth={4} strokeDasharray="1 10" />
                </g>
              )
            })}
          </svg>
          {routes.map((r, row) => {
            const end = c.lines[row].at(-1)
            return (
              <div key={r.id} data-hue={r.hue} className="route-dim" style={{ opacity: dim(r.id) }}>
                <button
                  type="button"
                  onClick={() => onOpen(r.id)}
                  onPointerEnter={(e) => e.pointerType === 'mouse' && setLit(r.id)}
                  onPointerLeave={() => setLit(undefined)}
                  onFocus={() => setLit(r.id)}
                  onBlur={() => setLit(undefined)}
                  style={{ width: c.sign, top: TOP + row * ROW, borderColor: 'var(--hue-solid)' }}
                  className="absolute left-0 flex min-h-14 -translate-y-1/2 items-center rounded-popover border-4 bg-hue-soft px-3 py-2 text-left font-serif text-[1.125rem] leading-[1.15] text-strong transition hover:shadow-2 lg:text-[1.25rem]"
                >
                  {r.title}
                </button>
                <button
                  type="button"
                  aria-label={`Continua «${r.title}»`}
                  onClick={() => onOpen(r.id, -1)}
                  style={{ left: (end ? c.x(end) : c.sign) + c.wide - 34, top: TOP + row * ROW - 22 }}
                  className="absolute flex size-11 items-center justify-center rounded-full"
                >
                  <span className="flex size-7 items-center justify-center rounded-full border-2 border-dashed border-current text-hue">
                    <Icon name="plus" size="xs" />
                  </span>
                </button>
              </div>
            )
          })}
          {Object.keys(c.rows).map((k) => {
            const on = c.rows[k].map((row) => routes[row])
            const cross = on.length > 1
            return (
              <button
                key={k}
                type="button"
                onClick={() => setStop(stop === k ? undefined : k)}
                aria-expanded={stop === k}
                style={{
                  left: c.x(k) - 64,
                  // Between two routes the name goes above, where neither passes.
                  ...(cross ? { bottom: c.height - c.y(k) - 22 } : { top: c.y(k) - 22 }),
                  opacity: dim(...on.map((r) => r.id)),
                }}
                className={`route-dim group absolute flex w-32 ${cross ? 'flex-col-reverse' : 'flex-col'} items-center text-center`}
              >
                <span className="flex h-11 items-center">
                  <span
                    data-hue={cross ? undefined : on[0].hue}
                    style={{
                      height: 22 + (on.length - 1) * 9,
                      borderColor: cross ? 'var(--ot-text-strong)' : 'var(--hue-solid)',
                    }}
                    className={`w-[22px] rounded-full border-4 bg-surface transition group-hover:scale-125 ${stop === k ? 'scale-125' : ''}`}
                  />
                </span>
                <span className="line-clamp-3 text-meta text-default group-hover:text-strong">{by[k].title}</span>
              </button>
            )
          })}
        </div>
      </div>
      {here && (
        <section
          aria-label={here.title}
          className="route-rise fixed inset-x-0 bottom-0 z-overlay rounded-t-popover border border-default bg-pop p-5 pb-[calc(1.25rem+env(safe-area-inset-bottom))] shadow-3 lg:inset-x-auto lg:right-8 lg:bottom-8 lg:w-[26rem] lg:rounded-popover"
        >
          <div className="flex items-start justify-between gap-3">
            <p className="text-meta text-muted">
              {here.source} · {here.category}
            </p>
            <Button
              variant="ghost"
              size="sm"
              className="ui-btn--icon -my-2 -mr-2 max-lg:min-h-11 max-lg:min-w-11"
              aria-label="Chiudi"
              onClick={() => setStop(undefined)}
            >
              <Icon name="x" />
            </Button>
          </div>
          <blockquote className="mt-2 font-serif text-[1.25rem] leading-[1.4] text-strong">{here.quote}</blockquote>
          <p className="mt-2 text-body text-default">{here.title}</p>
          <div className="mt-4 flex flex-col gap-1">
            {c.rows[here.id].map((row) => {
              const r = routes[row]
              return (
                <button
                  key={r.id}
                  type="button"
                  data-hue={r.hue}
                  onClick={() => onOpen(r.id, r.stops.find((s) => s.kept === here.id)?.id)}
                  className="flex min-h-11 items-center gap-3 rounded-control bg-hue-soft px-3 text-left text-body font-medium text-strong"
                >
                  <span className="h-1 w-5 shrink-0 rounded-full bg-hue-solid" />
                  <span className="min-w-0 flex-1">{r.title}</span>
                  <Icon name="arrow-right" size="sm" className="shrink-0" />
                </button>
              )
            })}
          </div>
        </section>
      )}
    </main>
  )
}

/* ---- a new route: words, and what you kept answers while you write ---- */

function Begin({ onStart, onBack }: { onStart: (title: string, first?: string) => void; onBack: () => void }) {
  const [title, setTitle] = useState('')
  const [turn, setTurn] = useState(0)
  const doors = meet(title, turn)
  return (
    <main className="mx-auto max-w-[60rem] px-5 pt-3 pb-20 lg:px-10">
      <Back onBack={onBack} />
      <form
        className="mt-10 lg:mt-20"
        onSubmit={(e) => {
          e.preventDefault()
          if (title.trim()) onStart(title.trim())
        }}
      >
        <textarea
          autoFocus
          value={title}
          onChange={(e) => {
            setTitle(e.target.value.replace(/\n/g, ' '))
            setTurn(0)
          }}
          onKeyDown={(e) => {
            if (e.key !== 'Enter' || e.nativeEvent.isComposing) return
            e.preventDefault()
            e.currentTarget.form?.requestSubmit()
          }}
          aria-label="Nuova rotta"
          placeholder="Cucina francese, o una domanda"
          rows={1}
          maxLength={200}
          className="field-sizing-content w-full resize-none bg-transparent font-serif text-[2.25rem] leading-[1.1] tracking-[-0.015em] text-strong outline-none placeholder:text-faint lg:text-[3.5rem]"
        />
      </form>
      <div className="mt-10 flex items-center justify-between lg:mt-16">
        <h2 className="text-title text-strong">Parti da qui</h2>
        <Shuffle onTurn={() => glide(() => setTurn(turn + 1))} />
      </div>
      <div className="mt-3 grid gap-3 lg:grid-cols-3">
        {doors.map((d) => (
          <DoorCard key={d.kept.id} door={d} onGo={() => onStart(title.trim(), d.kept.id)} />
        ))}
      </div>
      {title.trim() && (
        <Button variant="link" className="mt-6 max-lg:min-h-11" onClick={() => onStart(title.trim())}>
          Parti senza tappe
        </Button>
      )}
    </main>
  )
}

function Back({ onBack }: { onBack: () => void }) {
  return (
    <Button variant="ghost" size="sm" className="-ml-2.5 max-lg:min-h-11" onClick={onBack}>
      <Icon name="arrow-left" size="sm" />
      Rotte
    </Button>
  )
}

function Shuffle({ onTurn }: { onTurn: () => void }) {
  return (
    <Button variant="ghost" size="sm" className="max-lg:min-h-11" onClick={onTurn}>
      <Icon name="shuffle" size="sm" />
      Altre strade
    </Button>
  )
}

function DoorCard({
  door: { kind, kept: k },
  named,
  onGo,
  onLook,
}: {
  door: Door
  named?: boolean
  onGo: () => void
  onLook?: (on: boolean) => void
}) {
  return (
    <button
      type="button"
      data-door={k.id}
      onClick={onGo}
      onPointerEnter={() => onLook?.(true)}
      onPointerLeave={() => onLook?.(false)}
      onFocus={() => onLook?.(true)}
      onBlur={() => onLook?.(false)}
      style={{ viewTransitionName: `k-${k.id}` }}
      className="group flex h-full w-full flex-col rounded-popover border border-default bg-surface p-4 text-left transition hover:-translate-y-0.5 hover:border-strong hover:shadow-2"
    >
      <span className="flex items-center gap-2 text-meta text-muted">
        {named && <span className="font-medium text-hue">{doorName[kind]}</span>}
        <span className="truncate">{k.source}</span>
      </span>
      <span className="mt-2 font-serif text-[1.125rem] leading-[1.4] text-strong">{k.quote}</span>
      <span className="mt-auto pt-3 text-meta text-default">{k.title}</span>
    </button>
  )
}

/* ---- a route ---- */

type Point = { x: number; y: number }

function RouteView({
  route,
  routes,
  arrive,
  onChange,
  onRemoveStop,
  onRemove,
  onBack,
  onCross,
  onWalk,
}: {
  route: Route
  routes: Route[]
  /** The stop to arrive at; -1 is the end of the road. */
  arrive?: number
  onChange: (f: (r: Route) => Route) => void
  onRemoveStop: (id: number) => void
  onRemove: () => void
  onBack: () => void
  onCross: (id: number, stop: number) => void
  onWalk: (from: number) => void
}) {
  const [turn, setTurn] = useState(0)
  const [editing, setEditing] = useState<number>()
  const [thinking, setThinking] = useState(false)
  const [look, setLook] = useState<string>()
  const [dragging, setDragging] = useState<number>()
  const [points, setPoints] = useState<Record<string, Point>>({})
  const box = useRef<HTMLDivElement>(null)
  const doors = useMemo(() => fork(route, turn), [route, turn])

  // The line passes where the stops really are: measured after every change of what is on the page.
  useLayoutEffect(() => {
    const el = box.current
    if (!el) return
    const measure = () => {
      const o = el.getBoundingClientRect()
      const wide = window.innerWidth >= 1024
      const [a, b] = wide ? [22, 74] : [12, 36]
      const next: Record<string, Point> = {}
      let right = false
      el.querySelectorAll<HTMLElement>('[data-stop]').forEach((s) => {
        if (s.dataset.bond === 'contradicts') right = !right
        next[`s${s.dataset.stop}`] = { x: right ? b : a, y: s.offsetTop + 13 }
      })
      el.querySelectorAll<HTMLElement>('[data-door]').forEach((d) => {
        const r = d.getBoundingClientRect()
        next[`d${d.dataset.door}`] = wide
          ? { x: r.left - o.left + 28, y: r.top - o.top }
          : { x: r.left - o.left, y: r.top - o.top + r.height / 2 }
      })
      setPoints((was) => (JSON.stringify(was) === JSON.stringify(next) ? was : next))
    }
    measure()
    const ro = new ResizeObserver(measure)
    ro.observe(el)
    return () => ro.disconnect()
  }, [route, doors, editing, thinking, dragging])

  useEffect(() => {
    if (arrive === undefined) return
    const el = box.current?.querySelector(arrive === -1 ? '[data-fork]' : `[data-stop="${arrive}"]`)
    el?.scrollIntoView({ block: 'center' })
  }, [arrive])

  const step = (kept: string) => {
    const s = S(kept, '', undefined, 'oggi')
    setLook(undefined)
    glide(() => {
      onChange((r) => ({ ...r, stops: [...r.stops, s] }))
      setEditing(s.id)
      setTurn(0)
    })
    setTimeout(
      () =>
        box.current?.querySelector(`[data-stop="${s.id}"]`)?.scrollIntoView({ block: 'center', behavior: 'smooth' }),
      420,
    )
  }

  const move = (id: number, to: number) =>
    onChange((r) => {
      const from = r.stops.findIndex((s) => s.id === id)
      if (to < 0 || to >= r.stops.length || to === from) return r
      const stops = [...r.stops]
      stops.splice(to, 0, ...stops.splice(from, 1))
      return { ...r, stops }
    })

  const now = route.stops.findLast((s) => !s.kept)
  const last = route.stops.at(-1)
  const at = (key: string) => points[key]
  const down = (p: Point, q: Point) =>
    `M${p.x} ${p.y} C${p.x} ${(p.y + q.y) / 2} ${q.x} ${(p.y + q.y) / 2} ${q.x} ${q.y}`
  const across = (p: Point, q: Point) => {
    const h = q.y - 36
    const side = Math.sign(q.x - p.x) * Math.min(14, Math.abs(q.x - p.x) / 2)
    return `M${p.x} ${p.y} V${h - 14} Q${p.x} ${h} ${p.x + side} ${h} H${q.x - side} Q${q.x} ${h} ${q.x} ${h + 14} V${q.y - 5}`
  }
  /** To a door: down the line's own lane past the last stop, then across; on a phone, into its side. */
  const toDoor = (p: Point, q: Point) =>
    window.innerWidth >= 1024
      ? across(p, q)
      : `M${p.x} ${p.y} V${q.y - 16} Q${p.x} ${q.y} ${Math.max(p.x + 14, q.x - 6)} ${q.y}`

  return (
    <main data-hue={route.hue} className="mx-auto max-w-[60rem] px-5 pt-3 pb-28 lg:px-10">
      <div className="flex items-center justify-between">
        <Back onBack={onBack} />
        <RemoveRoute onRemove={onRemove} />
      </div>
      <header className="mt-6 lg:mt-10">
        <textarea
          value={route.title}
          onChange={(e) => {
            const title = e.target.value.replace(/\n/g, ' ')
            onChange((r) => ({ ...r, title }))
          }}
          onKeyDown={(e) => {
            if (e.key !== 'Enter') return
            e.preventDefault()
            e.currentTarget.blur()
          }}
          aria-label="Titolo della rotta"
          rows={1}
          maxLength={200}
          className="field-sizing-content w-full resize-none rounded-control bg-transparent font-serif text-[2.25rem] leading-[1.1] tracking-[-0.015em] text-strong outline-none lg:text-[3.25rem]"
        />
        {now && <p className="mt-3 max-w-[40rem] font-serif text-[1.25rem] leading-[1.4] text-hue">{now.text}</p>}
        {route.stops.length > 1 && (
          <Button variant="primary" size="lg" className="mt-6" onClick={() => onWalk(0)}>
            <Icon name="play" size="sm" />
            Percorri
          </Button>
        )}
      </header>

      <div ref={box} className="relative mt-10">
        <svg
          aria-hidden="true"
          className="pointer-events-none absolute inset-0 size-full overflow-visible"
          fill="none"
          stroke="var(--hue-solid)"
          strokeLinecap="round"
        >
          {route.stops.slice(1).map((s, i) => {
            const p = at(`s${route.stops[i].id}`)
            const q = at(`s${s.id}`)
            return (
              p &&
              q && (
                <path
                  key={s.id}
                  pathLength={1}
                  className="route-line"
                  style={{ animationDelay: `${Math.min(i, 8) * 70}ms` }}
                  strokeWidth={7}
                  d={down(p, q)}
                />
              )
            )
          })}
          {doors.map((d) => {
            const p = last ? at(`s${last.id}`) : { x: 22, y: -30 }
            const q = at(`d${d.kept.id}`)
            return (
              p &&
              q && (
                <path
                  key={d.kept.id}
                  d={toDoor(p, q)}
                  strokeWidth={look === d.kept.id ? 7 : 4}
                  strokeDasharray={look === d.kept.id ? undefined : '1 10'}
                  style={{ transition: 'stroke-width 120ms' }}
                />
              )
            )
          })}
        </svg>

        <ol className="relative">
          {route.stops.map((s, i) => (
            <StopRow
              key={s.id}
              stop={s}
              at={at(`s${s.id}`)}
              crossings={routes.flatMap((r) => {
                const there = r.id !== route.id && s.kept ? r.stops.find((t) => t.kept === s.kept) : undefined
                return there ? [{ route: r, stop: there.id }] : []
              })}
              editing={editing === s.id}
              dragging={dragging === s.id}
              onEdit={(on) => setEditing(on ? s.id : undefined)}
              onSet={(c) =>
                onChange((r) => ({ ...r, stops: r.stops.map((t) => (t.id === s.id ? { ...t, ...c } : t)) }))
              }
              onRemove={() => onRemoveStop(s.id)}
              onCross={onCross}
              onRead={() => onWalk(i)}
              onKeyMove={(by) => glide(() => move(s.id, i + by))}
              onDrag={(y) => {
                if (y === undefined) return setDragging(undefined)
                setDragging(s.id)
                const rows = [...(box.current?.querySelectorAll<HTMLElement>('[data-stop]') ?? [])]
                const over = rows.findIndex((el) => {
                  const r = el.getBoundingClientRect()
                  return y >= r.top && y < r.bottom
                })
                // Only once past the middle of the other, or two of different heights would swap back and forth.
                if (over < 0 || over === i) return
                const r = rows[over].getBoundingClientRect()
                if (over > i ? y > r.bottom - Math.min(r.height / 2, 60) : y < r.top + Math.min(r.height / 2, 60))
                  move(s.id, over)
              }}
            />
          ))}
        </ol>

        {thinking ? (
          <Thought
            onCancel={() => setThinking(false)}
            onSave={(text) => {
              setThinking(false)
              glide(() => onChange((r) => ({ ...r, stops: [...r.stops, S(undefined, text, undefined, 'oggi')] })))
            }}
          />
        ) : (
          <div data-fork className="pt-6 pl-14 lg:pt-10 lg:pl-0">
            <div className="grid gap-3 lg:grid-cols-3">
              {doors.map((d) => (
                <DoorCard
                  key={d.kept.id}
                  door={d}
                  named
                  onGo={() => step(d.kept.id)}
                  onLook={(on) => setLook(on ? d.kept.id : undefined)}
                />
              ))}
            </div>
            <div className="mt-3 flex flex-wrap items-center gap-1 max-lg:-ml-2.5">
              <Shuffle onTurn={() => glide(() => setTurn(turn + 1))} />
              <Button variant="ghost" size="sm" className="max-lg:min-h-11" onClick={() => setThinking(true)}>
                <Icon name="pencil" size="sm" />
                Scrivi un pensiero
              </Button>
            </div>
          </div>
        )}
      </div>
    </main>
  )
}

function RemoveRoute({ onRemove }: { onRemove: () => void }) {
  return (
    <Button
      variant="ghost"
      size="sm"
      className="ui-btn--icon -mr-2 max-lg:min-h-11 max-lg:min-w-11"
      aria-label="Togli la rotta"
      title="Togli la rotta"
      onClick={onRemove}
    >
      <Icon name="x" />
    </Button>
  )
}

function StopRow({
  stop: s,
  at,
  crossings,
  editing,
  dragging,
  onEdit,
  onSet,
  onRemove,
  onCross,
  onRead,
  onKeyMove,
  onDrag,
}: {
  stop: Stop
  /** Where the line passes it. */
  at?: Point
  crossings: { route: Route; stop: number }[]
  editing: boolean
  dragging: boolean
  onEdit: (on: boolean) => void
  onSet: (c: Partial<Stop>) => void
  onRemove: () => void
  onCross: (route: number, stop: number) => void
  onRead: () => void
  onKeyMove: (by: number) => void
  /** The pointer's height while the stop is dragged, undefined when it is let go. */
  onDrag: (y?: number) => void
}) {
  const k = s.kept ? by[s.kept] : undefined
  const name = k?.title ?? s.text
  const held = useRef(false)
  return (
    <li
      data-stop={s.id}
      data-bond={s.bond}
      style={{ viewTransitionName: k ? `k-${k.id}` : `t-${s.id}` }}
      className={`relative pb-10 pl-14 lg:pl-28 ${dragging ? 'z-raised' : ''}`}
    >
      <span
        aria-hidden="true"
        style={{ left: (at?.x ?? 22) - 11, transition: 'left 250ms ease-out' }}
        className={`absolute top-0.5 flex size-[22px] items-center justify-center ${
          k ? '' : 'rounded-full bg-hue-solid text-surface'
        }`}
      >
        {k ? (
          <span
            className="size-[22px] shrink-0 rounded-full border-4 bg-surface"
            style={{ borderColor: 'var(--hue-solid)' }}
          />
        ) : (
          <Icon name="pencil" size="xs" />
        )}
      </span>
      <div className={`rounded-popover transition ${dragging ? '-m-3 bg-pop p-3 shadow-3' : ''}`}>
        <div className="flex min-h-7 items-center gap-2 text-meta text-muted">
          {s.bond && !editing && <span className="font-medium text-hue">{bonds[s.bond].label}</span>}
          <span className="truncate">{k ? k.source : 'Un pensiero'}</span>
          <span className="shrink-0">{s.at}</span>
          <span className="ml-auto flex shrink-0">
            <Button
              variant="ghost"
              size="sm"
              className="ui-btn--icon max-lg:min-h-11 max-lg:min-w-11"
              aria-label={`Modifica «${name}»`}
              aria-expanded={editing}
              onClick={() => onEdit(!editing)}
            >
              <Icon name="ellipsis" size="sm" />
            </Button>
            <button
              type="button"
              aria-label={`Sposta «${name}»: trascina, o frecce su e giù`}
              className="flex size-8 cursor-grab touch-none items-center justify-center rounded-control text-muted hover:bg-hover hover:text-default active:cursor-grabbing max-lg:size-11"
              onPointerDown={(e) => {
                held.current = true
                e.currentTarget.setPointerCapture(e.pointerId)
              }}
              onPointerMove={(e) => held.current && onDrag(e.clientY)}
              onPointerUp={() => {
                held.current = false
                onDrag()
              }}
              onPointerCancel={() => {
                held.current = false
                onDrag()
              }}
              onKeyDown={(e) => {
                const by = e.key === 'ArrowUp' ? -1 : e.key === 'ArrowDown' ? 1 : 0
                if (!by) return
                e.preventDefault()
                onKeyMove(by)
              }}
            >
              <Icon name="grip-vertical" size="sm" />
            </button>
          </span>
        </div>
        {k ? (
          <button type="button" onClick={onRead} className="mt-1 block w-full text-left">
            <span className="block max-w-[40rem] font-serif text-[1.375rem] leading-[1.35] text-strong lg:text-[1.625rem]">
              {k.quote}
            </span>
            <span className="mt-2 block text-body text-default hover:underline">{k.title}</span>
          </button>
        ) : editing ? (
          <textarea
            autoFocus
            value={s.text}
            onChange={(e) => onSet({ text: e.target.value })}
            aria-label="Il pensiero"
            rows={2}
            className="ui-input mt-1 field-sizing-content max-w-[40rem] resize-none font-serif text-[1.25rem]"
          />
        ) : (
          <p className="mt-1 max-w-[40rem] font-serif text-[1.375rem] leading-[1.35] text-hue italic lg:text-[1.625rem]">
            {s.text}
          </p>
        )}
        {k && s.text && !editing && <p className="mt-2 max-w-[36rem] text-prose text-default">{s.text}</p>}
        {crossings.length > 0 && (
          <div className="mt-3 flex flex-wrap gap-2">
            {crossings.map((c) => (
              <button
                key={c.route.id}
                type="button"
                data-hue={c.route.hue}
                onClick={() => onCross(c.route.id, c.stop)}
                className="flex min-h-8 items-center gap-2 rounded-full bg-hue-soft px-3 text-meta font-medium text-hue max-lg:min-h-11"
              >
                <span className="h-1 w-4 rounded-full bg-hue-solid" />
                {c.route.title}
                <Icon name="arrow-right" size="xs" />
              </button>
            ))}
          </div>
        )}
        {editing && (
          <div className="route-rise mt-4 flex max-w-[36rem] flex-col gap-3">
            {k && (
              <>
                <div role="group" aria-label="Che cosa porta alla rotta" className="grid grid-cols-3 gap-2">
                  {(Object.keys(bonds) as Bond[]).map((b) => (
                    <button
                      key={b}
                      type="button"
                      aria-pressed={s.bond === b}
                      onClick={() => onSet({ bond: s.bond === b ? undefined : b })}
                      className={`flex min-h-11 flex-col items-center justify-center gap-1 rounded-control border px-1 py-2 text-meta font-medium transition ${
                        s.bond === b
                          ? 'border-transparent bg-hue-soft text-hue'
                          : 'border-default text-default hover:bg-hover'
                      }`}
                    >
                      <Turn bond={b} />
                      {bonds[b].label}
                    </button>
                  ))}
                </div>
                <input
                  value={s.text}
                  onChange={(e) => onSet({ text: e.target.value })}
                  onKeyDown={(e: KeyboardEvent) => e.key === 'Enter' && onEdit(false)}
                  aria-label="Perché?"
                  placeholder="Perché?"
                  className="ui-input max-lg:min-h-11"
                />
              </>
            )}
            <div className="flex gap-2">
              <Button className="max-lg:min-h-11" onClick={() => onEdit(false)}>
                Fatto
              </Button>
              <Button variant="ghost" className="max-lg:min-h-11" onClick={onRemove}>
                Togli
              </Button>
            </div>
          </div>
        )}
      </div>
    </li>
  )
}

/** How each bond bends the line. */
function Turn({ bond }: { bond: Bond }) {
  const d = { supports: 'M20 1V19', deepens: 'M20 1V19', contradicts: 'M12 1C12 12 28 8 28 19' }[bond]
  return (
    <svg
      aria-hidden="true"
      width="40"
      height="20"
      fill="none"
      stroke="currentColor"
      strokeWidth="3"
      strokeLinecap="round"
    >
      <path d={d} />
      {bond === 'deepens' && <circle cx="20" cy="10" r="5" className="fill-surface" />}
    </svg>
  )
}

function Thought({ onSave, onCancel }: { onSave: (text: string) => void; onCancel: () => void }) {
  const [text, setText] = useState('')
  return (
    <form
      className="route-rise relative pl-14 lg:pl-28"
      onSubmit={(e) => {
        e.preventDefault()
        if (text.trim()) onSave(text.trim())
      }}
    >
      <textarea
        autoFocus
        value={text}
        onChange={(e) => setText(e.target.value)}
        aria-label="Cosa pensi, adesso?"
        placeholder="Cosa pensi, adesso?"
        rows={1}
        className="field-sizing-content w-full resize-none bg-transparent font-serif text-[1.375rem] leading-[1.35] text-strong outline-none placeholder:text-faint lg:text-[1.625rem]"
      />
      <div className="mt-3 flex gap-2">
        <Button variant="primary" type="submit" disabled={!text.trim()} className="max-lg:min-h-11">
          Salva
        </Button>
        <Button variant="ghost" className="max-lg:min-h-11" onClick={onCancel}>
          Annulla
        </Button>
      </div>
    </form>
  )
}

/* ---- walking a route: one stop at a time, the line under your feet ---- */

function Walk({
  route,
  from,
  onClose,
  onThink,
}: {
  route: Route
  from: number
  onClose: () => void
  onThink: (text: string) => void
}) {
  const [stops] = useState(route.stops) // a thought written at the end does not lengthen the walk
  const [i, setI] = useState(from)
  const [text, setText] = useState('')
  const box = useRef<HTMLDivElement>(null)
  const touch = useRef<number>(undefined)
  const s = stops[i]
  const k = s?.kept ? by[s.kept] : undefined
  const to = (n: number) => setI(Math.max(0, Math.min(stops.length, n)))
  useEffect(() => box.current?.focus(), [])
  const lead: ReactNode = i === 0 ? null : !k ? 'Allora ho pensato' : s.bond ? bonds[s.bond].word : 'Poi'

  return (
    <div
      ref={box}
      role="dialog"
      aria-modal="true"
      aria-label={route.title}
      tabIndex={-1}
      data-hue={route.hue}
      onKeyDown={(e) => {
        if (e.key === 'Escape') return onClose()
        if ((e.target as HTMLElement).tagName === 'TEXTAREA') return
        if (e.key === 'ArrowRight') to(i + 1)
        if (e.key === 'ArrowLeft') to(i - 1)
      }}
      onTouchStart={(e) => (touch.current = e.touches[0].clientX)}
      onTouchEnd={(e) => {
        const d = e.changedTouches[0].clientX - (touch.current ?? 0)
        if (Math.abs(d) > 50) to(i + (d < 0 ? 1 : -1))
      }}
      className="fixed inset-0 z-overlay flex flex-col bg-hue-soft text-strong outline-none"
    >
      <div className="flex items-center justify-between px-5 pt-[calc(1rem+env(safe-area-inset-top))] lg:px-10 lg:pt-8">
        <p className="truncate text-body font-medium text-hue">{route.title}</p>
        <Button
          variant="ghost"
          className="ui-btn--icon min-h-11 min-w-11 text-hue"
          aria-label="Chiudi"
          onClick={onClose}
        >
          <Icon name="x" />
        </Button>
      </div>
      <div
        key={i}
        aria-live="polite"
        className="route-rise mx-auto flex w-full max-w-[52rem] flex-1 flex-col justify-center overflow-y-auto px-5 py-6 lg:px-10"
      >
        {s ? (
          <>
            {lead && <p className="font-serif text-[1.5rem] text-hue italic lg:text-[2rem]">{lead}</p>}
            <p className="mt-2 font-serif text-[1.875rem] leading-[1.2] tracking-[-0.01em] text-balance lg:text-[3.25rem] lg:leading-[1.12]">
              {k ? k.quote : s.text}
            </p>
            {k && (
              <p className="mt-6 text-prose text-default">
                {k.title} <span className="text-muted">{k.source}</span>
              </p>
            )}
            {k && s.text && (
              <p
                className="mt-4 max-w-[36rem] border-l-4 border-hue-solid pl-4 font-serif text-[1.25rem] leading-[1.4]"
                style={{ borderColor: 'var(--hue-solid)' }}
              >
                {s.text}
              </p>
            )}
          </>
        ) : (
          <form
            onSubmit={(e) => {
              e.preventDefault()
              if (text.trim()) onThink(text.trim())
              onClose()
            }}
          >
            <textarea
              autoFocus
              value={text}
              onChange={(e) => setText(e.target.value)}
              aria-label="E adesso, cosa pensi?"
              placeholder="E adesso, cosa pensi?"
              rows={1}
              className="field-sizing-content w-full resize-none bg-transparent font-serif text-[1.875rem] leading-[1.2] outline-none placeholder:text-muted lg:text-[3.25rem]"
            />
            <Button variant="primary" size="lg" type="submit" className="mt-6">
              {text.trim() ? 'Aggiungi alla rotta' : 'Fine'}
            </Button>
          </form>
        )}
      </div>
      <nav
        aria-label="Tappe"
        className="mx-auto flex w-full max-w-[52rem] items-center gap-2 px-3 pb-[calc(1.25rem+env(safe-area-inset-bottom))] lg:px-10 lg:pb-10"
      >
        <Button
          variant="ghost"
          className="ui-btn--icon min-h-11 min-w-11 text-hue"
          aria-label="Tappa prima"
          disabled={i === 0}
          onClick={() => to(i - 1)}
        >
          <Icon name="arrow-left" />
        </Button>
        <ol className="relative flex flex-1 items-center justify-between">
          <span aria-hidden="true" className="absolute inset-x-3 h-1.5 rounded-full bg-hue-solid opacity-25" />
          <span
            aria-hidden="true"
            className="absolute left-3 h-1.5 rounded-full bg-hue-solid"
            style={{
              width: `calc(${(i / stops.length) * 100}% - ${(i / stops.length) * 24}px)`,
              transition: 'width 250ms ease-out',
            }}
          />
          {[...stops, undefined].map((t, n) => (
            <li key={n} className="relative">
              <button
                type="button"
                aria-label={t ? (t.kept ? by[t.kept].title : t.text) : 'Fine'}
                aria-current={n === i ? 'step' : undefined}
                onClick={() => to(n)}
                className="flex h-11 w-6 items-center justify-center"
              >
                <span
                  style={{ borderColor: 'var(--hue-solid)', transition: 'all 250ms' }}
                  className={`rounded-full border-4 ${n === i ? 'size-6 bg-surface' : n < i ? 'size-3 bg-hue-solid' : 'size-3 bg-surface'}`}
                />
              </button>
            </li>
          ))}
        </ol>
        <Button
          variant="ghost"
          className="ui-btn--icon min-h-11 min-w-11 text-hue"
          aria-label="Tappa dopo"
          disabled={i === stops.length}
          onClick={() => to(i + 1)}
        >
          <Icon name="arrow-right" />
        </Button>
      </nav>
    </div>
  )
}

export const Mappa: StoryObj = { name: 'Mappa', render: () => <Routes /> }
export const Rotta: StoryObj = { name: 'Una rotta', render: () => <Routes start={{ at: 'route', id: 1 }} /> }
export const Bivio: StoryObj = { name: 'Il bivio', render: () => <Routes start={{ at: 'route', id: 3, stop: -1 }} /> }
export const Nuova: StoryObj = { name: 'Nuova', render: () => <Routes start={{ at: 'new' }} /> }
export const Percorri: StoryObj = {
  name: 'Percorri',
  render: () => <Routes start={{ at: 'route', id: 1 }} walking={3} />,
}
