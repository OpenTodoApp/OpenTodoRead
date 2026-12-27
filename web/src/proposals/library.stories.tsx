import type { Meta, StoryObj } from '@storybook/react-vite'
import { useEffect, useRef, useState, type ReactNode } from 'react'
import { Button, hueOf, Icon, Logo, SegmentedControl, SidebarGroup, SidebarItem, type IconName } from '../ui'
import {
  dateOf,
  dayName,
  dayOf,
  text,
  useLibrary,
  wasRoute,
  type Act,
  type Article,
  type Library,
  type Size,
  type Status,
} from './library-sample'

// "It is as if I lost articles now and then" (the maintainer, 2026-12-27). Opening an article marks it read, and what is
// read leaves every place but Explore › Everything, in the order it was published. Three ways out, to touch: one library
// for everything (A), Today going back day by day (B), and what was touched last always at hand (C). In all of them an
// article says where it is, opening it is not reading it, and the routes are gone: each becomes a collection.
const meta: Meta = { title: 'Proposals/library', parameters: { layout: 'fullscreen' } }
export default meta

type Way = 'a' | 'b' | 'c'
type PlaceId = 'today' | 'listen' | 'later' | 'memory' | 'explore' | 'library'

const icons: Record<Status, IconName> = {
  new: 'circle',
  later: 'clock',
  started: 'book-open',
  read: 'check',
  skipped: 'x',
}

const daysAgo = (ago: number) => {
  const d = dayOf(ago)
  return d === 0
    ? 'oggi'
    : d === 1
      ? 'ieri'
      : d < 7
        ? dateOf(d).toLocaleDateString('it', { weekday: 'long' })
        : `il ${dateOf(d).toLocaleDateString('it', { day: 'numeric', month: 'short' })}`
}

/** Where an article is, in words: the same ones on its row, on its page and in the note after a move. */
function whereIs(a: Article, ago?: number): string {
  const when = ago === undefined ? '' : ` ${daysAgo(ago)}`
  if (a.status === 'new') return 'Mai aperto'
  if (a.status === 'later') return 'Da leggere'
  if (a.status === 'started') return 'Iniziato'
  return (a.status === 'read' ? 'Letto' : 'Saltato') + when
}

/** The state of an article as a button: it says where the article is, and moves it. */
function Where({ a, lib, phone, wide = false }: { a: Article; lib: Library; phone: boolean; wide?: boolean }) {
  const [open, setOpen] = useState(false)
  const move = (to: Partial<Article>, act: Act, said: string) => {
    setOpen(false)
    lib.change(a.id, to, act, said)
  }
  const choice = (icon: IconName, label: string, on: boolean, run: () => void) => (
    <button
      key={label}
      type="button"
      role="menuitemradio"
      aria-checked={on}
      onClick={run}
      className={`flex w-full cursor-pointer items-center gap-3 rounded-control px-3 text-start text-body hover:bg-hover ${phone ? 'min-h-12' : 'min-h-9'} ${on ? 'font-medium text-strong' : 'text-default'}`}
    >
      <Icon name={icon} className={on ? 'text-accent' : 'text-muted'} />
      <span className="flex-1">{label}</span>
      {on && <Icon name="check" size="xs" className="text-accent" />}
    </button>
  )
  const label = whereIs(a, lib.done(a))
  return (
    <span className={`relative block ${open ? 'z-overlay' : ''}`}>
      <button
        type="button"
        aria-haspopup="menu"
        aria-expanded={open}
        aria-label={`${label}. Sposta «${a.title}»`}
        onClick={() => setOpen(!open)}
        className={`flex cursor-pointer items-center gap-1.5 rounded-control text-meta whitespace-nowrap outline-none hover:bg-hover focus-visible:ring-2 focus-visible:ring-focus ${phone ? 'min-h-11 px-2' : 'min-h-8 px-2'} ${a.status === 'started' || a.status === 'later' ? 'text-accent' : 'text-muted'} ${wide ? 'border border-default' : ''}`}
      >
        <Icon name={icons[a.status]} size="xs" />
        {label}
        {wide && <Icon name="chevron-right" size="xs" className="rotate-90" />}
      </button>
      {open && (
        <>
          <button
            type="button"
            aria-label="Chiudi"
            tabIndex={-1}
            onClick={() => setOpen(false)}
            className="fixed inset-0 z-overlay cursor-default"
          />
          <div
            role="menu"
            aria-label="Dove sta"
            onKeyDown={(e) => e.key === 'Escape' && setOpen(false)}
            className={`absolute top-full z-overlay mt-1 w-60 rounded-popover border border-default bg-pop p-1 shadow-3 ${wide ? 'start-0' : 'end-0'}`}
          >
            {choice('clock', 'Da leggere', a.status === 'later', () =>
              move({ status: 'later' }, 'later', 'È tra quelli da leggere'),
            )}
            {choice('check', 'Letto', a.status === 'read', () =>
              move({ status: 'read', progress: undefined }, 'read', 'È tra i letti'),
            )}
            {choice('circle', 'Mai aperto', a.status === 'new', () =>
              move({ status: 'new', progress: undefined }, 'back', 'È tra quelli mai aperti'),
            )}
            <div className="mx-2 my-1 border-t border-soft" />
            {choice('bookmark', a.kept ? `Conservato in ${a.kept}` : 'Conserva', !!a.kept, () =>
              a.kept
                ? move({ kept: undefined }, 'back', 'Non è più conservato')
                : move({ kept: 'Tecnica' }, 'kept', 'Conservato in Tecnica'),
            )}
          </div>
        </>
      )}
    </span>
  )
}

/** The card of an article: what it is, and where it is. Moving it changes the words, never makes the card fly away. */
function Card({
  a,
  lib,
  phone,
  onOpen,
  number,
}: {
  a: Article
  lib: Library
  phone: boolean
  onOpen: (id: number) => void
  number?: number
}) {
  return (
    <li className="group flex min-w-0 items-start gap-2 border-b border-soft py-1 last:border-b-0">
      {number !== undefined && <span className="mt-3 w-5 shrink-0 text-meta text-muted tabular-nums">{number}</span>}
      <button
        type="button"
        onClick={() => onOpen(a.id)}
        className={`min-w-0 flex-1 cursor-pointer rounded-control py-2.5 text-start outline-none focus-visible:ring-2 focus-visible:ring-focus`}
      >
        <span
          className={`line-clamp-2 font-serif text-[1.0625rem] leading-snug group-hover:underline ${a.status === 'read' || a.status === 'skipped' ? 'text-muted' : 'text-strong'}`}
        >
          {a.title}
        </span>
        <span className="mt-1 flex min-w-0 items-center gap-1.5 text-meta text-muted">
          <span aria-hidden data-hue={hueOf(a.source)} className="size-2 shrink-0 rounded-full bg-hue-solid" />
          <span className="truncate">{a.source}</span>
          <span className="shrink-0">
            ·{' '}
            {a.progress && a.status !== 'read'
              ? `${Math.max(1, Math.round(a.minutes * (1 - a.progress)))} min alla fine`
              : `${a.minutes} min`}
          </span>
          {a.kept && (
            <span className="flex min-w-0 items-center gap-1 text-accent">
              <Icon name="bookmark" size="xs" className="fill-current" />
              <span className={phone ? 'sr-only' : 'truncate'}>{a.kept}</span>
            </span>
          )}
        </span>
      </button>
      <span className="mt-1.5 shrink-0">
        <Where a={a} lib={lib} phone={phone} />
      </span>
    </li>
  )
}

/** A list by the day the person last did something with each article, a page at a time. What was in it when it was come
 * to stays where it was, whatever is done with it: only its words change, until the person goes elsewhere. */
function ByDay({
  list,
  lib,
  phone,
  onOpen,
  by = (a) => lib.touched(a) ?? a.arrived,
}: {
  list: Article[]
  lib: Library
  phone: boolean
  onOpen: (id: number) => void
  by?: (a: Article) => number
}) {
  const [room, setRoom] = useState(30)
  const [stay] = useState(() => new Map(list.map((a) => [a.id, by(a)])))
  const at = (a: Article) => stay.get(a.id) ?? by(a)
  const all = lib.articles.filter((a) => stay.has(a.id) || list.includes(a))
  const sorted = [...all].sort((a, b) => at(a) - at(b)).slice(0, room)
  const days = [...new Set(sorted.map((a) => dayOf(at(a))))]
  return (
    <>
      {days.map((d) => (
        <section key={d} className="mt-8 first:mt-6">
          <h2 className="text-meta font-semibold text-muted">{dayName(d)}</h2>
          <ul className="mt-1">
            {sorted
              .filter((a) => dayOf(at(a)) === d)
              .map((a) => (
                <Card key={a.id} a={a} lib={lib} phone={phone} onOpen={onOpen} />
              ))}
          </ul>
        </section>
      ))}
      {all.length > room && (
        <Button className="mt-6 min-h-11" onClick={() => setRoom(room + 60)}>
          Più indietro
        </Button>
      )}
    </>
  )
}

const page = 'mx-auto w-full max-w-[46rem]'
const heading = 'font-serif text-[2rem] leading-[1.12] tracking-[-0.015em] text-strong'

function Pill({ on, onClick, children }: { on: boolean; onClick: () => void; children: ReactNode }) {
  return (
    <button
      type="button"
      aria-pressed={on}
      onClick={onClick}
      className={`flex min-h-9 shrink-0 cursor-pointer items-center gap-1.5 rounded-full px-3.5 text-body outline-none focus-visible:ring-2 focus-visible:ring-focus focus-visible:ring-inset ${on ? 'bg-accent text-on-accent' : 'bg-sunken text-default hover:bg-hover'}`}
    >
      {children}
    </button>
  )
}

function Nothing({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="mt-14 max-w-[44ch]">
      <p className="font-serif text-[1.375rem] leading-tight text-strong">{title}</p>
      <p className="mt-2 text-body text-muted">{children}</p>
    </div>
  )
}

function Search({ value, onChange, focus = false }: { value: string; onChange: (v: string) => void; focus?: boolean }) {
  const field = useRef<HTMLInputElement>(null)
  useEffect(() => {
    if (focus) field.current?.focus()
  }, [focus])
  return (
    <label className="flex min-h-12 items-center gap-3 rounded-surface border border-strong bg-surface px-4 focus-within:outline-2 focus-within:outline-focus">
      <Icon name="search" className="shrink-0 text-muted" />
      <input
        ref={field}
        type="search"
        value={value}
        onChange={(e) => onChange(e.target.value)}
        aria-label="Ritrova un articolo"
        placeholder="Ritrova un articolo"
        className="min-w-0 flex-1 bg-transparent text-[1rem] text-strong outline-none placeholder:text-muted"
      />
    </label>
  )
}

const finds = (a: Article, q: string) =>
  q
    .toLowerCase()
    .split(/\s+/)
    .every((w) => `${a.title} ${a.source} ${a.kept ?? ''}`.toLowerCase().includes(w))

// --- A. One library -------------------------------------------------------------------------------------------------

type Tab = 'recent' | 'later' | 'read' | 'kept' | 'new'
const tabs: { id: Tab; label: string; has: (a: Article, touched: boolean) => boolean }[] = [
  { id: 'recent', label: 'Recenti', has: (_, touched) => touched },
  { id: 'later', label: 'Da leggere', has: (a) => a.status === 'later' || a.status === 'started' },
  { id: 'read', label: 'Letti', has: (a) => a.status === 'read' },
  { id: 'kept', label: 'Conservati', has: (a) => !!a.kept },
  { id: 'new', label: 'Mai aperti', has: (a) => a.status === 'new' || a.status === 'skipped' },
]
const nothing: Record<Tab, [string, string]> = {
  recent: ['Qui arriva quello che tocchi', 'Apri un articolo, mettilo da parte o conservalo: da quel momento è qui.'],
  later: ['Niente da leggere', 'Qui stanno quelli messi da parte e quelli lasciati a metà.'],
  read: ['Ancora nessuno', 'Un articolo arriva qui quando sei in fondo, o quando lo dici tu.'],
  kept: ['Niente di conservato', 'Quello che conservi resta per sempre, con le tue sottolineature.'],
  new: ['Li hai visti tutti', ''],
}

function LibraryPage({
  lib,
  phone,
  onOpen,
  searching,
  start = 'recent',
}: {
  lib: Library
  phone: boolean
  onOpen: (id: number) => void
  searching: boolean
  start?: Tab
}) {
  const [tab, setTab] = useState<Tab>(start)
  const [shelf, setShelf] = useState('')
  const [q, setQ] = useState('')
  const touched = (a: Article) => lib.touched(a) !== undefined
  const at = tabs.find((t) => t.id === tab)!
  const list = q.trim()
    ? lib.articles.filter((a) => finds(a, q.trim()))
    : lib.articles.filter(
        (a) => at.has(a, touched(a)) && (tab !== 'kept' || !shelf || a.kept === shelf || a.collections.includes(shelf)),
      )
  const shelves = [...new Set(lib.articles.flatMap((a) => (a.kept ? [a.kept] : [])))].sort()
  const route = lib.articles.filter((a) => a.collections.includes(wasRoute))
  return (
    <div className={page}>
      <h1 className={heading}>Libreria</h1>
      <div className="mt-5">
        <Search value={q} onChange={setQ} focus={searching} />
      </div>
      {!q.trim() && (
        <div
          role="group"
          aria-label="Quali"
          className="-mx-5 mt-4 flex gap-1.5 overflow-x-auto px-5 [scrollbar-width:none]"
        >
          {tabs.map((t) => (
            <Pill
              key={t.id}
              on={tab === t.id}
              onClick={() => {
                setTab(t.id)
                setShelf('')
              }}
            >
              {t.label}
            </Pill>
          ))}
        </div>
      )}
      {!q.trim() && tab === 'kept' && shelves.length > 0 && (
        <div role="group" aria-label="Scaffali e raccolte" className="mt-4 flex flex-wrap gap-x-5 gap-y-1">
          {[...shelves, ...(route.length ? [wasRoute] : [])].map((s) => (
            <button
              key={s}
              type="button"
              aria-pressed={shelf === s}
              onClick={() => setShelf(shelf === s ? '' : s)}
              className={`flex min-h-9 cursor-pointer items-center gap-1.5 text-body hover:text-strong ${shelf === s ? 'font-semibold text-strong underline decoration-2 underline-offset-8' : 'text-muted'}`}
            >
              <Icon name={s === wasRoute ? 'layers' : 'library'} size="xs" /> {s}
            </button>
          ))}
        </div>
      )}
      {list.length === 0 && !lib.said ? (
        q.trim() ? (
          <Nothing title="Non c’è">Ho guardato in tutti gli articoli, anche letti e saltati.</Nothing>
        ) : (
          <Nothing title={nothing[tab][0]}>{nothing[tab][1]}</Nothing>
        )
      ) : shelf === wasRoute && !q.trim() ? (
        <ol className="mt-6">
          {route.map((a, i) => (
            <Card key={a.id} a={a} number={i + 1} lib={lib} phone={phone} onOpen={onOpen} />
          ))}
        </ol>
      ) : (
        <ByDay
          key={`${tab}${shelf}${q}`}
          list={list}
          lib={lib}
          phone={phone}
          onOpen={onOpen}
          by={tab === 'new' && !q ? (a) => a.arrived : undefined}
        />
      )}
    </div>
  )
}

// --- Today, and B: its days ------------------------------------------------------------------------------------------

const fiveOf = (lib: Library) => lib.articles.filter((a) => a.arrived < 31).slice(0, 5)

function TodayFive({ lib, phone, onOpen }: { lib: Library; phone: boolean; onOpen: (id: number) => void }) {
  const five = fiveOf(lib)
  return (
    <ul className="mt-6">
      {five.map((a) => (
        <Card key={a.id} a={a} lib={lib} phone={phone} onOpen={onOpen} />
      ))}
    </ul>
  )
}

const did: { acts: Act[]; title: string }[] = [
  { acts: ['read'], title: 'Hai letto' },
  { acts: ['opened'], title: 'Hai aperto e lasciato' },
  { acts: ['later'], title: 'Hai messo da parte' },
  { acts: ['kept'], title: 'Hai conservato' },
  { acts: ['skipped'], title: 'Hai saltato' },
]

function DaysPage({
  lib,
  phone,
  onOpen,
  start = 0,
}: {
  lib: Library
  phone: boolean
  onOpen: (id: number) => void
  start?: number
}) {
  const [day, setDay] = useState(start)
  const [back, setBack] = useState(14)
  const on = (d: number) => lib.events.filter((e) => dayOf(e.ago) === d)
  const here = on(day)
  const read = new Set(here.filter((e) => e.act === 'read').map((e) => e.id))
  // Today's five are above, and say what was done with them.
  const above = new Set(day === 0 ? fiveOf(lib).map((a) => a.id) : [])
  const first = Math.max(0, ...lib.events.map((e) => dayOf(e.ago)))
  const groups = did
    .map((g) => {
      const ids = new Set(here.filter((e) => g.acts.includes(e.act)).map((e) => e.id))
      return {
        ...g,
        list: lib.articles.filter(
          (a) => ids.has(a.id) && !above.has(a.id) && !(g.acts[0] === 'opened' && read.has(a.id)),
        ),
      }
    })
    .filter((g) => g.list.length > 0)
  return (
    <div className={page}>
      <nav aria-label="Giorni" className="-mx-5 overflow-x-auto px-5 [scrollbar-width:none]">
        <div className="flex w-max gap-1">
          {Array.from({ length: back }, (_, d) => {
            const n = new Set(on(d).map((e) => e.id)).size
            const date = dateOf(d)
            return (
              <button
                key={d}
                type="button"
                disabled={!n && d > 0}
                aria-current={day === d ? 'date' : undefined}
                data-tip={dayName(d)}
                onClick={() => setDay(d)}
                className={`flex h-16 w-12 cursor-pointer flex-col items-center justify-center gap-0.5 rounded-card outline-none focus-visible:ring-2 focus-visible:ring-focus focus-visible:ring-inset disabled:cursor-default disabled:text-faint ${day === d ? 'bg-accent-soft text-accent' : 'text-default enabled:hover:bg-hover'}`}
              >
                <span className="text-hint first-letter:uppercase">
                  {date.toLocaleDateString('it', { weekday: 'short' })}
                </span>
                <span className="text-title tabular-nums">{date.getDate()}</span>
                {/* How much there is to find that day: a trace, not a number. */}
                <span
                  aria-hidden
                  className={`h-1 rounded-full ${n ? 'bg-accent' : 'bg-transparent'} ${n > 3 ? 'w-6' : n > 1 ? 'w-3.5' : 'w-1'}`}
                />
              </button>
            )
          })}
          {first >= back && (
            <Button variant="ghost" className="h-16" onClick={() => setBack(back + 14)}>
              Più indietro
            </Button>
          )}
        </div>
      </nav>
      <h1 className={`${heading} mt-8`}>{day === 0 ? 'Buongiorno' : dayName(day)}</h1>
      {day === 0 && <TodayFive lib={lib} phone={phone} onOpen={onOpen} />}
      {groups.map((g) => (
        <section key={g.title} className="mt-9">
          <h2 className="text-meta font-semibold text-muted">{day === 0 ? `${g.title}, oggi` : g.title}</h2>
          <ul className="mt-1">
            {g.list.map((a) => (
              <Card key={a.id} a={a} lib={lib} phone={phone} onOpen={onOpen} />
            ))}
          </ul>
        </section>
      ))}
    </div>
  )
}

// --- C. What was touched last, always at hand ------------------------------------------------------------------------

function Trail({
  lib,
  phone,
  onOpen,
  onClose,
}: {
  lib: Library
  phone: boolean
  onOpen: (id: number) => void
  onClose: () => void
}) {
  const [q, setQ] = useState('')
  const list = lib.articles.filter((a) => (q.trim() ? finds(a, q.trim()) : lib.touched(a) !== undefined))
  return (
    <div
      className={`absolute inset-0 z-overlay flex justify-center bg-scrim ${phone ? 'items-end' : 'items-start pt-[8vh]'}`}
      onClick={(e) => e.target === e.currentTarget && onClose()}
    >
      <div
        role="dialog"
        aria-label="Ritrova"
        onKeyDown={(e) => e.key === 'Escape' && onClose()}
        className={`flex min-h-0 flex-col bg-pop shadow-3 ${phone ? 'h-[88%] w-full rounded-t-phone-card' : 'max-h-[76vh] w-[40rem] rounded-popover border border-default'}`}
      >
        <div className="flex items-center gap-2 p-4 pb-2">
          <div className="min-w-0 flex-1">
            <Search value={q} onChange={setQ} focus />
          </div>
          <Button variant="ghost" className="ui-btn--icon size-11" aria-label="Chiudi" onClick={onClose}>
            <Icon name="x" />
          </Button>
        </div>
        <div className="min-h-0 flex-1 overflow-y-auto px-5 pb-8">
          {list.length ? (
            <ByDay key={q} list={list} lib={lib} phone={phone} onOpen={onOpen} />
          ) : (
            <Nothing title={q ? 'Non c’è' : 'Ancora niente'}>
              {q
                ? 'Ho guardato in tutti gli articoli, anche letti e saltati.'
                : 'Gli ultimi articoli che apri o sposti sono qui, da qualsiasi pagina.'}
            </Nothing>
          )}
        </div>
      </div>
    </div>
  )
}

// --- The article and the frame ---------------------------------------------------------------------------------------

function ArticlePage({ a, lib, phone, onBack }: { a: Article; lib: Library; phone: boolean; onBack: () => void }) {
  const box = useRef<HTMLDivElement>(null)
  const finish = () => {
    const el = box.current
    if (!el || a.status === 'read' || el.scrollTop < 40) return
    if (el.scrollTop + el.clientHeight > el.scrollHeight - 60)
      lib.change(a.id, { status: 'read', progress: undefined }, 'read', 'Sei in fondo: è tra i letti')
  }
  return (
    <div ref={box} onScroll={finish} className="h-full overflow-y-auto bg-surface">
      <div className="sticky top-0 z-sticky flex items-center gap-2 bg-surface px-3 py-2">
        <Button variant="ghost" className="ui-btn--icon size-11" aria-label="Indietro" onClick={onBack}>
          <Icon name="arrow-left" />
        </Button>
        <Where a={a} lib={lib} phone={phone} wide />
      </div>
      <article className="mx-auto max-w-[40rem] px-5 pt-6 pb-24">
        <p className="text-meta text-muted">
          {a.source} · {a.minutes} min
        </p>
        <h1 className="mt-2 font-serif text-[2rem] leading-[1.15] tracking-[-0.015em] text-strong">{a.title}</h1>
        {text.map((p) => (
          <p key={p} className="mt-5 font-serif text-[1.125rem] leading-[1.65] text-default">
            {p}
          </p>
        ))}
        <div className="mt-10 flex flex-wrap gap-2 border-t border-soft pt-8">
          {a.status !== 'read' && (
            <Button
              variant="primary"
              className="min-h-11"
              onClick={() => lib.change(a.id, { status: 'read', progress: undefined }, 'read', 'È tra i letti')}
            >
              <Icon name="check" /> L’ho letto
            </Button>
          )}
          {!a.kept && (
            <Button
              className="min-h-11"
              onClick={() => lib.change(a.id, { kept: 'Tecnica' }, 'kept', 'Conservato in Tecnica')}
            >
              <Icon name="bookmark" /> Conserva
            </Button>
          )}
        </div>
      </article>
    </div>
  )
}

const allPlaces: Record<PlaceId, { icon: IconName; label: string }> = {
  today: { icon: 'sparkles', label: 'Oggi' },
  listen: { icon: 'headphones', label: 'Ascolta' },
  later: { icon: 'clock', label: 'Più tardi' },
  memory: { icon: 'bookmark', label: 'Memoria' },
  library: { icon: 'library', label: 'Libreria' },
  explore: { icon: 'compass', label: 'Esplora' },
}
const placesOf: Record<Way, PlaceId[]> = {
  a: ['today', 'listen', 'library', 'explore'],
  b: ['today', 'listen', 'later', 'memory', 'explore'],
  c: ['today', 'listen', 'later', 'memory', 'explore'],
}

function App({
  way,
  size,
  phone,
  at = 'today',
  tab,
  day,
  trail = false,
}: {
  way: Way
  size: Size
  phone: boolean
  at?: PlaceId
  tab?: Tab
  day?: number
  trail?: boolean
}) {
  const lib = useLibrary(size)
  const [place, setPlace] = useState<PlaceId>(at)
  const [times, setTimes] = useState(0)
  const [reading, setReading] = useState<number>()
  const [finding, setFinding] = useState(trail)
  const [searching, setSearching] = useState(false)
  const a = lib.articles.find((x) => x.id === reading)
  const { said, hush } = lib
  useEffect(() => {
    if (!said) return
    const t = setTimeout(hush, 6000)
    return () => clearTimeout(t)
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [said])

  const go = (to: PlaceId, search = false) => {
    setPlace(to)
    setReading(undefined)
    setFinding(false)
    setSearching(search)
    setTimes((n) => n + 1)
  }
  const open = (id: number) => {
    const it = lib.articles.find((x) => x.id === id)
    setReading(id)
    setFinding(false)
    // Opened is not read: it is halfway until its end, or until the person says so. What was put off stays so.
    if (it?.status === 'new' || it?.status === 'skipped') lib.change(id, { status: 'started', progress: 0.1 }, 'opened')
    else lib.change(id, {}, 'opened')
  }
  const find = () => (way === 'a' ? go('library', true) : setFinding(true))
  const last = lib.articles
    .filter((x) => lib.touched(x) !== undefined)
    .sort((x, y) => lib.touched(x)! - lib.touched(y)!)
    .slice(0, 6)
  const plainList = (title: string, list: Article[], empty: string) => (
    <div className={page}>
      <h1 className={heading}>{title}</h1>
      {list.length || lib.said ? (
        <ByDay list={list} lib={lib} phone={phone} onOpen={open} />
      ) : (
        <Nothing title="Niente, per ora">{empty}</Nothing>
      )}
    </div>
  )
  const shown =
    place === 'library' ? (
      <LibraryPage lib={lib} phone={phone} onOpen={open} searching={searching} start={tab} />
    ) : place === 'today' ? (
      way === 'b' ? (
        <DaysPage lib={lib} phone={phone} onOpen={open} start={day} />
      ) : (
        <div className={page}>
          <h1 className={heading}>Buongiorno</h1>
          <TodayFive lib={lib} phone={phone} onOpen={open} />
        </div>
      )
    ) : place === 'later' ? (
      plainList(
        'Più tardi',
        lib.articles.filter((x) => x.status === 'later' || x.status === 'started'),
        'Qui stanno quelli messi da parte e quelli lasciati a metà.',
      )
    ) : place === 'memory' ? (
      plainList(
        'Memoria',
        lib.articles.filter((x) => x.kept),
        'Quello che conservi resta per sempre.',
      )
    ) : (
      <div className={page}>
        <h1 className={heading}>{allPlaces[place].label}</h1>
        <p className="mt-4 text-body text-muted">Questa pagina resta com’è.</p>
      </div>
    )

  const note = lib.said && (
    <div
      role="status"
      className={`absolute start-1/2 z-overlay flex w-max max-w-[92%] -translate-x-1/2 items-center gap-1 rounded-popover border border-default bg-pop py-1 ps-4 pe-1 text-body text-default shadow-3 ${phone && !a ? 'bottom-24' : 'bottom-5'}`}
    >
      <span className="min-w-0">{lib.said}</span>
      <Button variant="ghost" className="min-h-11 text-accent" onClick={lib.undo}>
        Annulla
      </Button>
    </div>
  )

  return (
    <div className={`relative flex h-full min-h-0 w-full overflow-hidden ${phone ? 'bg-surface' : 'bg-sidebar'}`}>
      {!phone && (
        <aside className="flex w-60 shrink-0 flex-col px-3 pt-5">
          <div className="flex items-center gap-2 px-2 pb-2">
            <Logo size={22} />
            <span className="min-w-0 flex-1 truncate font-semibold tracking-tight text-strong">OpenTodo Read</span>
            <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label="Ritrova" onClick={find}>
              <Icon name="search" />
            </Button>
          </div>
          <nav aria-label="Luoghi" className="space-y-0.5">
            {placesOf[way].map((p) => (
              <SidebarItem
                key={p}
                icon={allPlaces[p].icon}
                label={allPlaces[p].label}
                active={place === p}
                onClick={() => go(p)}
              />
            ))}
          </nav>
          {way === 'c' && last.length > 0 && (
            <SidebarGroup title="Ultimi toccati">
              {last.map((x) => (
                <SidebarItem key={x.id} icon={icons[x.status]} tone="own" label={x.title} onClick={() => open(x.id)} />
              ))}
              <SidebarItem icon="rotate-ccw" tone="quiet" label="Tutti" onClick={() => setFinding(true)} />
            </SidebarGroup>
          )}
        </aside>
      )}
      <main
        className={`relative min-w-0 flex-1 ${phone ? '' : 'my-2 me-2 overflow-hidden rounded-surface border border-default bg-surface shadow-2'}`}
      >
        {/* The list stays where it was under the article. */}
        <div
          key={times}
          className={`h-full overflow-y-auto px-5 ${phone ? 'pt-6 pb-32' : 'pt-12 pb-20'} ${a ? 'hidden' : ''}`}
        >
          {shown}
        </div>
        {a && <ArticlePage key={a.id} a={a} lib={lib} phone={phone} onBack={() => setReading(undefined)} />}
      </main>
      {phone && !a && (
        <div className="absolute inset-x-0 bottom-0 z-bar flex items-center gap-3 bg-linear-to-t from-surface via-surface/80 to-transparent px-4 pt-8 pb-4">
          <nav
            aria-label="Luoghi"
            className="flex flex-1 items-center rounded-full border border-soft bg-pop p-1 shadow-3"
          >
            {placesOf[way].map((p) => (
              <button
                key={p}
                type="button"
                aria-label={allPlaces[p].label}
                aria-current={place === p ? 'page' : undefined}
                onClick={() => go(p)}
                className={`grid h-12 min-w-0 flex-1 cursor-pointer place-items-center rounded-full ${place === p ? 'bg-raised text-accent shadow-2' : 'text-muted'}`}
              >
                <Icon name={allPlaces[p].icon} size="md" />
              </button>
            ))}
          </nav>
          <button
            type="button"
            aria-label="Ritrova"
            onClick={find}
            className="grid size-14 shrink-0 cursor-pointer place-items-center rounded-full bg-accent text-on-accent shadow-3"
          >
            <Icon name="search" size="md" />
          </button>
        </div>
      )}
      {finding && <Trail lib={lib} phone={phone} onOpen={open} onClose={() => setFinding(false)} />}
      {note}
    </div>
  )
}

function useNarrow() {
  const query = '(max-width: 1023px)'
  const [narrow, setNarrow] = useState(() => matchMedia(query).matches)
  useEffect(() => {
    const m = matchMedia(query)
    const f = () => setNarrow(m.matches)
    m.addEventListener('change', f)
    return () => m.removeEventListener('change', f)
  }, [])
  return narrow
}

// --- What happens to an article today, and with these ----------------------------------------------------------------

const today: { does: string; now: string; then: string }[] = [
  {
    does: 'Lo apri e torni indietro',
    now: 'È segnato letto. Sparisce dalle liste da leggere, anche se hai visto solo il titolo.',
    then: 'È «Iniziato» finché non arrivi in fondo o dici «L’ho letto». Resta tra quelli da leggere.',
  },
  {
    does: 'Lo leggi fino in fondo',
    now: 'Lo ritrovi solo in Esplora › Tutto, o nella sua fonte, in ordine di pubblicazione: nessuna lista dice che cosa hai letto ieri.',
    then: 'È tra i letti, sotto il giorno in cui l’hai letto.',
  },
  {
    does: 'Lo metti in Più tardi e poi lo leggi',
    now: 'Esce da Più tardi e nessun posto ricorda che c’era.',
    then: 'Cambia parola, da «Da leggere» a «Letto oggi». Lo ritrovi dov’era.',
  },
  {
    does: 'Apri una cartella dalla barra',
    now: 'Vedi solo i non letti. Se hai letto tutto dice «Tutto letto», come se fosse vuota.',
    then: 'Vedi tutti gli articoli della cartella, quelli letti più tenui.',
  },
  {
    does: 'Lo cerchi',
    now: 'La ricerca degli articoli e quella della Memoria sono due, in due posti.',
    then: 'Una sola, su tutto, e ogni risultato dice dove sta.',
  },
]

function Why() {
  return (
    <div tabIndex={0} role="region" aria-label="Perché" className="h-full overflow-y-auto bg-surface px-5 pt-10 pb-20">
      <div className="mx-auto max-w-[60rem]">
        <h1 className={`${heading} max-w-[24ch]`}>Un articolo letto non ha più un posto</h1>
        <dl className="mt-8">
          {today.map((t) => (
            <div key={t.does} className="grid gap-x-8 gap-y-3 border-t border-soft py-5 md:grid-cols-3">
              <dt className="font-serif text-[1.1875rem] leading-snug text-strong">{t.does}</dt>
              <dd className="text-body text-muted">
                <span className="mb-1 block font-semibold">Oggi</span>
                {t.now}
              </dd>
              <dd className="text-body text-default">
                <span className="mb-1 block font-semibold text-accent">In tutte e tre le proposte</span>
                {t.then}
              </dd>
            </div>
          ))}
        </dl>
        <h2 className="mt-10 font-serif text-[1.375rem] text-strong">E i percorsi?</h2>
        <p className="mt-3 max-w-[62ch] text-prose text-default">
          Via, in tutte e tre. Ogni percorso già fatto diventa una raccolta con lo stesso nome e lo stesso ordine;
          quello che avevi scritto tra una tappa e l’altra diventa una nota sull’articolo. Nella proposta A ne trovi uno
          sotto Conservati: «{wasRoute}».
        </p>
      </div>
    </div>
  )
}

const ways: { id: Way | 'why'; label: string; line: string }[] = [
  { id: 'why', label: 'Perché', line: 'Dove finisce un articolo, oggi.' },
  { id: 'a', label: 'A · Libreria', line: 'Più tardi, Memoria e tutto il resto in un posto solo.' },
  { id: 'b', label: 'B · Giorni', line: 'Oggi torna indietro nel tempo, giorno per giorno.' },
  { id: 'c', label: 'C · Scia', line: 'I luoghi restano; gli ultimi toccati sono sempre a portata.' },
]

/** All of it to touch: the three proposals, on a computer or a phone, with an empty library, a small or a large one. */
function Playground() {
  const narrow = useNarrow()
  const [way, setWay] = useState<Way | 'why'>('a')
  const [size, setSize] = useState<Size>('pochi')
  const [device, setDevice] = useState<'computer' | 'telefono'>('computer')
  const phone = narrow || device === 'telefono'
  const app = way !== 'why' && (
    <App key={`${way}${size}${phone}`} way={way} size={size} phone={phone} at={way === 'a' ? 'library' : 'today'} />
  )
  return (
    <div className="flex h-dvh flex-col bg-canvas text-default">
      <header className="flex flex-wrap items-center gap-x-4 gap-y-2 border-b border-default px-3 py-2">
        <SegmentedControl
          label="Proposta"
          options={ways.map((w) => ({ id: w.id, label: narrow && w.id !== 'why' ? w.label.slice(4) : w.label }))}
          value={way}
          onChange={setWay}
          className="max-lg:w-full"
        />
        <p className="min-w-0 flex-1 text-meta text-muted max-lg:hidden">{ways.find((w) => w.id === way)!.line}</p>
        {way !== 'why' && (
          <>
            <SegmentedControl
              label="Quanti articoli"
              options={[
                { id: 'vuota', label: 'Appena iniziato' },
                { id: 'pochi', label: 'Una settimana' },
                { id: 'tanti', label: 'Un anno' },
              ]}
              value={size}
              onChange={setSize}
              className="max-lg:w-full"
            />
            {!narrow && (
              <SegmentedControl
                label="Schermo"
                options={[
                  { id: 'computer', label: 'Computer' },
                  { id: 'telefono', label: 'Telefono' },
                ]}
                value={device}
                onChange={setDevice}
              />
            )}
          </>
        )}
      </header>
      <div className="flex min-h-0 flex-1 items-center justify-center">
        {way === 'why' ? (
          <Why />
        ) : phone && !narrow ? (
          <div className="h-[min(844px,96%)] w-[390px] overflow-hidden rounded-[2rem] border border-strong shadow-3">
            {app}
          </div>
        ) : (
          app
        )}
      </div>
    </div>
  )
}

function Alone(props: Omit<Parameters<typeof App>[0], 'phone' | 'size'> & { size?: Size }) {
  const phone = useNarrow()
  return (
    <div className="h-dvh">
      <App key={`${phone}`} size="pochi" {...props} phone={phone} />
    </div>
  )
}

type Story = StoryObj
export const Prova: Story = { render: () => <Playground /> }
export const Perche: Story = {
  render: () => (
    <div className="h-dvh">
      <Why />
    </div>
  ),
}
export const ALibreria: Story = { render: () => <Alone way="a" at="library" /> }
export const AConservati: Story = { render: () => <Alone way="a" at="library" tab="kept" /> }
export const AVuota: Story = { render: () => <Alone way="a" at="library" size="vuota" /> }
export const BGiorni: Story = { render: () => <Alone way="b" /> }
export const BMercoledi: Story = { render: () => <Alone way="b" day={4} /> }
export const CScia: Story = { render: () => <Alone way="c" /> }
export const CRitrova: Story = { render: () => <Alone way="c" trail /> }
