import { useCallback, useEffect, useMemo, useRef, useState, type FormEvent } from 'react'
import {
  api,
  Refusal,
  type Cited,
  type Entity,
  type EntityCount,
  type Item,
  type LabelCount,
  type Person,
  type Show,
  type Source,
  type Suggestion,
} from './api'
import type { Words } from './i18n/words'
import { Settings } from './Settings'
import { Button, Field, Logo, Problem } from './ui'

/** What the list shows: every source, a folder, one source, a label or who an article is about; unread, saved or all;
 * and the words searched. */
type Place = { show: Show; source?: string; folder?: string; label?: string; entity?: Entity; q?: string }

function when(iso: string, lang: string): string {
  const d = new Date(iso)
  const hours = (Date.now() - d.getTime()) / 3_600_000
  if (hours < 24) return d.toLocaleTimeString(lang, { hour: '2-digit', minute: '2-digit' })
  return d.toLocaleDateString(lang, { day: 'numeric', month: 'short' })
}

export function Reader({ words, me, demo, onOut }: { words: Words; me: Person; demo: boolean; onOut: () => void }) {
  const lang = document.documentElement.lang || 'en'
  const [sources, setSources] = useState<Source[]>([])
  const [place, setPlaceOnly] = useState<Place>({ show: 'unread' })
  const [items, setItems] = useState<Item[]>([])
  const [next, setNext] = useState<string | undefined>()
  const [open, setOpen] = useState<Item | null>(null)
  const [adding, setAdding] = useState(false)
  const [settings, setSettings] = useState(false)
  const [loaded, setLoaded] = useState(false)
  const [problem, setProblem] = useState('')
  const [labels, setLabels] = useState<LabelCount[]>([])
  const [talked, setTalked] = useState<EntityCount[]>([])
  const [suggestions, setSuggestions] = useState<Suggestion[]>([])
  const [typed, setTyped] = useState('')
  const [aiReady, setAIReady] = useState(false)
  const [answer, setAnswer] = useState<{ question: string; text: string; sources: Cited[] } | null>(null)
  const [asking, setAsking] = useState(false)
  const listRef = useRef<HTMLUListElement>(null)
  const searchRef = useRef<HTMLInputElement>(null)
  const menuRef = useRef<HTMLDetailsElement>(null)

  const loadSources = useCallback(async () => {
    try {
      const [s, l, g, e] = await Promise.all([api.sources(), api.labels(), api.suggestions(), api.entities()])
      setSources(s.sources)
      setLabels(l.labels)
      setSuggestions(g.suggestions)
      setTalked(e.entities.slice(0, 8))
    } catch (e) {
      if (e instanceof Refusal && e.status === 401) onOut()
    }
  }, [onOut])

  const load = useCallback(
    async (p: Place) => {
      try {
        const r = await api.items(p)
        setItems(r.items)
        setNext(r.next)
        setProblem('')
      } catch (e) {
        if (e instanceof Refusal && e.status === 401) onOut()
        else setProblem(e instanceof Refusal && e.message ? e.message : words.offline)
      } finally {
        setLoaded(true)
      }
    },
    [onOut, words],
  )

  useEffect(() => {
    // Reading the server is the external system this effect follows; the state is set when it answers.
    // oxlint-disable-next-line react/set-state-in-effect
    void loadSources()
    // New articles arrive in the background: look again now and then, while the app is open.
    const t = setInterval(() => document.visibilityState === 'visible' && void loadSources(), 60_000)
    return () => clearInterval(t)
  }, [loadSources])

  useEffect(() => {
    // oxlint-disable-next-line react/set-state-in-effect
    void load(place)
  }, [place, load])

  const loadAI = useCallback(() => {
    api.ai().then(
      (c) => setAIReady(c.ready),
      () => setAIReady(false),
    )
  }, [])
  useEffect(loadAI, [loadAI])

  async function ask() {
    const question = typed.trim()
    if (!question || asking) return
    setAsking(true)
    setProblem('')
    try {
      const r = await api.ask(question, lang)
      setAnswer({ question, text: r.answer, sources: r.sources })
    } catch (e) {
      setProblem(e instanceof Refusal && e.message ? e.message : words.offline)
    } finally {
      setAsking(false)
    }
  }

  async function openCited(c: Cited) {
    try {
      void show((await api.item(c.id)).item)
    } catch {
      setProblem(words.offline)
    }
  }

  function setPlace(p: Place) {
    setPlaceOnly(p)
    setOpen(null)
    if (!p.q) setTyped('')
    if (menuRef.current) menuRef.current.open = false // on a phone, choosing closes the menu
  }

  // Searching looks in every article, read or not, a moment after the typing stops.
  useEffect(() => {
    const q = typed.trim()
    if (q === (place.q ?? '')) return
    const t = setTimeout(() => {
      setPlaceOnly((p) =>
        q ? { ...p, show: p.show === 'saved' ? 'saved' : 'all', q } : { ...p, show: 'unread', q: undefined },
      )
    }, 250)
    return () => clearTimeout(t)
  }, [typed, place.q])

  async function adopt(g: Suggestion) {
    setSuggestions((list) => list.filter((x) => x.key !== g.key))
    try {
      await api.addRule({ sourceId: g.sourceId, field: 'title', words: [g.word], action: 'read' })
      await Promise.all([load(place), loadSources()])
    } catch {
      setProblem(words.offline)
    }
  }

  function decline(g: Suggestion) {
    setSuggestions((list) => list.filter((x) => x.key !== g.key))
    api.dismiss(g.key).catch(() => setProblem(words.offline))
  }

  function setLabel(id: number, label: string, on: boolean) {
    const change = (i: Item) =>
      i.id !== id ? i : { ...i, labels: on ? [...new Set([...i.labels, label])] : i.labels.filter((l) => l !== label) }
    setItems((list) => list.map(change))
    setOpen((o) => (o ? change(o) : o))
    api.label(id, label, on).then(
      () => api.labels().then((r) => setLabels(r.labels)),
      () => setProblem(words.offline),
    )
  }

  const folders = useMemo(() => {
    const map = new Map<string, Source[]>()
    for (const s of sources) map.set(s.folder, [...(map.get(s.folder) ?? []), s])
    return [...map.entries()]
  }, [sources])

  const totalUnread = sources.reduce((n, s) => n + s.unread, 0)

  function patch(id: number, state: Partial<Pick<Item, 'read' | 'saved'>>) {
    setItems((list) => list.map((i) => (i.id === id ? { ...i, ...state } : i)))
    setOpen((o) => (o && o.id === id ? { ...o, ...state } : o))
    const item = items.find((i) => i.id === id)
    if (state.read !== undefined && item && item.read !== state.read) {
      setSources((list) =>
        list.map((s) => (s.id === item.sourceId ? { ...s, unread: s.unread + (state.read ? -1 : 1) } : s)),
      )
    }
    api.setItem(id, state).catch(() => setProblem(words.offline))
  }

  async function show(item: Item) {
    setOpen(item)
    window.scrollTo({ top: 0 }) // on a phone the article replaces the list
    if (!item.read) patch(item.id, { read: true })
    try {
      const full = (await api.item(item.id)).item
      setOpen((o) => (o && o.id === item.id ? { ...full, read: true } : o))
    } catch {
      setProblem(words.offline)
    }
  }

  async function more() {
    if (!next) return
    const r = await api.items({ ...place, before: next })
    setItems((list) => [...list, ...r.items])
    setNext(r.next)
  }

  async function markAll() {
    const upTo = Math.max(0, ...items.map((i) => i.id))
    await api.markRead({ source: place.source, folder: place.folder, upTo })
    await Promise.all([load(place), loadSources()])
  }

  // j and k move, m marks read, s saves, v opens the original: as in most readers.
  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if (e.key === '/' && !(e.target instanceof HTMLInputElement) && !adding && !settings) {
        e.preventDefault()
        searchRef.current?.focus()
        return
      }
      if (e.target instanceof HTMLInputElement || e.metaKey || e.ctrlKey || e.altKey || adding || settings) return
      const at = open ? items.findIndex((i) => i.id === open.id) : -1
      if (e.key === 'j' && at < items.length - 1) void show(items[at + 1])
      else if (e.key === 'k' && at > 0) void show(items[at - 1])
      else if (e.key === 'm' && open) patch(open.id, { read: !open.read })
      else if (e.key === 's' && open) patch(open.id, { saved: !open.saved })
      else if (e.key === 'v' && open) window.open(open.url, '_blank', 'noopener,noreferrer')
      else if (e.key === 'Escape' && open) setOpen(null)
      else return
      e.preventDefault()
    }
    addEventListener('keydown', onKey)
    return () => removeEventListener('keydown', onKey)
  })

  useEffect(() => {
    if (open) listRef.current?.querySelector(`[data-id="${open.id}"]`)?.scrollIntoView({ block: 'nearest' })
  }, [open])

  const title =
    place.source !== undefined
      ? (sources.find((s) => s.id === place.source)?.name ?? '')
      : place.folder !== undefined
        ? place.folder
        : place.label !== undefined
          ? place.label
          : place.entity !== undefined
            ? place.entity.name
            : place.show === 'saved'
              ? words.saved
              : words.everything
  const currentSource = place.source ? sources.find((s) => s.id === place.source) : undefined

  const nav = (
    <nav aria-label={words.sources} className="flex flex-col gap-1 text-[15px]">
      <NavItem
        active={!place.source && !place.folder && !place.label && !place.entity && place.show !== 'saved'}
        onClick={() => setPlace({ show: 'unread' })}
      >
        <span>{words.everything}</span>
        <Count n={totalUnread} />
      </NavItem>
      <NavItem active={place.show === 'saved'} onClick={() => setPlace({ show: 'saved' })}>
        <span>{words.saved}</span>
      </NavItem>
      {labels.length > 0 && (
        <div className="mt-3 flex flex-col gap-0.5">
          <h2 className="px-2 py-1 text-xs font-semibold tracking-wide text-muted uppercase">{words.labels}</h2>
          {labels.map((l) => (
            <NavItem
              key={l.label}
              active={place.label === l.label}
              onClick={() => setPlace({ show: 'all', label: l.label })}
            >
              <span className="truncate">{l.label}</span>
              <Count n={l.unread} />
            </NavItem>
          ))}
        </div>
      )}
      {talked.length > 0 && (
        <div className="mt-3 flex flex-col gap-0.5">
          <h2 className="px-2 py-1 text-xs font-semibold tracking-wide text-muted uppercase">{words.talkedAbout}</h2>
          {talked.map((e) => (
            <NavItem key={e.id} active={place.entity?.id === e.id} onClick={() => setPlace({ show: 'all', entity: e })}>
              <span className="truncate">{e.name}</span>
              <span className="text-xs text-muted tabular-nums">{e.count}</span>
            </NavItem>
          ))}
        </div>
      )}
      {folders.map(([folder, list]) => (
        <div key={folder} className="mt-3 flex flex-col gap-0.5">
          {folder && (
            <NavItem
              active={place.folder === folder && !place.source}
              onClick={() => setPlace({ show: 'unread', folder })}
              className="text-xs font-semibold tracking-wide text-muted uppercase"
            >
              <span>{folder}</span>
            </NavItem>
          )}
          {list.map((s) => (
            <NavItem
              key={s.id}
              active={place.source === s.id}
              onClick={() => setPlace({ show: 'unread', source: s.id })}
            >
              <span className={`truncate ${s.error ? 'text-danger' : ''}`} title={s.error ? words.sourceError : s.url}>
                {s.name}
              </span>
              <Count n={s.unread} />
            </NavItem>
          ))}
        </div>
      ))}
      <div className="mt-4 flex flex-col items-start gap-1">
        <Button variant="link" onClick={() => setAdding(true)}>
          + {words.addSource}
        </Button>
        <Button variant="link" onClick={() => setSettings(true)}>
          {words.settings}
        </Button>
      </div>
    </nav>
  )

  return (
    <div className="flex min-h-dvh flex-col lg:h-dvh">
      {demo && (
        <p role="status" className="bg-warning-soft px-4 py-1.5 text-center text-sm text-on-warning-soft">
          {words.demo}
        </p>
      )}
      <div className="mx-auto flex w-full max-w-[90rem] flex-1 lg:min-h-0">
        <aside className="hidden w-64 shrink-0 flex-col gap-6 overflow-y-auto border-r border-default px-4 py-5 lg:flex">
          <div className="flex items-center gap-2 px-2">
            <Logo />
            <span className="font-semibold tracking-tight">{words.name}</span>
          </div>
          {nav}
        </aside>

        <section
          className={`flex w-full flex-col border-r border-default lg:min-h-0 lg:w-[26rem] lg:shrink-0 ${open ? 'hidden lg:flex' : 'flex'}`}
          aria-label={title}
        >
          <header className="flex items-center gap-2 border-b border-default px-4 py-3">
            <details ref={menuRef} className="relative lg:hidden">
              <summary className="flex cursor-pointer list-none items-center gap-2" aria-label={words.sources}>
                <Logo size={24} />
              </summary>
              <div className="absolute top-9 left-0 z-10 w-72 rounded-card border border-default bg-surface p-3 shadow-lg">
                {nav}
              </div>
            </details>
            <h1 className="flex-1 truncate text-lg font-semibold">{title}</h1>
            <div role="group" className="flex rounded-control bg-sunken p-0.5 text-sm">
              {(['unread', 'all'] as const).map((s) =>
                place.show === 'saved' ? null : (
                  <button
                    key={s}
                    type="button"
                    aria-pressed={place.show === s}
                    className={`cursor-pointer rounded-md px-2 py-1 ${place.show === s ? 'bg-surface shadow-sm' : 'text-muted'}`}
                    onClick={() => setPlace({ ...place, show: s })}
                  >
                    {s === 'unread' ? words.unread : words.all}
                  </button>
                ),
              )}
            </div>
          </header>
          <div role="search" className="flex gap-2 border-b border-default px-4 py-2">
            <input
              ref={searchRef}
              type="search"
              value={typed}
              onChange={(e) => setTyped(e.target.value)}
              onKeyDown={(e) => e.key === 'Escape' && setTyped('')}
              placeholder={words.searchHint}
              aria-label={words.search}
              maxLength={200}
              className="w-full rounded-control bg-sunken px-3 py-1.5 text-[15px] outline-none placeholder:text-muted focus:ring-2 focus:ring-focus/40"
            />
            {aiReady && typed.trim() && (
              <Button variant="primary" title={words.askHint} disabled={asking} onClick={() => void ask()}>
                {words.ask}
              </Button>
            )}
          </div>
          {(asking || answer) && (
            <section
              aria-label={words.answer}
              aria-busy={asking}
              className="border-b border-default bg-accent-soft px-4 py-3 text-[15px]"
            >
              {asking ? (
                <p className="text-muted">{words.thinking}</p>
              ) : (
                answer && (
                  <>
                    <div className="mb-1 flex items-start justify-between gap-2">
                      <h2 className="text-sm font-semibold text-muted">{answer.question}</h2>
                      <Button variant="link" onClick={() => setAnswer(null)}>
                        {words.close}
                      </Button>
                    </div>
                    <Answer text={answer.text} sources={answer.sources} onOpen={(c) => void openCited(c)} />
                    {answer.sources.length > 0 && (
                      <ol className="mt-2 flex flex-col gap-0.5 text-sm">
                        {answer.sources.map((c) => (
                          <li key={c.n}>
                            <button
                              type="button"
                              className="cursor-pointer text-left text-accent hover:underline"
                              onClick={() => void openCited(c)}
                            >
                              [{c.n}] {c.title}
                            </button>{' '}
                            <span className="text-muted">· {c.source}</span>
                          </li>
                        ))}
                      </ol>
                    )}
                  </>
                )
              )}
            </section>
          )}
          {suggestions[0] && !place.q && (
            <div role="status" className="flex flex-col gap-2 border-b border-default bg-accent-soft px-4 py-3 text-sm">
              <p>{words.suggestion(suggestions[0].word, suggestions[0].source, suggestions[0].skipped)}</p>
              <div className="flex gap-2">
                <Button variant="primary" onClick={() => void adopt(suggestions[0])}>
                  {words.makeRule}
                </Button>
                <Button onClick={() => decline(suggestions[0])}>{words.notNow}</Button>
              </div>
            </div>
          )}
          {currentSource?.error && (
            <div className="border-b border-default bg-warning-soft px-4 py-2 text-sm text-danger">
              {words.sourceError}: {currentSource.error}{' '}
              <Button
                variant="link"
                onClick={() =>
                  api.refreshSource(currentSource.id).then(
                    (r) => setSources(r.sources),
                    () => {},
                  )
                }
              >
                {words.refresh}
              </Button>
            </div>
          )}
          <Problem>{problem}</Problem>
          <ul ref={listRef} className="flex-1 overflow-y-auto">
            {items.map((item) => (
              <li key={item.id} data-id={item.id}>
                <button
                  type="button"
                  onClick={() => void show(item)}
                  aria-current={open?.id === item.id}
                  className={`flex w-full cursor-pointer flex-col gap-1 border-b border-default px-4 py-3 text-left hover:bg-hover ${
                    open?.id === item.id ? 'bg-accent-soft' : ''
                  }`}
                >
                  <span className="flex items-center gap-2 text-xs text-muted">
                    <span className="truncate">{item.source}</span>
                    <span aria-hidden>·</span>
                    <time dateTime={item.published}>{when(item.published, lang)}</time>
                    {item.saved && <span className="ml-auto text-accent">{words.unsave}</span>}
                  </span>
                  <span className={`leading-snug ${item.read ? 'text-muted' : 'font-semibold'}`}>{item.title}</span>
                  {item.labels.length > 0 && (
                    <span className="flex flex-wrap gap-1">
                      {item.labels.map((l) => (
                        <span key={l} className="rounded-md border border-default px-1.5 text-xs text-muted">
                          {l}
                        </span>
                      ))}
                    </span>
                  )}
                  {item.summary && item.summary !== item.title && (
                    <span className="line-clamp-2 text-sm text-muted">{item.summary}</span>
                  )}
                </button>
              </li>
            ))}
          </ul>
          {loaded && items.length === 0 && !answer && !asking && (
            <Empty
              title={
                sources.length === 0
                  ? words.noSources
                  : place.q
                    ? words.noResults
                    : place.show === 'saved'
                      ? words.nothingSaved
                      : words.nothingUnread
              }
              body={
                sources.length === 0
                  ? words.noSourcesBody
                  : place.q
                    ? words.noResultsBody
                    : place.show === 'saved'
                      ? words.nothingSavedBody
                      : words.nothingUnreadBody
              }
            >
              {sources.length === 0 && (
                <Button variant="primary" onClick={() => setAdding(true)}>
                  {words.addSource}
                </Button>
              )}
            </Empty>
          )}
          <footer className="flex items-center gap-2 border-t border-default px-4 py-2 text-sm">
            {next && <Button onClick={() => void more()}>{words.more}</Button>}
            {place.show === 'unread' && !place.label && !place.q && items.length > 0 && (
              <Button className="ml-auto" onClick={() => void markAll()}>
                {words.markAllRead}
              </Button>
            )}
          </footer>
        </section>

        <article className={`min-w-0 flex-1 lg:min-h-0 ${open ? 'block' : 'hidden lg:block'}`}>
          {open ? (
            <Article
              words={words}
              item={open}
              lang={lang}
              labels={labels.map((l) => l.label)}
              ai={aiReady}
              onAbout={(e) => setPlace({ show: 'all', entity: e })}
              onOpen={(it) => void show(it)}
              onBack={() => setOpen(null)}
              onPatch={patch}
              onLabel={setLabel}
            />
          ) : (
            <p className="hidden p-10 text-sm text-muted lg:block">{words.keys}</p>
          )}
        </article>
      </div>
      {adding && (
        <AddSource
          words={words}
          folders={folders.map(([f]) => f).filter(Boolean)}
          onClose={() => setAdding(false)}
          onAdded={(s) => {
            setAdding(false)
            void loadSources()
            setPlace({ show: 'unread', source: s.id })
          }}
        />
      )}
      {settings && (
        <Settings
          words={words}
          me={me}
          demo={demo}
          sources={sources}
          ai={aiReady}
          onClose={() => {
            setSettings(false)
            loadAI()
            void loadSources()
            void load(place)
          }}
          onOut={onOut}
        />
      )}
    </div>
  )
}

function NavItem({
  active,
  className = '',
  children,
  onClick,
}: {
  active: boolean
  className?: string
  children: React.ReactNode
  onClick: () => void
}) {
  return (
    <button
      type="button"
      aria-current={active}
      onClick={onClick}
      className={`flex w-full cursor-pointer items-center justify-between gap-2 rounded-control px-2 py-1.5 text-left hover:bg-hover ${
        active ? 'bg-accent-soft font-medium' : ''
      } ${className}`}
    >
      {children}
    </button>
  )
}

function Count({ n }: { n: number }) {
  return n > 0 ? <span className="text-xs text-muted tabular-nums">{n}</span> : null
}

function Empty({ title, body, children }: { title: string; body: string; children?: React.ReactNode }) {
  return (
    <div className="flex flex-col items-start gap-2 px-6 py-10">
      <h2 className="font-semibold">{title}</h2>
      <p className="max-w-[40ch] text-muted">{body}</p>
      {children}
    </div>
  )
}

function Article({
  words,
  item,
  lang,
  labels,
  ai,
  onAbout,
  onOpen,
  onBack,
  onPatch,
  onLabel,
}: {
  words: Words
  item: Item
  lang: string
  labels: string[]
  ai: boolean
  onAbout: (e: Entity) => void
  onOpen: (it: Item) => void
  onBack: () => void
  onPatch: (id: number, s: Partial<Pick<Item, 'read' | 'saved'>>) => void
  onLabel: (id: number, label: string, on: boolean) => void
}) {
  const top = useRef<HTMLDivElement>(null)
  const [label, setLabel] = useState('')
  const [summary, setSummary] = useState<{ id: number; text: string } | null>(null)
  const [summing, setSumming] = useState(false)
  const [failed, setFailed] = useState('')
  async function summarise() {
    setSumming(true)
    setFailed('')
    try {
      setSummary({ id: item.id, text: (await api.summary(item.id, lang)).summary })
    } catch (e) {
      setFailed(e instanceof Refusal && e.message ? e.message : words.offline)
    } finally {
      setSumming(false)
    }
  }
  function addLabel(e: FormEvent) {
    e.preventDefault()
    const l = label.trim()
    if (l) onLabel(item.id, l, true)
    setLabel('')
  }
  const [similar, setSimilar] = useState<{ id: number; items: Item[] }>({ id: 0, items: [] })
  useEffect(() => {
    top.current?.scrollTo({ top: 0 })
    api.similar(item.id).then(
      (r) => setSimilar({ id: item.id, items: r.items }),
      () => {},
    )
  }, [item.id])
  const audio = item.enclosureUrl && item.enclosureType?.startsWith('audio/')
  return (
    <div ref={top} className="h-full overflow-y-auto">
      <div className="sticky top-0 flex items-center gap-2 border-b border-default bg-canvas/95 px-4 py-2 backdrop-blur">
        <Button variant="link" className="lg:hidden" onClick={onBack}>
          ← {words.back}
        </Button>
        <div className="ml-auto flex gap-2">
          {ai && (
            <Button disabled={summing} aria-pressed={summary?.id === item.id} onClick={() => void summarise()}>
              {summing ? words.summarising : words.summarise}
            </Button>
          )}
          <Button onClick={() => onPatch(item.id, { read: !item.read })}>
            {item.read ? words.markUnread : words.markRead}
          </Button>
          <Button aria-pressed={item.saved} onClick={() => onPatch(item.id, { saved: !item.saved })}>
            {item.saved ? words.unsave : words.save}
          </Button>
        </div>
      </div>
      <div className="mx-auto max-w-[42rem] px-5 py-8">
        <p className="text-sm text-muted">
          {item.source}
          {item.author ? ` · ${item.author}` : ''} ·{' '}
          <time dateTime={item.published}>
            {new Date(item.published).toLocaleDateString(lang, { day: 'numeric', month: 'long', year: 'numeric' })}
          </time>
          {item.minutes ? ` · ${words.minutes(item.minutes)}` : ''}
        </p>
        <h1 className="mt-2 font-serif text-3xl leading-tight">{item.title}</h1>
        {item.entities && item.entities.length > 0 && (
          <ul aria-label={words.about} className="mt-3 flex flex-wrap gap-1.5 text-sm">
            {item.entities.map((e) => (
              <li key={e.id}>
                <button
                  type="button"
                  title={words[e.kind]}
                  onClick={() => onAbout(e)}
                  className="cursor-pointer rounded-md border border-default px-2 py-0.5 text-muted hover:bg-hover hover:text-strong"
                >
                  {e.kind === 'topic' ? `#${e.name}` : e.name}
                </button>
              </li>
            ))}
          </ul>
        )}
        <form className="mt-3 flex flex-wrap items-center gap-1.5 text-sm" onSubmit={addLabel}>
          {item.labels.map((l) => (
            <button
              key={l}
              type="button"
              aria-label={words.removeLabel(l)}
              onClick={() => onLabel(item.id, l, false)}
              className="cursor-pointer rounded-md bg-sunken px-2 py-0.5 hover:bg-hover"
            >
              {l} <span aria-hidden>×</span>
            </button>
          ))}
          <input
            value={label}
            onChange={(e) => setLabel(e.target.value)}
            placeholder={`+ ${words.addLabel}`}
            aria-label={words.newLabel}
            list="labels"
            maxLength={40}
            className="w-28 rounded-md bg-transparent px-2 py-0.5 outline-none placeholder:text-muted focus:bg-sunken"
          />
          <datalist id="labels">
            {labels.map((l) => (
              <option key={l} value={l} />
            ))}
          </datalist>
        </form>
        <Problem>{failed}</Problem>
        {summary?.id === item.id && (
          <section
            aria-label={words.summarise}
            className="mt-5 rounded-card bg-accent-soft px-4 py-3 text-[15px] whitespace-pre-line"
          >
            {summary.text}
          </section>
        )}
        {audio && (
          <audio controls preload="none" className="mt-6 w-full" src={item.enclosureUrl}>
            {words.listen}
          </audio>
        )}
        {/* Sanitised by the server (internal/content); the content policy blocks any script besides. */}
        <div className="article mt-6" dangerouslySetInnerHTML={{ __html: item.content ?? `<p>${item.summary}</p>` }} />
        <p className="mt-10">
          <a href={item.url} target="_blank" rel="noopener noreferrer" className="text-accent underline">
            {words.openOriginal} ↗
          </a>
        </p>
        {similar.id === item.id && similar.items.length > 0 && (
          <section aria-labelledby="similar" className="mt-10 border-t border-default pt-4">
            <h2 id="similar" className="text-sm font-semibold text-muted">
              {words.similar}
            </h2>
            <ul className="mt-2 flex flex-col">
              {similar.items.map((it) => (
                <li key={it.id}>
                  <button
                    type="button"
                    onClick={() => onOpen(it)}
                    className="-mx-2 flex w-full cursor-pointer flex-col rounded-control px-2 py-2 text-left hover:bg-hover"
                  >
                    <span className={it.read ? 'text-muted' : 'font-medium'}>{it.title}</span>
                    <span className="text-sm text-muted">{it.source}</span>
                  </button>
                </li>
              ))}
            </ul>
          </section>
        )}
      </div>
    </div>
  )
}

function AddSource({
  words,
  folders,
  onClose,
  onAdded,
}: {
  words: Words
  folders: string[]
  onClose: () => void
  onAdded: (s: Source) => void
}) {
  const [url, setUrl] = useState('')
  const [folder, setFolder] = useState('')
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')
  async function submit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setProblem('')
    try {
      onAdded((await api.addSource(url, folder)).source)
    } catch (err) {
      setProblem(err instanceof Refusal && err.message ? err.message : words.offline)
    } finally {
      setBusy(false)
    }
  }
  return (
    <Dialog title={words.addSource} onClose={onClose} words={words}>
      <p className="text-muted">{words.addSourceBody}</p>
      <form className="flex flex-col gap-4" onSubmit={submit}>
        <Field
          label={words.address}
          value={url}
          onChange={(e) => setUrl(e.target.value)}
          placeholder="https://go.dev/blog"
          inputMode="url"
          autoFocus
          required
        />
        <Field
          label={words.folder}
          hint={words.folderHint}
          value={folder}
          onChange={(e) => setFolder(e.target.value)}
          list="folders"
        />
        <datalist id="folders">
          {folders.map((f) => (
            <option key={f} value={f} />
          ))}
        </datalist>
        <Problem>{problem}</Problem>
        <div className="flex justify-end gap-2">
          <Button onClick={onClose}>{words.cancel}</Button>
          <Button variant="primary" type="submit" disabled={busy}>
            {busy ? words.adding : words.add}
          </Button>
        </div>
      </form>
    </Dialog>
  )
}

export function Dialog({
  title,
  words,
  onClose,
  children,
}: {
  title: string
  words: Words
  onClose: () => void
  children: React.ReactNode
}) {
  const ref = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    const d = ref.current
    if (d && !d.open) d.showModal?.()
  }, [])
  return (
    <dialog
      ref={ref}
      onClose={onClose}
      aria-label={title}
      className="m-auto w-[min(32rem,calc(100vw-2rem))] rounded-card border border-default bg-surface p-0 text-default backdrop:bg-scrim"
    >
      <div className="flex flex-col gap-4 p-6">
        <div className="flex items-center justify-between">
          <h2 className="text-lg font-semibold">{title}</h2>
          <Button variant="link" onClick={onClose}>
            {words.close}
          </Button>
        </div>
        {children}
      </div>
    </dialog>
  )
}

/** An answer with its [n] citations as buttons that open the article. */
function Answer({ text, sources, onOpen }: { text: string; sources: Cited[]; onOpen: (c: Cited) => void }) {
  const parts = text.split(/(\[\d{1,2}\])/)
  return (
    <p className="whitespace-pre-line">
      {parts.map((part, i) => {
        const n = /^\[(\d{1,2})\]$/.exec(part)?.[1]
        const c = n ? sources.find((x) => x.n === Number(n)) : undefined
        return c ? (
          <button
            key={i}
            type="button"
            title={c.title}
            className="cursor-pointer text-accent hover:underline"
            onClick={() => onOpen(c)}
          >
            {part}
          </button>
        ) : (
          <span key={i}>{part}</span>
        )
      })}
    </p>
  )
}
