import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { flushSync } from 'react-dom'
import {
  api,
  Refusal,
  type Cited,
  type EntityCount,
  type Item,
  type Kept,
  type Mark,
  type LabelCount,
  type Person,
  type Source,
  type PickProposal,
  type Suggestion,
  type Today,
  type Watcher,
  type OTDItem,
} from './api'
import type { Words } from './i18n/words'
import { AnswerPanel } from './reader/AnswerPanel'
import { ArticleView } from './reader/ArticleView'
import { Drawer } from './reader/Drawer'
import { ItemRow } from './reader/ItemRow'
import { ListHeader } from './reader/ListHeader'
import { Pills } from './reader/Pills'
import { plain, type Place } from './reader/place'
import { Sidebar } from './reader/Sidebar'
import { ShareSheet, sharedFrom, type Shared } from './reader/ShareSheet'
import { TabBar, tabBarRoom, type Tab } from './reader/TabBar'
import { WatcherDialog } from './reader/WatcherDialog'
import { Memory } from './memory/Memory'
import { Five } from './reader/Five'
import { AddSource } from './sources/AddSource'
import { SourcesPage } from './sources/SourcesPage'
import type { StatsGoal } from './stats/StatsView'
import { StatsPage } from './stats/StatsPage'
import { go } from './settings/route'
import { Button, Problem } from './ui'

type Page = '/sources' | '/statistics'

function pageAt(): Page | null {
  return location.pathname === '/sources' || location.pathname === '/statistics' ? location.pathname : null
}

/** The reader: OpenTodo's sidebar (design A), then the list as "Quiete" (search and, on a phone, pills on the canvas),
 * then the article on a quiet page in large type. On a phone the sidebar is a drawer that the logo opens. */
export function Reader({
  words,
  me,
  version,
  demo,
  onOut,
}: {
  words: Words
  me: Person
  version?: string
  demo: boolean
  onOut: () => void
}) {
  const lang = document.documentElement.lang || 'en'
  const [sources, setSources] = useState<Source[]>([])
  // /?source=ID opens the reader on one source, all of its articles: Settings › Sources links there.
  const [place, setPlaceOnly] = useState<Place>(() => {
    const source = new URLSearchParams(location.search).get('source')
    return source ? { show: 'all', source } : { show: 'unread' }
  })
  const [items, setItems] = useState<Item[]>([])
  const [next, setNext] = useState<string | undefined>()
  // Five at a time (the maintainer chose C): the articles in view, and whether the person said enough for today.
  const [batch, setBatch] = useState<number[]>([])
  // The five of today, chosen for the person, which come first in the plain list to read.
  const [today, setToday] = useState<Today | null>(null)
  // What the corrections of the five suggest, one at a time.
  const [proposals, setProposals] = useState<PickProposal[]>([])
  const [enough, setEnough] = useState(() => localStorage.getItem(enoughKey) === dayKey())
  const [open, setOpen] = useState<Item | null>(null)
  // Whether the open article is in the person's OpenTodo.
  const [otd, setOtd] = useState<{ id: number; view: OTDItem } | null>(null)
  // What the person already kept close to the open article.
  const [known, setKnown] = useState<{ id: number; kept: Kept[] } | null>(null)
  // The memory, in place of the list and the article; open is a kept thing to show first.
  const [memory, setMemory] = useState<{ open?: number; about?: string } | null>(null)
  // A page shared to Read from the phone's share menu, until the person chooses what to do with it.
  const [shared, setShared] = useState<Shared | null>(() => sharedFrom(location.pathname, location.search))
  useEffect(() => {
    if (location.pathname === '/share') history.replaceState(null, '', '/')
  }, [])
  // A page in place of the list and the article: the sources at /sources, the statistics at /statistics.
  const [page, setPageOnly] = useState(pageAt)
  const sourcesPage = page === '/sources'
  const statsPage = page === '/statistics'
  // Which sources to show first, when something led to them.
  const [careGroup, setCareGroup] = useState<'never' | 'quiet' | 'broken' | undefined>()
  function setPage(to: Page | null) {
    setPageOnly(to)
    if (to && location.pathname !== to) history.pushState(null, '', to)
    if (!to && pageAt()) history.replaceState(null, '', '/')
  }
  useEffect(() => {
    const back = () => setPageOnly(pageAt())
    addEventListener('popstate', back)
    return () => removeEventListener('popstate', back)
  }, [])
  // The highlights of the open article, when it is kept.
  const [marks, setMarks] = useState<{ id: number; marks: Mark[] }>({ id: 0, marks: [] })
  // The row open in place, to decide before reading; and the last decision, which can be undone for a while.
  const [peek, setPeek] = useState<number | null>(null)
  const [leaving, setLeaving] = useState<Record<number, 'left' | 'right'>>({})
  const [undo, setUndo] = useState<{ text: string; run: () => void } | null>(null)
  const [menu, setMenu] = useState(false)
  // On a phone the search shows once the tab bar's round button asks for it.
  const [searching, setSearching] = useState(false)
  // Adding a source; a string is an address to look at at once (a shared page).
  const [adding, setAdding] = useState<boolean | string>(false)
  const [loaded, setLoaded] = useState(false)
  // Without a network the service worker answers with the copy on the device: the person is told so.
  const [online, setOnline] = useState(() => navigator.onLine)
  useEffect(() => {
    const on = () => setOnline(navigator.onLine)
    addEventListener('online', on)
    addEventListener('offline', on)
    return () => {
      removeEventListener('online', on)
      removeEventListener('offline', on)
    }
  }, [])
  const [problem, setProblem] = useState('')
  const [labels, setLabels] = useState<LabelCount[]>([])
  const [talked, setTalked] = useState<EntityCount[]>([])
  const [watchers, setWatchers] = useState<Watcher[]>([])
  // The watcher dialog: a new watcher, or the one to change.
  const [editing, setEditing] = useState<{ watcher?: Watcher } | null>(null)
  const [suggestions, setSuggestions] = useState<Suggestion[]>([])
  const [typed, setTyped] = useState('')
  const [aiReady, setAIReady] = useState(false)
  const [answer, setAnswer] = useState<{ question: string; text: string; sources: Cited[] } | null>(null)
  const [asking, setAsking] = useState(false)
  const [summary, setSummary] = useState<{ id: number; text: string } | null>(null)
  const [summing, setSumming] = useState(false)
  const [articleProblem, setArticleProblem] = useState('')
  const [similar, setSimilar] = useState<{ id: number; items: Item[] }>({ id: 0, items: [] })
  const listRef = useRef<HTMLUListElement>(null)
  const paced = place.show === 'unread' && !place.q && !place.watcher && !place.label && !place.entity
  const shown = paced ? items.filter((i) => batch.includes(i.id)) : items
  const searchRef = useRef<HTMLInputElement>(null)
  const pageRef = useRef<HTMLDivElement>(null)

  const loadSources = useCallback(async () => {
    try {
      const [s, l, g, e, w] = await Promise.all([
        api.sources(),
        api.labels(),
        api.suggestions(),
        api.entities(),
        api.watchers(),
      ])
      setSources(s.sources)
      setWatchers(w.watchers)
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
        const chosen = plain(p) && p.show === 'unread' && !p.q
        const [r, t] = await Promise.all([api.items(p), chosen ? api.today().catch(() => null) : null])
        setToday(t)
        if (t)
          api.pickProposals().then(
            (x) => setProposals(x?.proposals ?? []),
            () => {},
          )
        const picks = t?.picks ?? []
        // The five are on the device whole, to read them offline: the service worker keeps each answer.
        if (navigator.serviceWorker?.controller) for (const x of picks) api.item(x.id).catch(() => {})
        const first = picks.map((x) => x.id)
        setItems([...picks, ...r.items.filter((i) => !first.includes(i.id))])
        setNext(r.next)
        setBatch(first.length ? first : r.items.slice(0, pace).map((i) => i.id))
        setProblem('')
        // Looking at a watcher: what it found is no longer new.
        const w = p.watcher
        if (w?.new) {
          await api.seeWatcher(w.id)
          setWatchers((list) => list.map((x) => (x.id === w.id ? { ...x, new: 0 } : x)))
        }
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

  // /?item=ID opens that article: the links Read puts in OpenTodo's tasks lead here.
  useEffect(() => {
    const id = Number(new URLSearchParams(location.search).get('item'))
    if (!id) return
    history.replaceState(null, '', location.pathname)
    api.item(id).then(
      (r) => void show(r.item),
      () => setProblem(words.offline),
    )
    // Once, when the reader opens.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const loadAI = useCallback(() => {
    api.ai().then(
      (c) => setAIReady(c.ready),
      () => setAIReady(false),
    )
  }, [])
  useEffect(loadAI, [loadAI])

  // An open article: back to its top, and its similar articles.
  const openID = open?.id
  useEffect(() => {
    if (!openID) return
    pageRef.current?.scrollTo({ top: 0 })
    api.similar(openID).then(
      (r) => setSimilar({ id: openID, items: r.items }),
      () => {},
    )
  }, [openID])

  async function ask() {
    const question = typed.trim()
    if (!question || asking || !aiReady) return
    setAsking(true)
    setProblem('')
    try {
      const r = await api.ask(question, lang)
      setAnswer({ question, text: r.answer, sources: r.sources })
    } catch (err) {
      setProblem(err instanceof Refusal && err.message ? err.message : words.offline)
    } finally {
      setAsking(false)
    }
  }

  async function summarise() {
    if (!open) return
    if (summary?.id === open.id) return setSummary(null)
    const id = open.id
    setSumming(true)
    setArticleProblem('')
    try {
      setSummary({ id, text: (await api.summary(id, lang)).summary })
    } catch (err) {
      setArticleProblem(err instanceof Refusal && err.message ? err.message : words.offline)
    } finally {
      setSumming(false)
    }
  }

  /** Opens an article by its id: one cited by an answer, or one that follows up something kept. */
  async function openById(id: number) {
    try {
      void show((await api.item(id)).item)
    } catch {
      setProblem(words.offline)
    }
  }

  function setPlace(p: Place) {
    setMemory(null)
    setPage(null)
    setPlaceOnly(p)
    setOpen(null)
    setMenu(false)
    setSearching(false)
    if (!p.q) setTyped('')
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

  // A watcher is born from a search: it keeps the words searched.
  async function watch() {
    try {
      const { watcher } = await api.addWatcher({ name: '', words: typed.trim() })
      setWatchers((list) => [...list, watcher])
      setPlace({ show: 'all', watcher })
    } catch (err) {
      setProblem(err instanceof Refusal && err.message ? err.message : words.offline)
    }
  }

  function watcherSaved(w: Watcher) {
    setEditing(null)
    setWatchers((list) => (list.some((x) => x.id === w.id) ? list.map((x) => (x.id === w.id ? w : x)) : [...list, w]))
    setPlace({ show: 'all', watcher: w })
  }

  function watcherRemoved(id: string) {
    setEditing(null)
    setWatchers((list) => list.filter((x) => x.id !== id))
    setPlace({ show: 'unread' })
  }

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

  const folders = useMemo(() => [...new Set(sources.map((s) => s.folder))].filter(Boolean), [sources])

  function patch(id: number, state: Partial<Pick<Item, 'read' | 'saved'>>) {
    setItems((list) => list.map((i) => (i.id === id ? { ...i, ...state } : i)))
    setOpen((o) => (o && o.id === id ? { ...o, ...state } : o))
    const item = items.find((i) => i.id === id) ?? (open?.id === id ? open : undefined)
    if (state.read !== undefined && item && item.read !== state.read) {
      setSources((list) =>
        list.map((s) => (s.id === item.sourceId ? { ...s, unread: s.unread + (state.read ? -1 : 1) } : s)),
      )
    }
    api.setItem(id, state).catch(() => setProblem(words.offline))
  }

  /** A decision takes the article out of the list it no longer belongs to, and can be undone for a while. */
  function decided(item: Item, text: string, change: Partial<Item>, back: () => void) {
    const leaves = (place.show === 'unread' && (change.read || change.later)) || (place.show === 'later' && change.read)
    const at = items.findIndex((i) => i.id === item.id)
    const after = shown[shown.findIndex((i) => i.id === item.id) + 1]
    if (leaves) {
      // It folds away toward its side, then leaves the list.
      setLeaving((l) => ({ ...l, [item.id]: change.read ? 'left' : 'right' }))
      setTimeout(() => {
        setItems((list) => list.filter((i) => i.id !== item.id))
        setLeaving(({ [item.id]: _, ...rest }) => rest)
      }, 260)
    } else setItems((list) => list.map((i) => (i.id === item.id ? { ...i, ...change } : i)))
    if (peek === item.id) setPeek(leaves && after ? after.id : peek)
    setUndo({
      text,
      run: () => {
        back()
        if (leaves)
          setItems((list) =>
            list.some((i) => i.id === item.id) ? list : [...list.slice(0, at), item, ...list.slice(at)],
          )
        else setItems((list) => list.map((i) => (i.id === item.id ? item : i)))
        setLeaving(({ [item.id]: _, ...rest }) => rest)
        setUndo(null)
      },
    })
  }

  function later(item: Item, until: string) {
    const text =
      until === 'someday'
        ? words.laterSomeday
        : words.laterUntil(
            new Date(until).toLocaleString(lang, { weekday: 'long', hour: '2-digit', minute: '2-digit' }),
          )
    decided(item, text, { later: until }, () =>
      api.setItem(item.id, { later: item.later ?? '' }).catch(() => setProblem(words.offline)),
    )
    api.setItem(item.id, { later: until }).catch(() => setProblem(words.offline))
  }

  function skip(item: Item) {
    if (item.read) return
    decided(item, words.skipped, { read: true }, () => patch(item.id, { read: false }))
    patch(item.id, { read: true })
  }

  useEffect(() => {
    if (!undo) return
    const t = setTimeout(() => setUndo(null), 6000)
    return () => clearTimeout(t)
  }, [undo])

  async function loadMarks(itemId: number, keptId: number) {
    const { kept } = await api.kept(keptId)
    setMarks({ id: itemId, marks: kept.marks })
  }

  /** Keeps an article, and says so in the list and the page; gives the kept id. */
  async function keep(item: Item): Promise<number> {
    if (item.kept) return item.kept
    const { kept } = await api.keep(item.id)
    const set = (i: Item) => (i.id === item.id ? { ...i, kept: kept.id } : i)
    setItems((list) => list.map(set))
    setOpen((o) => (o ? set(o) : o))
    return kept.id
  }

  /** Highlights words of the open article, keeping it first. */
  async function markOpen(quote: string, at: number, note: string) {
    if (!open) return
    try {
      const id = await keep(open)
      await api.mark(id, { quote, at, note })
      await loadMarks(open.id, id)
    } catch (e) {
      setArticleProblem(e instanceof Refusal && e.message ? e.message : words.offline)
    }
  }

  async function changeMarks(work: () => Promise<unknown>) {
    if (!open?.kept) return
    try {
      await work()
      await loadMarks(open.id, open.kept)
    } catch {
      setArticleProblem(words.offline)
    }
  }

  async function show(item: Item) {
    setPeek(null)
    setOpen(item)
    // An open article is a step in the history, so Back (a phone's gesture, the Android app's) closes it.
    if (history.state?.article) history.replaceState({ article: item.id }, '')
    else history.pushState({ article: item.id }, '')
    api.otdItem(item.id).then(
      (view) => setOtd({ id: item.id, view }),
      () => setOtd(null),
    )
    api.known(item.id).then(
      (r) => setKnown({ id: item.id, kept: r.known }),
      () => setKnown(null),
    )
    window.scrollTo({ top: 0 }) // on a phone the article replaces the list
    if (!item.read) patch(item.id, { read: true })
    try {
      const full = (await api.item(item.id)).item
      setOpen((o) => (o && o.id === item.id ? { ...full, read: true } : o))
      if (full.kept) await loadMarks(full.id, full.kept)
    } catch {
      setProblem(words.offline)
    }
  }

  /** The next five: those not in view now, fetching more when the list has fewer. */
  async function nextFive() {
    let list = items
    let cursor = next
    const fresh = (l: Item[]) => l.filter((i) => !batch.includes(i.id) && !i.read)
    while (fresh(list).length < pace && cursor) {
      const r = await api.items({ ...place, before: cursor })
      list = [...list, ...r.items]
      cursor = r.next
    }
    setItems(list)
    setNext(cursor)
    if (fresh(list).length === 0) return
    setBatch(
      fresh(list)
        .slice(0, pace)
        .map((i) => i.id),
    )
    setPeek(null)
    listRef.current?.scrollTo?.({ top: 0 })
    window.scrollTo({ top: 0 })
  }

  /** Shows a new choice of today first, in place of the old one. */
  function showToday(t: Today) {
    setToday(t)
    const first = t.picks.map((x) => x.id)
    setItems((list) => [...t.picks, ...list.filter((i) => !first.includes(i.id) && !batch.includes(i.id))])
    setBatch(first)
  }

  /** More or less like this: a "less" gives its place to the next; what they say may make a proposal. */
  async function correct(item: Item, more: boolean) {
    const mark = (said?: boolean) => setItems((list) => list.map((i) => (i.id === item.id ? { ...i, said } : i)))
    if (item.said === more) {
      // Pressed again: taken back.
      mark(undefined)
      api.uncorrect(item.id).catch(() => setProblem(words.offline))
      return
    }
    try {
      const t = await api.correct(item.id, more)
      if (more) {
        setToday(t)
        mark(true)
      } else {
        setLeaving((l) => ({ ...l, [item.id]: 'left' }))
        setTimeout(() => {
          setLeaving(({ [item.id]: _, ...rest }) => rest)
          showToday(t)
        }, 260)
        setUndo({ text: words.replaced, run: () => void api.uncorrect(item.id).then(() => load(place)) })
      }
      setProposals((await api.pickProposals())?.proposals ?? [])
    } catch {
      setProblem(words.offline)
    }
  }

  async function answerProposal(p: PickProposal, accept: boolean) {
    setProposals((list) => list.filter((x) => x.key !== p.key))
    try {
      await api.answerPickProposal(p.key, accept)
      if (accept && p.kind === 'rule') await Promise.all([load(place), loadSources()])
    } catch {
      setProblem(words.offline)
    }
  }

  /** Asks for a new choice of today, and shows it first. */
  async function chooseAgain() {
    try {
      showToday(await api.today(true))
      setPeek(null)
    } catch {
      setProblem(words.offline)
    }
  }

  function stop(yes: boolean) {
    if (yes) localStorage.setItem(enoughKey, dayKey())
    else localStorage.removeItem(enoughKey)
    setEnough(yes)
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
      const busy = adding || menu
      if (e.key === '/' && !(e.target instanceof HTMLInputElement) && !busy) {
        e.preventDefault()
        searchRef.current?.focus()
        return
      }
      if (e.target instanceof HTMLInputElement || e.metaKey || e.ctrlKey || e.altKey || busy) return
      if (!open) {
        // Deciding in the list: j and k move between rows, Enter reads one, d puts it off, x skips it.
        const at = shown.findIndex((i) => i.id === peek)
        const it = shown[at]
        if (e.key === 'j' && at < shown.length - 1) setPeek(shown[at + 1].id)
        else if (e.key === 'j' && at === -1 && shown[0]) setPeek(shown[0].id)
        else if (e.key === 'k' && at > 0) setPeek(shown[at - 1].id)
        else if (e.key === 'Enter' && it && !(e.target instanceof HTMLButtonElement)) void show(it)
        else if (e.key === 'd' && it) later(it, 'someday')
        else if (e.key === 'x' && it) skip(it)
        else if (e.key === 'Escape' && it) setPeek(null)
        else return
        e.preventDefault()
        return
      }
      const at = shown.findIndex((i) => i.id === open.id)
      if (e.key === 'j' && at < shown.length - 1) void show(shown[at + 1])
      else if (e.key === 'k' && at > 0) void show(shown[at - 1])
      else if (e.key === 'm' && open) patch(open.id, { read: !open.read })
      else if (e.key === 's' && open) patch(open.id, { saved: !open.saved })
      else if (e.key === 'v' && open) window.open(open.url, '_blank', 'noopener,noreferrer')
      else if (e.key === 'Escape' && open) closeArticle()
      else return
      e.preventDefault()
    }
    addEventListener('keydown', onKey)
    return () => removeEventListener('keydown', onKey)
  })

  useEffect(() => {
    const id = open?.id ?? peek
    if (id) listRef.current?.querySelector(`[data-id="${id}"]`)?.scrollIntoView?.({ block: 'nearest' })
  }, [open, peek])

  const currentSource = place.source ? sources.find((s) => s.id === place.source) : undefined
  const title =
    currentSource?.name ??
    place.folder ??
    place.label ??
    place.entity?.name ??
    place.watcher?.name ??
    (place.show === 'saved'
      ? words.saved
      : place.show === 'all'
        ? words.everything
        : place.show === 'later'
          ? words.later
          : words.unread)
  const count = currentSource
    ? currentSource.unread
    : place.folder
      ? sources.filter((s) => s.folder === place.folder).reduce((n, s) => n + s.unread, 0)
      : plain(place) && place.show === 'unread'
        ? sources.reduce((n, s) => n + s.unread, 0)
        : 0
  // Unread beyond those in view: what "the rest stays here" counts.
  const rest = paced ? Math.max(0, count - shown.filter((i) => !i.read).length) : 0
  // "Done, or keep going?" comes once the five are gone through: each read, put off or skipped.
  const through = shown.every((i) => i.read || !!i.later)
  const resting = paced && enough && items.length > 0
  // The five of today, while the five in view are today's: shown as their own small edition.
  const fiveView =
    paced && !resting && !!today && today.picks.length > 0 && batch.join() === today.picks.map((x) => x.id).join()
  const canMarkAll = place.show === 'unread' && !place.label && !place.entity && !place.q && items.length > 0

  /** Closes the article, through the history when opening it made a step there. */
  function closeArticle() {
    if (history.state?.article) history.back()
    else setOpen(null)
  }
  useEffect(() => {
    const back = () => {
      if (!history.state?.article) setOpen(null)
    }
    addEventListener('popstate', back)
    return () => removeEventListener('popstate', back)
  }, [])

  // Next after the open article: the next of those in view (the five first) not yet read nor put off, then any.
  function nextAfter(it: Item): Item | undefined {
    const left = (i: Item) => i.id !== it.id && !i.read && !i.later
    const at = shown.findIndex((i) => i.id === it.id)
    return shown.slice(at + 1).find(left) ?? shown.find(left) ?? items.find(left)
  }
  // The tab bar's current place: Today is the plain list to read, Everything the plain list of all, later or saved.
  const tab: Tab | null = statsPage
    ? null
    : sourcesPage
      ? 'sources'
      : memory
        ? 'memory'
        : !plain(place) || place.q
          ? null
          : place.show === 'unread'
            ? 'today'
            : 'all'
  function openMemory() {
    setMenu(false)
    setOpen(null)
    setPage(null)
    setMemory({})
  }
  function openPage(to: Page, group?: 'never' | 'quiet' | 'broken') {
    setMenu(false)
    setOpen(null)
    setMemory(null)
    setCareGroup(group)
    setPage(to)
  }
  function goFromStats(g: StatsGoal) {
    if (g.to === 'sources') openPage('/sources', g.care)
    else if (g.to === 'settings') go({ view: 'settings', section: g.section })
    else {
      setPage(null)
      setMemory({ about: g.about })
    }
    window.scrollTo({ top: 0 })
  }
  function goTab(t: Tab) {
    if (t === 'memory') openMemory()
    else if (t === 'sources') openPage('/sources')
    else setPlace({ show: t === 'today' ? 'unread' : 'all' })
    window.scrollTo({ top: 0 })
  }
  // The round button: the search at the top of the list, with the keyboard on it (synchronously, so a phone opens it).
  function askOrSearch() {
    flushSync(() => {
      if (memory || page) setPlace({ show: 'unread' })
      setSearching(true)
    })
    window.scrollTo({ top: 0 })
    searchRef.current?.focus()
  }

  const sidebar = (onClose?: () => void) => (
    <Sidebar
      words={words}
      me={me}
      version={version}
      place={place}
      sources={sources}
      labels={labels}
      talked={talked}
      watchers={watchers}
      memory={memory !== null}
      sourcesPage={sourcesPage}
      onPlace={setPlace}
      onMemory={openMemory}
      statsPage={statsPage}
      onSourcesPage={() => openPage('/sources')}
      onStatsPage={() => openPage('/statistics')}
      onNewWatcher={() => {
        setMenu(false)
        setEditing({})
      }}
      onSearch={() => {
        setMenu(false)
        searchRef.current?.focus()
      }}
      onAdd={() => {
        setMenu(false)
        setAdding(true)
      }}
      onSettings={(section) => go({ view: 'settings', section })}
      onClose={onClose}
    />
  )

  return (
    <div className={`flex min-h-dvh flex-col bg-canvas lg:h-dvh ${open ? '' : tabBarRoom}`}>
      {!online && (
        <p role="status" className="bg-info-soft px-4 py-1.5 text-center text-meta text-on-info-soft">
          {words.offlineCopy}
        </p>
      )}
      {demo && (
        <p role="status" className="bg-warning-soft px-4 py-1.5 text-center text-meta text-on-warning-soft">
          {words.demo}
        </p>
      )}
      <div className="flex w-full flex-1 lg:min-h-0">
        <aside className="hidden w-60 shrink-0 border-r border-default lg:block lg:min-h-0">{sidebar()}</aside>
        {statsPage ? (
          <StatsPage words={words} lang={lang} demo={demo} onMenu={() => setMenu(true)} onGo={goFromStats} />
        ) : sourcesPage ? (
          <SourcesPage
            group={careGroup}
            words={words}
            demo={demo}
            onMenu={() => setMenu(true)}
            onOpenSource={(id) => setPlace({ show: 'all', source: id })}
            onSettings={() => go({ view: 'settings', section: 'sources' })}
            onChanged={() => void loadSources()}
          />
        ) : memory ? (
          <Memory
            words={words}
            lang={lang}
            open={memory.open}
            about={memory.about}
            onMenu={() => setMenu(true)}
            onOut={onOut}
            onOpenItem={(id) => {
              setMemory(null)
              void openById(id)
            }}
          />
        ) : (
          <>
            <section
              aria-label={title}
              className={`w-full flex-col lg:flex lg:min-h-0 lg:min-w-[26rem] lg:flex-1 lg:border-r lg:border-default ${open ? 'hidden' : 'flex'}`}
            >
              <ListHeader
                words={words}
                title={title}
                count={count}
                of={paced && !resting && items.length > 0 ? shown.length : undefined}
                searchRef={searchRef}
                typed={typed}
                canAsk={aiReady}
                asking={asking}
                onTyped={setTyped}
                onAsk={() => void ask()}
                onMenu={() => setMenu(true)}
                onMarkAll={canMarkAll ? () => void markAll() : undefined}
                onWatch={place.watcher ? undefined : () => void watch()}
                onEdit={
                  place.watcher
                    ? { label: words.editWatcher, run: () => setEditing({ watcher: place.watcher }) }
                    : undefined
                }
                phone={{ title: !fiveView, search: searching || !!typed, pills: tab !== 'today' }}
              >
                <Pills place={place} talked={talked} words={words} onPlace={setPlace} />
              </ListHeader>
              {(asking || answer) && (
                <AnswerPanel
                  words={words}
                  asking={asking}
                  answer={answer}
                  onOpen={(c) => void openById(c.id)}
                  onClose={() => setAnswer(null)}
                />
              )}
              {paced && !resting && proposals[0] && (
                <div
                  role="status"
                  className="mx-2 mb-2 flex flex-col gap-2 rounded-card bg-surface px-4 py-3 text-meta shadow-1"
                >
                  <p className="text-default">
                    {proposals[0].kind === 'rule'
                      ? words.proposeRule(proposals[0].word ?? '', proposals[0].count)
                      : proposals[0].more
                        ? words.proposeMore(proposals[0].source ?? '', proposals[0].count)
                        : words.proposeFewer(proposals[0].source ?? '', proposals[0].count)}
                  </p>
                  <div className="flex gap-2">
                    <Button variant="primary" size="sm" onClick={() => void answerProposal(proposals[0], true)}>
                      {words.yes}
                    </Button>
                    <Button size="sm" onClick={() => void answerProposal(proposals[0], false)}>
                      {words.no}
                    </Button>
                  </div>
                </div>
              )}
              {suggestions[0] && !place.q && !(paced && !resting && proposals[0]) && (
                <div
                  role="status"
                  className="mx-2 mb-2 flex flex-col gap-2 rounded-card bg-surface px-4 py-3 text-meta shadow-1"
                >
                  <p className="text-default">
                    {words.suggestion(suggestions[0].word, suggestions[0].source, suggestions[0].skipped)}
                  </p>
                  <div className="flex gap-2">
                    <Button variant="primary" size="sm" onClick={() => void adopt(suggestions[0])}>
                      {words.makeRule}
                    </Button>
                    <Button size="sm" onClick={() => decline(suggestions[0])}>
                      {words.notNow}
                    </Button>
                  </div>
                </div>
              )}
              {currentSource?.error && (
                <p className="mx-2 mb-2 rounded-card bg-danger-soft px-4 py-2 text-meta text-danger">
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
                </p>
              )}
              <div className="px-4">
                <Problem>{problem}</Problem>
              </div>
              {resting && (
                <Pause words={words} rest={count} enough onGo={() => stop(false)} onStop={() => stop(true)} />
              )}
              {fiveView && today ? (
                <div className="flex-1 overflow-y-auto">
                  <Five
                    words={words}
                    lang={lang}
                    today={today}
                    items={items}
                    rest={rest}
                    active={open?.id}
                    onOpen={(it) => void show(it)}
                    onLater={(it) => later(it, 'someday')}
                    onSkip={skip}
                    onCorrect={(it, more) => void correct(it, more)}
                    onAgain={() => void chooseAgain()}
                    onHow={() => go({ view: 'settings', section: 'today' })}
                    onMore={() => void nextFive()}
                    onStop={() => stop(true)}
                    onMenu={() => setMenu(true)}
                  />
                </div>
              ) : (
                <ul ref={listRef} className="flex-1 overflow-y-auto px-2 pb-4">
                  {(resting ? [] : shown).map((item) => (
                    <ItemRow
                      key={item.id}
                      item={item}
                      words={words}
                      lang={lang}
                      active={open?.id === item.id}
                      onOpen={(it) => void show(it)}
                      onCorrect={
                        paced && batch.includes(item.id) && today ? (it, more) => void correct(it, more) : undefined
                      }
                      decide={{
                        selected: peek === item.id && !open,
                        leaving: leaving[item.id],
                        collections: labels.map((l) => l.label),
                        onLater: later,
                        onCollect: (it, c) => setLabel(it.id, c, true),
                        onSkip: skip,
                      }}
                    />
                  ))}
                  {paced && !resting && rest > 0 && through && (
                    <li>
                      <Pause words={words} rest={rest} onGo={() => void nextFive()} onStop={() => stop(true)} />
                    </li>
                  )}
                  {next && !paced && (
                    <li className="px-2 pt-2">
                      <Button variant="ghost" size="sm" onClick={() => void more()}>
                        {words.more}
                      </Button>
                    </li>
                  )}
                </ul>
              )}
              {loaded && items.length === 0 && !answer && !asking && (
                <Empty
                  title={
                    sources.length === 0
                      ? words.noSources
                      : place.watcher
                        ? words.watcherNothing
                        : place.q
                          ? words.noResults
                          : place.show === 'saved'
                            ? words.nothingSaved
                            : place.show === 'later'
                              ? words.nothingLater
                              : words.nothingUnread
                  }
                  body={
                    sources.length === 0
                      ? words.noSourcesBody
                      : place.watcher
                        ? words.watcherNothingBody
                        : place.q
                          ? words.noResultsBody
                          : place.show === 'saved'
                            ? words.nothingSavedBody
                            : place.show === 'later'
                              ? words.nothingLaterBody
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
            </section>

            <article
              ref={pageRef}
              aria-label={open?.title}
              className={`min-w-0 flex-1 bg-surface lg:overflow-y-auto lg:block lg:min-h-0 lg:w-[min(40rem,46%)] lg:flex-none ${open ? 'block' : 'hidden'}`}
            >
              {open ? (
                <ArticleView
                  words={words}
                  item={open}
                  lang={lang}
                  labels={labels.map((l) => l.label)}
                  ai={aiReady}
                  summary={summary?.id === open.id ? summary.text : undefined}
                  summing={summing}
                  failed={articleProblem}
                  similar={similar.id === open.id ? similar.items : []}
                  onSummarise={() => void summarise()}
                  onAbout={(e) => setPlace({ show: 'all', entity: e })}
                  onOpen={(it) => void show(it)}
                  onBack={closeArticle}
                  onPatch={patch}
                  onLabel={setLabel}
                  marks={marks.id === open.id ? marks.marks : []}
                  onKeep={() =>
                    open.kept
                      ? setMemory({ open: open.kept })
                      : void keep(open).catch(() => setArticleProblem(words.offline))
                  }
                  onMark={(quote, at, note) => void markOpen(quote, at, note)}
                  onMarkNote={(id, note) => void changeMarks(() => api.changeMark(id, note))}
                  onUnmark={(id) => void changeMarks(() => api.removeMark(id))}
                  otd={otd?.id === open.id ? otd.view : undefined}
                  known={known?.id === open.id ? known.kept : []}
                  onOpenKept={(id) => setMemory({ open: id })}
                  onLater={() => {
                    later(open, 'someday')
                    closeArticle()
                  }}
                  onNext={nextAfter(open) ? () => void show(nextAfter(open)!) : undefined}
                  onOpenTodo={() =>
                    void api.otdSend(open.id).then(
                      (view) => setOtd({ id: open.id, view }),
                      (e) => setArticleProblem(e instanceof Error && e.message ? e.message : words.offline),
                    )
                  }
                />
              ) : (
                <p className="flex h-full items-center justify-center p-10 text-meta text-faint">{words.keys}</p>
              )}
            </article>
          </>
        )}
      </div>
      {!open && (
        <TabBar
          words={words}
          current={tab}
          dot={sources.reduce((n, x) => n + x.unread, 0) > (today?.picks.length ?? pace)}
          onTab={goTab}
          onAsk={askOrSearch}
        />
      )}
      {undo && (
        <div
          className={`fixed inset-x-4 bottom-4 z-overlay ${open ? '' : 'max-lg:bottom-[calc(6.5rem+env(safe-area-inset-bottom))]'} mx-auto flex max-w-sm items-center gap-3 rounded-control border border-default bg-surface px-3 py-2 text-body shadow-2`}
        >
          <p role="status" className="min-w-0 flex-1">
            {undo.text}
          </p>
          <Button variant="ghost" size="sm" onClick={undo.run}>
            {words.undo}
          </Button>
        </div>
      )}
      {menu && (
        <Drawer words={words} onClose={() => setMenu(false)}>
          {sidebar(() => setMenu(false))}
        </Drawer>
      )}
      {shared && (
        <ShareSheet
          words={words}
          shared={shared}
          onClose={() => setShared(null)}
          onFollow={() => {
            setShared(null)
            setAdding(shared.url)
          }}
          onKnow={() => {
            setShared(null)
            setOpen(null)
            setPage(null)
            setMemory({ about: shared.title || new URL(shared.url).hostname })
          }}
          onSearch={() => {
            setShared(null)
            setPlace({ show: 'all' })
            setTyped(shared.title || new URL(shared.url).hostname)
            setSearching(true)
          }}
        />
      )}
      {editing && (
        <WatcherDialog
          words={words}
          watcher={editing.watcher}
          demo={demo}
          onClose={() => setEditing(null)}
          onSaved={watcherSaved}
          onRemoved={() => editing.watcher && watcherRemoved(editing.watcher.id)}
        />
      )}
      {adding && (
        <AddSource
          words={words}
          folders={folders}
          address={typeof adding === 'string' ? adding : undefined}
          onClose={() => setAdding(false)}
          onAdded={(s) => {
            setAdding(false)
            void loadSources()
            setPlace({ show: 'unread', source: s.id })
          }}
        />
      )}
    </div>
  )
}

function Empty({ title, body, children }: { title: string; body: string; children?: React.ReactNode }) {
  return (
    <div className="flex flex-col items-start gap-2 px-6 py-10">
      <h2 className="text-h3 font-semibold text-strong">{title}</h2>
      <p className="max-w-[40ch] text-body text-muted">{body}</p>
      {children}
    </div>
  )
}

/** How many articles are in view at a time in the list to read. */
const pace = 5
const enoughKey = 'otr.enough'

/** The person's own day, as the key that "enough for today" holds. */
function dayKey(): string {
  return new Date().toLocaleDateString('en-CA')
}

/** The end of five: done, or keep going? The rest stays where it is. With enough, the person already stopped today. */
function Pause({
  words,
  rest,
  enough,
  onGo,
  onStop,
}: {
  words: Words
  rest: number
  enough?: boolean
  onGo: () => void
  onStop: () => void
}) {
  return (
    <section aria-label={words.doneOrMore} className="mx-2 my-8 flex flex-col items-center gap-3 px-4 text-center">
      <p className="text-h3 text-strong">{enough ? words.enoughToday : words.doneOrMore}</p>
      <p className="text-meta text-muted">{words.restStays(rest)}</p>
      <div className="flex gap-2">
        {!enough && <Button onClick={onStop}>{words.enough}</Button>}
        <Button variant="primary" onClick={onGo}>
          {enough ? words.keepGoing : words.nextFive}
        </Button>
      </div>
    </section>
  )
}
