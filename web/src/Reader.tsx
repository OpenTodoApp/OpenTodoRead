import { useCallback, useEffect, useMemo, useRef, useState, type CSSProperties, type PointerEvent } from 'react'
import { flushSync } from 'react-dom'
import { api, Refusal, type Category, type Chosen, type Item, type Person, type Suggestion, type Watcher } from './api'
import type { Words } from './i18n/words'
import { AnswerPanel } from './reader/AnswerPanel'
import { ArticleView } from './reader/ArticleView'
import { startDrag } from './reader/drag'
import { Drawer } from './reader/Drawer'
import { DropPanel } from './reader/DropPanel'
import { NewCollection } from './reader/NewCollection'
import { ItemRow, type Decide } from './reader/ItemRow'
import { Keys } from './reader/Keys'
import { CommandBar } from './keys/CommandBar'
import { KeySheet } from './keys/KeySheet'
import { useKeys } from './keys/useKeys'
import { barCommands } from './reader/barCommands'
import { viewName } from './reader/filters'
import { ListHeader } from './reader/ListHeader'
import { EmptyList, placeTitle, ProposalNote, SourceErrorNote, SuggestionNote } from './reader/ListNotes'
import { MarkAllDialog } from './reader/MarkAllDialog'
import { Pause, useEnough } from './reader/pace'
import { Pills } from './reader/Pills'
import { isToday, plain, putOff, type Place } from './reader/place'
import { placeAt, takeItem, takeWatcher, usePage, usePlaceKept, type MemoryAt, type Page } from './reader/route'
import type { Got } from './player/player'
import { usePlayer, useShown } from './player/usePlayer'
import { Sidebar, type Home, SidebarEdge } from './reader/Sidebar'
import { originalOf } from './reader/original'
import { SavePage } from './reader/SavePage'
import { ShareSheet, sharedFrom, type Shared } from './reader/ShareSheet'
import { TabBar, tabBarRoom } from './reader/TabBar'
import { inToHear, ListenPage, useListen, withoutHeard } from './reader/ListenPage'
import { ExplorePage, inExplore, useExplore } from './reader/ExplorePage'
import { sameName } from './reader/collections'
import { pinOf, samePin, togglePin } from './reader/pins'
import { useAppearance } from './theme/appearance'
import { isEpisode } from './reader/episodes'
import { useArticle } from './reader/useArticle'
import { useColumns, width } from './reader/useColumns'
import { useAsk } from './reader/useAsk'
import { useFollowed } from './reader/useFollowed'
import { useList } from './reader/useList'
import { ShareFeed } from './reader/ShareFeed'
import { clearShown } from './notify/device'
import { MuteDialog } from './reader/MuteDialog'
import { WatcherDialog } from './reader/WatcherDialog'
import { Memory } from './memory/Memory'
import { feel, useTodayForApp } from './appShell'
import { PullToRefresh } from './reader/PullToRefresh'
import { WhyThese } from './reader/WhyThese'
import { useReach } from './offline/reach'
import { readOffline, sendReads, tellPlace } from './offline/reads'
import { refreshCopy } from './offline/copy'
import { FirstSource } from './reader/FirstSource'
import { TodayPage } from './reader/TodayPage'
import { useHalfway } from './reader/useHalfway'
import { ContinueRoute } from './routes/ContinueRoute'
import { RoutesPage } from './routes/RoutesPage'
import { GalaxyPage } from './galaxy/GalaxyPage'
import { AddSource } from './sources/AddSource'
import { SourcesPage } from './sources/SourcesPage'
import type { StatsGoal } from './stats/StatsView'
import { StatsPage } from './stats/StatsPage'
import { atOnce } from './settings/motion'
import { go } from './settings/route'
import { SettingsView } from './settings/SettingsView'
import { Button, Problem, Resizer, Sheet } from './ui'

/** The reader: OpenTodo's sidebar (design A), then the list as "Quiete" (search and, on a phone, pills on the canvas),
 * then the article on a quiet page in large type. On a phone the sidebar is a drawer that the logo opens.
 *
 * This component only places things and wires them: the list lives in useList, the open article in useArticle, what
 * the sidebar lists in useFollowed, a question to the AI in useAsk and the addresses in reader/route. */
export function Reader({
  words,
  me,
  version,
  demo,
  settings,
  wanted,
  onWanted,
  onMe = () => {},
  onOut,
}: {
  words: Words
  me: Person
  version?: string
  demo: boolean
  /** The settings, or one of their sections, in place of what is beside the sidebar. */
  settings?: { section?: string }
  /** An article to open, asked for from outside the reader: the episode in the player. */
  wanted?: number
  /** It is being opened. */
  onWanted?: () => void
  /** The person changed their name, address or picture in the settings. */
  onMe?: (me: Person) => void
  onOut: () => void
}) {
  const lang = document.documentElement.lang || 'en'
  const reached = useReach()
  const player = usePlayer()
  const { plays, now: inPlayer } = useShown(player)
  const [columns, setColumns] = useColumns()
  const followed = useFollowed(onOut)
  const {
    sources,
    setSources,
    labels,
    setLabels,
    suggestions,
    setSuggestions,
    talked,
    watchers,
    setWatchers,
    setPins,
    chosen,
    setChosen,
  } = followed
  // With the folders in the sidebar, those that stand in for the pins would be there twice.
  const looks = useAppearance()
  const folderTree = !!looks?.sidebarFolders
  const pins = folderTree && !chosen ? followed.pins.filter((p) => p.kind !== 'folder') : followed.pins
  const [place, setPlaceOnly] = useState<Place>(placeAt)
  const watcherSeen = useCallback(
    (w: Watcher) => {
      setWatchers((list) => list.map((x) => (x.id === w.id ? { ...x, new: 0 } : x)))
      clearShown(w.id).catch(() => {}) // it stays until touched
    },
    [setWatchers],
  )
  const article = useArticle(words, lang)
  const { open, setOpen } = article
  const list = useList({
    place,
    five: looks?.fiveAtATime !== false,
    words,
    onOut,
    onWatcherSeen: watcherSeen,
    onRulesChanged: followed.reload,
    onSaid: (id, said) => setOpen((o) => (o && o.id === id ? { ...o, said } : o)),
  })
  const { items, setItems, shown, paced, batch, today, peek, setPeek, setProblem } = list
  useTodayForApp(today, items)
  const asker = useAsk(words, lang, setProblem)
  const [enough, stop] = useEnough()
  // Whether the memory, in place of the list and the article, is on its first page.
  const [memoryFront, setMemoryFront] = useState(false)
  // Chosen again, the memory starts afresh.
  const [memoryTimes, setMemoryTimes] = useState(0)
  // The article just kept from its page, which may continue a route; or one the person asked to add to one.
  const [justKept, setJustKept] = useState<{ item: number; kept: number; asked?: boolean } | null>(null)
  // A page shared to Read from the phone's share menu, until the person chooses what to do with it.
  const [shared, setShared] = useState<Shared | null>(() => sharedFrom(location.pathname, location.search))
  useEffect(() => {
    if (location.pathname === '/share') history.replaceState(null, '', '/')
  }, [])
  const [typed, setTyped] = useState('')
  // On a phone the search shows once the tab bar's round button asks for it.
  const [searching, setSearching] = useState(false)
  // A page in place of the list and the article: the sources at /sources, the statistics at /statistics, the
  // galaxy at /galaxy, the routes at /routes and one of them at /routes/ID; or the memory at /memory.
  const {
    page: under,
    route,
    memory: remembered,
    go: setPage,
    goMemory: setMemory,
    goArticle,
  } = usePage((p) => {
    if (JSON.stringify(p) === JSON.stringify(place)) return
    setPlaceOnly(p)
    setTyped(p.q ?? '')
    setSearching(!!p.q)
  })
  usePlaceKept(place, !under && !remembered && !settings, open?.id)
  // An article opened from Explore, Listen or the memory lies over the page, and Back gives it back as it was.
  const laid = under === '/explore' || under === '/listen' || !!remembered
  const memory = open ? undefined : remembered
  const page = laid && open ? null : under
  const sourcesPage = page === '/sources'
  const statsPage = page === '/statistics'
  const routesPage = page === '/routes'
  const galaxyPage = page === '/galaxy'
  const laidPage = laid && !!page
  // Read again once an article put off or skipped there cannot be had back, for the one that takes its place.
  const [explore, setExplore] = useExplore(under === '/explore' && !list.undo)
  const [toHear, setToHear] = useListen(under === '/listen' && !list.undo)
  // Which sources to show first, when something led to them.
  const [careGroup, setCareGroup] = useState<'never' | 'quiet' | 'broken' | undefined>()
  const [menu, setMenu] = useState(false)
  // Why these are the ones of today, once asked.
  const [asksWhy, setAsksWhy] = useState(false)
  // Adding a source: a site, the newsletters of the mailbox, or an address to look at at once (a shared page).
  const [saving, setSaving] = useState(false)
  const [adding, setAdding] = useState<false | 'site' | 'mail' | { address: string }>(false)
  // The subject to mute, from a search, while its dialog is open.
  const [muting, setMuting] = useState<string>()
  // The watcher dialog: a new watcher, or the one to change.
  // The collection whose feed is open.
  const [sharing, setSharing] = useState('')
  const [editing, setEditing] = useState<{ watcher?: Watcher } | null>(null)
  // The article being dragged, with the category it is kept under; and the one a new collection is being named for.
  const [held, setHeld] = useState<{ item: Item; keptIn?: string } | null>(null)
  const [categories, setCategories] = useState<Category[]>([])
  const [naming, setNaming] = useState<Item | null>(null)
  // "Mark all read" waits for a yes, which says how many.
  const [marking, setMarking] = useState(false)
  const [keysShown, setKeysShown] = useState(false)
  const [commanding, setCommanding] = useState(false)
  const [aiReady, setAIReady] = useState(false)
  const listRef = useRef<HTMLUListElement>(null)
  const searchRef = useRef<HTMLInputElement>(null)
  const pageRef = useRef<HTMLDivElement>(null)

  // An article to open from the address, once, when the reader opens.
  useEffect(() => {
    const id = takeItem()
    if (!id) return
    api.item(id).then(
      (r) => void show(r.item),
      () => setProblem(words.offline),
    )
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  // A watcher to show from the address: when the reader opens, or when a notification is touched while it is open.
  useEffect(() => {
    const look = () => {
      const id = takeWatcher()
      if (!id) return
      api.watchers().then(
        ({ watchers }) => {
          setWatchers(watchers)
          const watcher = watchers.find((w) => w.id === id)
          if (watcher) setPlace({ show: 'all', watcher })
        },
        () => setProblem(words.offline),
      )
    }
    look()
    addEventListener('popstate', look)
    return () => removeEventListener('popstate', look)
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  useEffect(() => {
    api.ai().then(
      (c) => setAIReady(c.ready),
      () => setAIReady(false),
    )
  }, [])

  // The sidebar follows what the settings change; the list is read again once they are left.
  const reloadFollowed = followed.reload
  const section = settings && (settings.section ?? '')
  useEffect(() => {
    if (section === undefined) return
    return () => void reloadFollowed()
  }, [section, reloadFollowed])
  const over = !!settings
  useEffect(() => {
    if (!over) return
    return () => {
      setPlaceOnly((p) => ({ ...p }))
      api.ai().then(
        (c) => setAIReady(c.ready),
        () => {},
      )
    }
  }, [over])

  // An open article starts at its top.
  const openID = open?.id
  // On a phone, where in the list or the page the article was opened from: closing it goes back there.
  const cameFrom = useRef(0)
  useEffect(() => {
    if (openID) pageRef.current?.scrollTo({ top: 0 })
    else if (cameFrom.current) window.scrollTo({ top: cameFrom.current })
  }, [openID])

  /** Opens an article by its id: one cited by an answer, or one that follows up something kept. */
  async function openById(id: number) {
    try {
      void show((await api.item(id)).item)
    } catch {
      setProblem(words.offline)
    }
  }

  /** Opens something kept: the article it is, or its page in the memory when it is none, or cannot be read now. */
  async function goKept(id: number) {
    const { itemId } = await api.kept(id).then(
      (r) => r.kept,
      () => ({ itemId: undefined }),
    )
    const item =
      itemId &&
      (await api.item(itemId).then(
        (r) => r.item,
        () => undefined,
      ))
    if (!item) return goMemory({ kept: id })
    if (!laid) goArticle(item.id)
    void show(item)
  }

  /** Opens an article over the memory, which goes to another of its places first when told; says whether it could. */
  async function openFromMemory(id: number, under?: MemoryAt): Promise<boolean> {
    const item = await api.item(id).then(
      (r) => r.item,
      () => undefined,
    )
    if (!item) return false
    if (under) goMemory(under, true)
    void show(item)
    return true
  }

  function goMemory(to: MemoryAt, instead?: boolean) {
    setOpen(null)
    setMemory(to, instead)
  }

  function setPlace(p: Place) {
    setPage(null)
    setPlaceOnly(p)
    cameFrom.current = 0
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
      setPlaceOnly((p) => (q ? { ...p, show: 'all', q } : { ...p, show: 'unread', q: undefined }))
    }, 250)
    return () => clearTimeout(t)
  }, [typed, place.q])

  // A watcher is born from a search: it keeps the words searched.
  async function watch() {
    try {
      const { watcher } = await api.addWatcher({ name: viewName(words, typed), words: typed.trim() })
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
      await api.addRule({
        when: [
          { field: 'title', values: [g.word] },
          { field: 'source', values: [g.sourceId] },
        ],
        then: [{ do: 'read' }],
      })
      await Promise.all([list.reload(), followed.reload()])
    } catch {
      setProblem(words.offline)
    }
  }

  function decline(g: Suggestion) {
    setSuggestions((list) => list.filter((x) => x.key !== g.key))
    api.dismiss(g.key).catch(() => setProblem(words.offline))
  }

  /** Puts an article in a collection or takes it out, and says whether that was saved: if not, it is as it was, and the
   * page says why. */
  async function setLabel(item: Item, label: string, on: boolean): Promise<boolean> {
    const set = (within: boolean, ai: Item['aiLabels'] = []) => {
      const change = (i: Item) =>
        i.id !== item.id
          ? i
          : {
              ...i,
              labels: within ? [...new Set([...i.labels, label])] : i.labels.filter((l) => l !== label),
              aiLabels: i.aiLabels && [...i.aiLabels.filter((l) => l.label !== label), ...ai],
            }
      setItems((list) => list.map(change))
      setOpen((o) => (o ? change(o) : o))
      setExplore((e) => e && inExplore(e, (list) => list.map(change)))
      setToHear((t) => t && inToHear(t, (list) => list.map(change)))
    }
    set(on)
    try {
      await api.label(item.id, label, on)
    } catch (err) {
      set(
        item.labels.includes(label),
        item.aiLabels?.filter((l) => l.label === label),
      )
      setProblem(err instanceof Refusal && err.message ? err.message : words.offline)
      return false
    }
    api.labels().then(
      (r) => setLabels(r.labels),
      () => setProblem(words.offline),
    )
    return true
  }

  function removeAILabels(id: number) {
    const change = (i: Item) =>
      i.id !== id
        ? i
        : { ...i, labels: i.labels.filter((l) => !i.aiLabels?.some((a) => a.label === l)), aiLabels: undefined }
    setItems((list) => list.map(change))
    setOpen((o) => (o ? change(o) : o))
    api.removeAILabels(id).then(
      () => api.labels().then((r) => setLabels(r.labels)),
      () => setProblem(words.offline),
    )
  }

  function keepLabel(label: string) {
    const own = (i: Item) => ({
      ...i,
      aiLabels: i.aiLabels?.map((l) => (l.label === label ? { label } : l)),
    })
    api.keepLabel(label).then(
      () => {
        setLabels((list) => list.map((l) => (l.label === label ? { ...l, temporary: undefined } : l)))
        setItems((list) => list.map(own))
        setOpen((o) => (o ? own(o) : o))
      },
      () => setProblem(words.offline),
    )
  }

  const folders = useMemo(() => [...new Set(sources.map((s) => s.folder))].filter(Boolean), [sources])

  function countUnread(source: string, by: number) {
    setSources((list) => list.map((s) => (s.id === source ? { ...s, unread: Math.max(0, s.unread + by) } : s)))
  }

  function patch(id: number, state: Pick<Item, 'read'>) {
    const set = (i: Item) => (i.id === id ? { ...i, ...state } : i)
    setItems((list) => list.map(set))
    setExplore((e) => e && inExplore(e, (list) => list.map(set)))
    setOpen((o) => (o && o.id === id ? { ...o, ...state } : o))
    const item = items.find((i) => i.id === id) ?? (open?.id === id ? open : undefined)
    if (item && item.read !== state.read) {
      // What is put off is not in the count.
      if (!putOff(item)) countUnread(item.sourceId, state.read ? -1 : 1)
    }
    api.setItem(id, state).catch((err) => readOffline(id, state.read, err) || setProblem(words.offline))
  }

  // What was read leaves Later once the person goes back or opens another: until then it can be marked unread again.
  const opened = open?.id
  useEffect(() => {
    // oxlint-disable-next-line react/set-state-in-effect
    if (place.show === 'later') setItems((list) => list.filter((i) => !i.read || i.id === opened))
  }, [opened, place.show, setItems])

  /** Shows where the person is in an episode or an article, as the player told the server. */
  function heard(id: number, at: Got) {
    const got = 'place' in at ? { place: at.place } : { position: at.finished ? undefined : at.position }
    const set = (i: Item) => (i.id === id ? { ...i, ...got } : i)
    setItems((list) => list.map(set))
    setOpen((o) => (o ? set(o) : o))
    if (at.finished) patch(id, { read: true })
  }

  const hearing = useRef(heard)
  useEffect(() => {
    hearing.current = heard
  })
  useEffect(() => player?.onHeard((id, at) => hearing.current(id, at)), [player])

  // The player's name asks for its episode, from any page of the reader or from the settings.
  useEffect(() => {
    if (!wanted) return
    onWanted?.()
    // oxlint-disable-next-line react/set-state-in-effect
    goArticle(wanted)
    void openById(wanted)
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [wanted])

  // The server is back: what the device's copy showed gives way to what is there now, and what was read meanwhile stays read.
  useEffect(() => {
    if (reached !== 'server' || !list.copied) return
    void sendReads()
      .catch(() => {}) // told later
      .then(() => Promise.all([list.reload(), followed.reload()]))
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [reached])

  /** A page just saved is the first under Later: there it is seen. */
  function savedPage() {
    setSaving(false)
    setShared(null)
    setOpen(null)
    if (!plain(place) || place.show !== 'later')
      setPlace({ show: 'later' }) // which loads it
    else void list.reload().catch(() => setProblem(words.offline))
    void followed.reload().catch(() => setProblem(words.offline))
  }

  function later(item: Item, until: string) {
    // "" brings it back now.
    const text = !until
      ? words.backNow
      : until === 'someday'
        ? words.laterSomeday
        : words.laterUntil(
            new Date(until).toLocaleString(lang, { weekday: 'long', hour: '2-digit', minute: '2-digit' }),
          )
    const counted = !item.read && !putOff(item)
    // It leaves the list to read for Later, or the other way round.
    const move = (by: number) => {
      if (!until && !counted && !item.read) countUnread(item.sourceId, -by)
      if (until && counted) countUnread(item.sourceId, by)
    }
    // Put off, it is still to read, also when it was opened before.
    list.decided(
      item,
      text,
      until ? { later: until, read: false } : { later: undefined },
      () => {
        move(1)
        api
          .setItem(item.id, { later: item.later ?? '', ...(item.read && { read: true }) })
          .catch(() => setProblem(words.offline))
      },
      !until || (plain(place) && place.show === 'later') ? undefined : () => setPlace({ show: 'later' }),
    )
    move(-1)
    api.setItem(item.id, { later: until }).then(
      () => refreshCopy(20_000),
      () => setProblem(words.offline),
    )
  }

  function skip(item: Item) {
    // An article opened before stays in the list to read until it is loaded again: skipping it takes it out too.
    if (item.read && place.show !== 'unread' && place.show !== 'later') return
    list.decided(item, words.skipped, { read: true }, () => {
      if (!item.read) patch(item.id, { read: false })
    })
    if (!item.read) patch(item.id, { read: true })
  }

  /** A pull on a phone: the sources are asked for what is new, then the list and the counts are read again. */
  async function pulled() {
    await api.refreshAll().catch(() => undefined)
    await new Promise((r) => setTimeout(r, 1500))
    await Promise.all([list.reload(), followed.reload()]).catch(() => setProblem(words.offline))
  }

  /** Keeps an article, and says so in the list and the page; gives the kept id. */
  async function keep(item: Item, category = ''): Promise<number> {
    if (item.kept) return item.kept
    const { kept } = await api.keep(item.id, category)
    const set = (i: Item) => (i.id === item.id ? { ...i, kept: kept.id } : i)
    setItems((list) => list.map(set))
    setOpen((o) => (o ? set(o) : o))
    refreshCopy(20_000) // once the server has read the rest of it
    return kept.id
  }

  function grab(item: Item, e: PointerEvent<HTMLElement>) {
    // The targets take the sidebar's place, which a small window does not show.
    if (!matchMedia('(min-width: 1024px)').matches) return
    startDrag(e, item.title, {
      onLift: () => {
        setPeek(null)
        list.setUndo(null) // it is about what was done before
        setHeld({ item })
        api.categories().then(
          (r) => setCategories(r.categories),
          () => {}, // the memory is offered without them
        )
        if (item.kept)
          api.kept(item.kept).then(
            (r) => setHeld((h) => h && { ...h, keptIn: r.kept.category }),
            () => {},
          )
      },
      onDrop: (to) => drop(item, to),
      onEnd: () => setHeld(null),
    })
  }

  function drop(item: Item, to: string) {
    const [kind, value] = [to.split(':', 1)[0], to.slice(to.indexOf(':') + 1)]
    if (kind === 'later') later(item, value)
    else if (kind === 'read' && !item.read) skip(item)
    else if (kind === 'read') patch(item.id, { read: false })
    else if (kind === 'new-label') setNaming(item)
    else if (kind === 'label') void collect(item, value)
    else if (kind === 'memory') void remember(item, value)
  }

  /** Puts an article in a collection, or takes it out of one it is in. From the list of a collection it moves: it
   * leaves that one. */
  async function collect(item: Item, label: string): Promise<boolean> {
    const on = !item.labels.includes(label)
    const from = on && place.label && item.labels.includes(place.label) ? place.label : undefined
    const before = items
    const saved = [setLabel(item, label, on), ...(from ? [setLabel(item, from, false)] : [])]
    if (from || (!on && place.label === label)) setItems((l) => l.filter((i) => i.id !== item.id))
    const undo = {
      text: from ? words.movedCollection(from, label) : (on ? words.inCollection : words.outOfCollection)(label),
      go: on ? () => setPlace({ show: 'all', label }) : undefined,
      run: () => {
        void setLabel(item, label, !on)
        if (from) void setLabel(item, from, true)
        setItems(before)
        list.setUndo(null)
      },
    }
    list.setUndo(undo)
    if ((await Promise.all(saved)).every(Boolean)) return true
    list.setUndo((u) => (u === undo ? null : u))
    setItems((l) => (l.some((i) => i.id === item.id) ? l : before))
    return false
  }

  /** Keeps an article under a category; one kept already moves there. */
  async function remember(item: Item, category: string) {
    try {
      const was = item.kept ? (await api.kept(item.kept)).kept.category : undefined
      if (was !== undefined && (!category || was === category)) return // it is there
      const kept = await keep(item, category)
      if (was !== undefined) await api.changeKept(kept, { category })
      list.setUndo({
        text: words.keptIn(category.split('/').join(' › ')),
        go: () => {
          setOpen(null)
          void goKept(kept)
        },
        run: () => {
          list.setUndo(null)
          const back = was !== undefined ? api.changeKept(kept, { category: was }) : api.forget(kept)
          back.then(
            () => {
              if (was !== undefined) return
              notKept(item.id)
            },
            () => setProblem(words.offline),
          )
        },
      })
    } catch {
      setProblem(words.offline)
    }
  }

  /** Says in the list and the page that an article is out of the memory. */
  function notKept(id: number) {
    const none = (i: Item) => (i.id === id ? { ...i, kept: undefined } : i)
    setItems((l) => l.map(none))
    setOpen((o) => (o ? none(o) : o))
    setJustKept(null)
  }

  /** Keeps the open article, which may then continue a route. */
  function keepOpen(item: Item) {
    void keep(item).then(
      (kept) => {
        feel('success')
        setJustKept({ item: item.id, kept })
      },
      () => article.setProblem(words.offline),
    )
  }

  async function show(item: Item) {
    setPeek(null)
    if (!open) cameFrom.current = window.scrollY
    article.show(item)
    window.scrollTo({ top: 0 }) // on a phone the article replaces the list
    // An episode is read once it is heard; where nothing plays (the demo), opening it is all there is.
    // What was put off stays under Later until its end is reached, or the person says it is read.
    if (!item.read && !putOff(item) && !(plays.episodes && isEpisode(item))) patch(item.id, { read: true })
    try {
      await article.fill(item.id)
    } catch {
      article.setProblem(navigator.onLine ? words.offline : words.notOnDevice)
    }
  }

  async function nextFive() {
    try {
      // None left after all: the counts are read again, and the page says that this was everything.
      if (!(await list.nextFive())) return await followed.reload()
    } catch {
      setProblem(words.offline)
      return
    }
    listRef.current?.scrollTo?.({ top: 0 })
    window.scrollTo({ top: 0 })
  }

  async function markAll() {
    setMarking(false)
    try {
      await api.markRead({ source: place.source, folder: place.folder, upTo: list.upTo })
      await Promise.all([list.reload(), followed.reload()])
    } catch {
      setProblem(words.offline)
    }
  }

  /** Turns the list from its other end; a source and a folder remember it. */
  async function turn() {
    const order = list.order === 'oldest' ? 'newest' : 'oldest'
    const { source, folder } = place
    try {
      if (source || folder) await api.setListOrder({ source, folder, order })
      setPlaceOnly((p) => ({ ...p, order: source || folder ? undefined : order }))
      listRef.current?.scrollTo?.({ top: 0 })
    } catch {
      setProblem(words.offline)
    }
  }

  // What each key does here (keys/shortcuts.ts has them all). On a page of its own (the memory, the routes…) there is no
  // list to move in.
  const scope = memory || page || settings ? 'everywhere' : open ? 'article' : 'list'
  const at = shown.findIndex((i) => i.id === (open?.id ?? peek))
  const peeked = open ? undefined : shown[at]
  useKeys(scope, {
    commands: () => setCommanding(true),
    search,
    sidebar: () => setColumns({ strip: !columns.strip }),
    columns: () => setColumns({ one: !columns.one }),
    help: () => setKeysShown(true),
    goToday: () => goHome('today'),
    goListen: () => goHome('listen'),
    goLater: () => goHome('later'),
    goMemory: () => goHome('memory'),
    goExplore: () => goHome('explore'),
    goSettings: () => go({ view: 'settings' }),
    // Deciding in the list: the keys move between rows, and act on the one they are on.
    next: () => (shown[at + 1] ? setPeek(shown[at + 1].id) : false),
    previous: () => (at > 0 ? setPeek(shown[at - 1].id) : false),
    open: () => (peeked ? void show(peeked) : false),
    later: () => (peeked ? later(peeked, 'someday') : false),
    skip: () => (peeked ? skip(peeked) : false),
    leave: () => (peeked ? setPeek(null) : false),
    nextArticle: () => (!laid && at < shown.length - 1 ? void show(shown[at + 1]) : false),
    previousArticle: () => (!laid && at > 0 ? void show(shown[at - 1]) : false),
    markRead: () => (open ? patch(open.id, { read: !open.read }) : false),
    keep: () => (open && !open.kept ? keepOpen(open) : false),
    original: () => {
      const url = open && originalOf(open)
      if (!url) return false
      window.open(url, '_blank', 'noopener,noreferrer')
    },
    close: () => article.close(),
  })

  useEffect(() => {
    const id = open?.id ?? peek
    if (id) listRef.current?.querySelector(`[data-id="${id}"]`)?.scrollIntoView?.({ block: 'nearest' })
  }, [open, peek])

  const currentSource = place.source ? sources.find((s) => s.id === place.source) : undefined
  const title = placeTitle(words, place, currentSource)
  const count = currentSource
    ? currentSource.unread
    : place.folder
      ? sources.filter((s) => s.folder === place.folder).reduce((n, s) => n + s.unread, 0)
      : plain(place) && place.show !== 'later' && !place.q
        ? sources.reduce((n, s) => n + s.unread, 0)
        : 0
  // Unread beyond those in view: what "the rest stays here" counts.
  const unreadShown = shown.filter((i) => !i.read && !putOff(i)).length
  const rest = paced ? Math.max(0, count - unreadShown) : 0
  // "Done, or keep going?" comes once the five are gone through: each read, put off or skipped.
  const through = shown.every((i) => i.read || putOff(i))
  // Today is a page of its own, which ends by itself; the other lists to read stop when the person says so.
  const onToday = isToday(place)
  const resting = paced && enough && items.length > 0 && !onToday
  // The five of today, while the five in view are today's: shown as their own small edition.
  const fiveView = onToday && !!today && today.picks.length > 0 && batch.join() === today.picks.map((x) => x.id).join()
  // Nothing to list, and nothing that says why: the empty list does.
  const empty = list.loaded && items.length === 0 && rest === 0 && !asker.answer && !asker.asking
  // Who follows nothing is asked for a first site, in place of the list to read.
  const first = empty && followed.known && sources.length === 0 && plain(place) && place.show === 'unread' && !open
  const canMarkAll =
    (place.show === 'unread' || (plain(place) && place.show === 'all')) &&
    !place.label &&
    !place.entity &&
    !place.q &&
    items.length > 0 &&
    count > 0

  // Next after the open article: the next of those in view (the five first) not yet read nor put off, then any.
  function nextAfter(it: Item): Item | undefined {
    if (under === '/listen' || remembered) return undefined
    if (under === '/explore') return explore?.shelves.flatMap((s) => s.items).find((i) => i.id !== it.id && !i.read)
    const left = (i: Item) => i.id !== it.id && !i.read && (place.show === 'later' || !putOff(i))
    const at = shown.findIndex((i) => i.id === it.id)
    return shown.slice(at + 1).find(left) ?? shown.find(left) ?? items.find(left)
  }
  // Today's own page, unless a search is being written or there is nothing at all to show.
  const todayPage = onToday && items.length > 0 && !searching && !typed && !asker.asking && !asker.answer
  // From Today an article always has the whole window; from a list, unless the person wants the two side by side.
  const whole = columns.one || onToday || laid
  /** What a card of the list can decide. */
  const deciding = (item: Item): Decide => ({
    selected: peek === item.id && !open,
    leaving: list.leaving[item.id],
    collections: labels.map((l) => l.label),
    onLater: later,
    // Out of the collection looked at, its card goes, with a way back.
    onCollect: (it, c, on) => (!on && place.label === c ? collect(it, c) : setLabel(it, c, on)),
    onSkip: skip,
    onGrab: grab,
  })
  /** What a card of Explore or Listen can decide: gone at once, as it is nowhere else on the page. */
  const exploring = (item: Item): Decide => {
    const gone = (it: Item) => {
      setExplore((e) => e && inExplore(e, (list) => list.filter((i) => i.id !== it.id)))
      setToHear((t) => t && withoutHeard(t, it.id))
    }
    return {
      ...deciding(item),
      onLater: (it, until) => {
        later(it, until)
        gone(it)
      },
      onSkip: (it) => {
        skip(it)
        gone(it)
      },
    }
  }
  // On Today and nowhere over it: the page is there to come back to.
  const [halfway, setHalfway] = useHalfway(onToday && !open && !memory && !page && !over)
  /** Goes on with what was left halfway: an episode is heard from there, an article read. */
  function resume(it: Item) {
    if (isEpisode(it) && plays.episodes) player?.play(it)
    else void show(it)
  }
  function letGo(it: Item) {
    setHalfway((list) => list.filter((x) => x.id !== it.id))
    setToHear((t) => t && withoutHeard(t, it.id))
    const start = isEpisode(it) ? api.hear(it.id, { position: 0 }) : tellPlace(it.id, 0)
    start.catch(() => setProblem(words.offline))
  }
  /** Hears an article from the page of today, where its text is not at hand yet. */
  function listenTo(it: Item) {
    if (!player || !(isEpisode(it) ? plays.episodes : plays.articles || (it.spoken && plays.episodes))) return
    return () => {
      if (isEpisode(it)) return player.play(it)
      api.item(it.id).then(
        (r) => player.say(r.item, r.item.place ?? 0),
        () => setProblem(words.offline),
      )
    }
  }
  // What Read has to ask: over a list, or before the end of Today.
  const notes = looks?.suggestions !== false && (
    <>
      {paced && !resting && list.proposal && (
        <ProposalNote words={words} proposal={list.proposal} onAnswer={(p, yes) => void list.answerProposal(p, yes)} />
      )}
      {suggestions[0] && !place.q && !(paced && !resting && list.proposal) && (
        <SuggestionNote words={words} suggestion={suggestions[0]} onAdopt={(g) => void adopt(g)} onDecline={decline} />
      )}
    </>
  )
  // Reading, an article has the window to itself: the sidebar and the list are gone until it is closed.
  const reading = !!open && whole && !memory && !page && !over
  // Which of the places always at hand what is shown belongs to: the routes and the galaxy are ways through the memory,
  // and whatever is not Today or Later is part of Explore.
  const home: Home | undefined = over
    ? undefined
    : routesPage || galaxyPage || (memory && !page)
      ? 'memory'
      : page === '/listen'
        ? 'listen'
        : page
          ? 'explore'
          : isToday(place) || (plain(place) && place.q)
            ? 'today'
            : plain(place) && place.show === 'later'
              ? 'later'
              : 'explore'
  function goHome(to: Home) {
    if (to === 'memory') openMemory()
    else if (to === 'explore') openPage('/explore')
    else if (to === 'listen') openPage('/listen')
    else setPlace({ show: to === 'today' ? 'unread' : 'later' })
    window.scrollTo({ top: 0 })
  }
  // What is shown, as it would be pinned.
  const pinHere = place.q ? undefined : pinOf(place)
  function pin(name: string) {
    if (!pinHere) return
    const was = followed.pins
    const next = togglePin(pins, { ...pinHere, name })
    setPins(next)
    setChosen(true)
    api.setPins(next).then(
      (r) => setPins(r.pins),
      () => {
        setPins(was)
        setChosen(chosen)
        setProblem(words.offline)
      },
    )
  }
  function openMemory() {
    setMenu(false)
    setOpen(null)
    // Chosen again, it opens again at its first page.
    setMemoryTimes((n) => n + 1)
    goMemory({})
  }
  function openPage(to: Page, group?: 'never' | 'quiet' | 'broken') {
    setMenu(false)
    setOpen(null)
    setCareGroup(group)
    setPage(to)
  }
  function openRoute(id?: number) {
    setOpen(null)
    setPage('/routes', id)
  }
  function goFromStats(g: StatsGoal) {
    if (g.to === 'sources') openPage('/sources', g.care)
    else if (g.to === 'settings') go({ view: 'settings', section: g.section })
    else goMemory({ about: g.about })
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

  /** Goes to the search field, over an article that is in the list's place. */
  function search() {
    if (laid || page || settings) flushSync(() => atOnce(() => setPlace({ show: 'unread' })))
    flushSync(() => {
      if (open && whole) setOpen(null)
      setSearching(true)
    })
    searchRef.current?.focus()
  }

  const room = { one: !!columns.one, onToggle: () => setColumns({ one: !columns.one }) }
  const sidebar = (onClose?: () => void) => (
    <Sidebar
      strip={!onClose && columns.strip}
      words={words}
      me={me}
      version={version}
      place={page || memory || over ? undefined : place}
      home={home}
      pins={pins}
      sources={sources}
      watchers={watchers}
      folders={folderTree}
      settings={over}
      onPlace={setPlace}
      onHome={goHome}
      onSearch={() => {
        setMenu(false)
        search()
      }}
      onSettings={(section) => {
        setMenu(false)
        go({ view: 'settings', section })
      }}
      onClose={onClose}
    />
  )

  return (
    <div
      className={`flex min-h-dvh flex-col lg:bg-sidebar ${laidPage || (memory && memoryFront && !page && !over) || ((open || todayPage) && !over && !memory && !page) ? 'max-lg:bg-surface' : 'max-lg:bg-ground'} lg:h-[calc(100dvh-var(--player-room,0px))] lg:min-h-0 ${open || route || over ? '' : tabBarRoom}`}
    >
      {reached !== 'server' && (
        <p role="status" className="bg-info-soft px-4 py-1.5 text-center text-meta text-on-info-soft">
          {reached === 'no-network' ? words.offlineCopy : words.serverCopy}
        </p>
      )}
      {demo && (
        <p role="status" className="bg-warning-soft px-4 py-1.5 text-center text-meta text-on-warning-soft">
          {words.demo}
        </p>
      )}
      <div className="flex w-full flex-1 lg:min-h-0">
        {/* As wide as chosen, while the list and the article keep their least. */}
        <aside
          data-sidebar
          className={`group/sidebar relative hidden shrink-0 lg:min-h-0 ${reading && !held ? '' : 'lg:block'} ${columns.strip ? 'w-14' : 'w-[min(var(--col-w,15rem),100%-44.75rem)]'}`}
          style={wide(columns.sidebar)}
        >
          {sidebar()}
          {!columns.strip && (
            <Resizer
              label={words.resizeSidebar}
              edge="right"
              {...width.sidebar}
              max={(all) => Math.min(width.sidebar.max, all - width.list - width.article.min - 0.75)}
              onWidth={(sidebar) => setColumns({ sidebar })}
            />
          )}
          {held && (
            <DropPanel
              words={words}
              lang={lang}
              item={held.item}
              keptIn={held.keptIn}
              labels={labels}
              categories={categories}
            />
          )}
          <SidebarEdge words={words} strip={!!columns.strip} onToggle={() => setColumns({ strip: !columns.strip })} />
        </aside>
        <Sheet whole={reading}>
          {under === '/listen' && !over && (
            <div className={open ? 'hidden' : 'contents'}>
              <ListenPage
                toHear={toHear}
                words={words}
                lang={lang}
                decide={exploring}
                onOpen={(it) => void show(it)}
                onListen={listenTo}
                onLetGo={letGo}
                onAdd={() => setAdding('site')}
                onMenu={() => setMenu(true)}
              />
            </div>
          )}
          {under === '/explore' && !over && (
            <div className={open ? 'hidden' : 'contents'}>
              <ExplorePage
                explore={explore}
                words={words}
                lang={lang}
                talked={talked}
                labels={labels}
                watchers={watchers}
                broken={sources.some((x) => x.error)}
                decide={exploring}
                onOpen={(it) => void show(it)}
                onListen={listenTo}
                onPlace={setPlace}
                onSources={() => openPage('/sources')}
                onStats={() => openPage('/statistics')}
                onNewWatcher={() => setEditing({})}
                onMenu={() => setMenu(true)}
              />
            </div>
          )}
          {remembered && !over && (
            <div className={open ? 'hidden' : 'contents'}>
              <Memory
                words={words}
                lang={lang}
                ai={aiReady}
                demo={demo}
                key={memoryTimes}
                at={remembered}
                away={!!open}
                onAt={goMemory}
                onMenu={() => setMenu(true)}
                onOut={onOut}
                onRoute={openRoute}
                onRoutes={() => openPage('/routes')}
                onGalaxy={() => openPage('/galaxy')}
                onFront={setMemoryFront}
                onOpenItem={openFromMemory}
              />
            </div>
          )}
          {settings ? (
            <SettingsView
              words={words}
              me={me}
              demo={demo}
              version={version ?? ''}
              section={settings.section}
              onMe={onMe}
              onToday={() => setPlace({ show: 'unread' })}
              onOut={onOut}
            />
          ) : statsPage ? (
            <StatsPage words={words} lang={lang} demo={demo} onMenu={() => setMenu(true)} onGo={goFromStats} />
          ) : laidPage || memory ? null : sourcesPage ? (
            <SourcesPage
              group={careGroup}
              words={words}
              demo={demo}
              onMenu={() => setMenu(true)}
              onOpenSource={(id) => setPlace({ show: 'all', source: id })}
              onSettings={() => go({ view: 'settings', section: 'sources' })}
              onChanged={() => {
                refreshCopy()
                void followed.reload()
              }}
            />
          ) : routesPage ? (
            <RoutesPage
              words={words}
              id={route}
              onRoute={openRoute}
              onOpenKept={(id) => void goKept(id)}
              onMenu={() => setMenu(true)}
              onOut={onOut}
            />
          ) : galaxyPage ? (
            <GalaxyPage
              words={words}
              lang={lang}
              onOpenItem={(id) => {
                goArticle(id)
                void openById(id)
              }}
              onOpenKept={(id) => void goKept(id)}
              onChanged={() => void followed.reload()}
              onMenu={() => setMenu(true)}
              onOut={onOut}
            />
          ) : first ? (
            <FirstSource
              words={words}
              inputRef={searchRef}
              onLook={(address) => setAdding({ address })}
              onImport={() => go({ view: 'settings', section: 'sources' })}
              onMail={() => setAdding('mail')}
              onMenu={() => setMenu(true)}
            />
          ) : (
            <>
              {!open && <PullToRefresh words={words} onRefresh={pulled} />}
              <div className="flex w-full min-w-0 flex-1 lg:min-h-0">
                <section
                  aria-label={title}
                  className={`w-full min-w-0 flex-col lg:min-h-0 lg:flex-1 ${todayPage ? 'bg-surface' : onToday ? 'lg:bg-surface' : ''} ${todayPage ? '' : onToday ? 'lg:*:mx-auto lg:*:w-full lg:*:max-w-[56rem] lg:pt-8' : 'lg:*:pr-[max(1rem,100%-56rem)]'} ${open ? 'hidden' : 'flex'} ${whole ? '' : 'lg:flex lg:border-r lg:border-default'}`}
                >
                  {!todayPage && (!onToday || list.loaded || searching) && (
                    <ListHeader
                      words={words}
                      title={onToday && (searching || typed) ? words.search : title}
                      count={place.show === 'unread' && !onToday ? count : 0}
                      of={paced && !resting && unreadShown > 0 && unreadShown < count ? unreadShown : undefined}
                      searchRef={searchRef}
                      typed={typed}
                      canAsk={aiReady}
                      asking={asker.asking}
                      onTyped={setTyped}
                      onAsk={() => aiReady && void asker.ask(typed.trim())}
                      onMenu={() => setMenu(true)}
                      columns={onToday ? undefined : { ...room, away: !!open }}
                      order={
                        items.length > 0 && !isToday(place)
                          ? { oldest: list.order === 'oldest', onTurn: () => void turn() }
                          : undefined
                      }
                      onAdd={
                        plain(place) && place.show === 'later' && !demo
                          ? { label: words.savePage, run: () => setSaving(true) }
                          : undefined
                      }
                      onMarkAll={canMarkAll && !onToday ? () => setMarking(true) : undefined}
                      onWatch={place.watcher ? undefined : () => void watch()}
                      onMute={place.watcher ? undefined : () => setMuting(typed.trim())}
                      onEdit={
                        place.watcher
                          ? { label: words.editWatcher, run: () => setEditing({ watcher: place.watcher }) }
                          : undefined
                      }
                      onKeep={
                        labels.some((l) => l.temporary && l.label === place.label)
                          ? () => keepLabel(place.label!)
                          : undefined
                      }
                      pin={pinHere && { on: pins.some((p) => samePin(p, pinHere)), run: () => pin(title) }}
                      onShare={
                        place.label && !demo && labels.some((l) => l.label === place.label)
                          ? {
                              on: labels.some((l) => l.shared && l.label === place.label),
                              run: () => setSharing(place.label!),
                            }
                          : undefined
                      }
                      help={
                        place.q
                          ? 'search'
                          : place.watcher
                            ? 'watchers'
                            : place.label
                              ? 'collections'
                              : place.entity
                                ? 'ai'
                                : 'deciding'
                      }
                      phone={{ search: searching || !!typed, pills: !onToday }}
                      onDone={
                        searching || typed
                          ? () => {
                              setTyped('')
                              setSearching(false)
                            }
                          : undefined
                      }
                    >
                      <Pills place={place} talked={talked} words={words} onPlace={setPlace} />
                    </ListHeader>
                  )}
                  {(asker.asking || asker.answer) && (
                    <AnswerPanel
                      words={words}
                      asking={asker.asking}
                      answer={asker.answer}
                      onOpen={(c) => void openById(c.id)}
                      onClose={asker.close}
                    />
                  )}
                  {!todayPage && notes}
                  {currentSource?.error && (
                    <SourceErrorNote
                      words={words}
                      source={currentSource}
                      onRefresh={() =>
                        api.refreshSource(currentSource.id).then(
                          (r) => setSources(r.sources),
                          () => {},
                        )
                      }
                    />
                  )}
                  <div className="px-4">
                    <Problem>{list.problem}</Problem>
                  </div>
                  {resting && (
                    <Pause words={words} rest={count} enough onGo={() => stop(false)} onStop={() => stop(true)} />
                  )}
                  {todayPage ? (
                    <div className="flex-1 overflow-y-auto">
                      <TodayPage
                        words={words}
                        lang={lang}
                        me={me}
                        picks={shown.filter((i) => !putOff(i) && !(i as Chosen).skipped)}
                        halfway={halfway.find((i) => i.id !== inPlayer?.item.id)}
                        more={rest > 0}
                        decide={deciding}
                        onOpen={(it) => void show(it)}
                        onListen={listenTo}
                        onCorrect={(it, more) => void list.correct(it, more)}
                        onResume={resume}
                        onLetGo={letGo}
                        onMore={() => void nextFive()}
                        onExplore={() => openPage('/explore')}
                        onWhy={fiveView ? () => setAsksWhy(true) : undefined}
                        onAdd={sources.length < 5 ? () => setAdding('site') : undefined}
                        onMenu={() => setMenu(true)}
                      >
                        {notes}
                      </TodayPage>
                    </div>
                  ) : (
                    <ul
                      ref={listRef}
                      className={`phone-group flex-1 overflow-y-auto lg:px-1 lg:pb-4 max-lg:mb-4 max-lg:flex-none ${empty ? 'hidden' : ''}`}
                    >
                      {(resting || (onToday && !typed) ? [] : shown).map((item) => (
                        <ItemRow
                          key={item.id}
                          item={item}
                          words={words}
                          lang={lang}
                          active={open?.id === item.id}
                          onOpen={(it) => void show(it)}
                          onCorrect={(it, more) => void list.correct(it, more)}
                          decide={deciding(item)}
                        />
                      ))}
                      {list.loaded && paced && !resting && through && (rest > 0 || items.length > 0) && (
                        <li>
                          <Pause words={words} rest={rest} onGo={() => void nextFive()} onStop={() => stop(true)} />
                        </li>
                      )}
                      {list.hasMore && !paced && (
                        <li className="px-2 pt-2">
                          <Button variant="ghost" size="sm" onClick={() => void list.more()}>
                            {words.more}
                          </Button>
                        </li>
                      )}
                    </ul>
                  )}
                  {empty && followed.known && (
                    <EmptyList
                      words={words}
                      place={place}
                      noSources={sources.length === 0}
                      onAdd={() => setAdding('site')}
                      onImport={() => go({ view: 'settings', section: 'sources' })}
                      onAll={
                        (place.source || place.folder) && place.show === 'unread' && !place.q
                          ? () => setPlace({ ...place, show: 'all' })
                          : undefined
                      }
                    />
                  )}
                </section>

                <div
                  className={`relative min-w-0 flex-1 lg:min-h-0 ${open ? 'flex' : 'hidden'} ${whole ? '' : 'lg:flex lg:w-[clamp(22rem,var(--col-w,var(--read-pane,min(40rem,56%))),100%-22rem)] lg:flex-none'}`}
                  style={wide(columns.article)}
                >
                  {!whole && (
                    <Resizer
                      label={words.resizeArticle}
                      edge="left"
                      {...width.article}
                      max={(all) => all - width.list}
                      onWidth={(article) => setColumns({ article })}
                    />
                  )}
                  <article
                    ref={pageRef}
                    aria-label={open?.title}
                    className="w-full min-w-0 flex-1 bg-surface lg:overflow-y-auto"
                  >
                    {open ? (
                      <ArticleView
                        words={words}
                        columns={onToday || laid ? undefined : room}
                        whole={whole}
                        onTextWidth={() => setColumns({ article: undefined })}
                        item={open}
                        lang={lang}
                        labels={labels.map((l) => l.label)}
                        ai={aiReady}
                        summary={article.summary}
                        summing={article.summing}
                        summaryWriting={demo ? undefined : article.summaryWriting}
                        failed={article.problem}
                        page={article.page}
                        onPage={demo ? undefined : () => void article.takePage(open.id)}
                        onFeed={() => void article.leavePage(open.id)}
                        onWritten={demo ? undefined : () => void article.fill(open.id).catch(() => {})}
                        similar={article.similar}
                        onSummarise={article.summarise}
                        translation={article.translation}
                        onTranslate={() => void article.translate()}
                        onAsk={async (ask) => (await api.passage({ item: open.id }, ask, lang)).text}
                        onAbout={(e) => setPlace({ show: 'all', entity: e })}
                        onOpen={(it) => void show(it)}
                        onBack={article.close}
                        onPatch={patch}
                        onCorrect={(more) => void list.correct(open, more)}
                        onLabel={(_, label, on) => void setLabel(open, label, on)}
                        onRemoveAILabels={removeAILabels}
                        marks={open.kept ? article.marks : []}
                        onKeep={() => keepOpen(open)}
                        inMemory={{
                          demo,
                          onContinue: () => setJustKept({ item: open.id, kept: open.kept!, asked: true }),
                          onRoute: openRoute,
                          onForgotten: () => notKept(open.id),
                          onProblem: article.setProblem,
                        }}
                        onMark={(quote, at, note) => void article.mark(keep, quote, at, note)}
                        onMarkNote={(id, note) => void article.changeMarks(() => api.changeMark(id, { note }))}
                        onUnmark={(id) => void article.changeMarks(() => api.removeMark(id))}
                        otd={article.otd}
                        known={article.known}
                        onOpenKept={(id) => void goKept(id)}
                        onLater={() => {
                          later(open, 'someday')
                          article.close()
                        }}
                        next={nextAfter(open)}
                        onOpenTodo={article.sendToOpenTodo}
                      />
                    ) : (
                      items.length > 0 && <Keys words={words} />
                    )}
                  </article>
                </div>
              </div>
            </>
          )}
        </Sheet>
      </div>
      {!open && !route && !over && (
        <TabBar
          words={words}
          current={home}
          page={laidPage || (!!memory && memoryFront && !page) || (home === 'today' && todayPage)}
          onTab={goHome}
          onAsk={askOrSearch}
        />
      )}
      {justKept && open?.id === justKept.item && !memory && !over && (
        <ContinueRoute
          key={justKept.kept}
          words={words}
          keptId={justKept.kept}
          offer={!justKept.asked}
          onClose={() => setJustKept(null)}
        />
      )}
      {asksWhy && fiveView && today && (
        <WhyThese
          words={words}
          lang={lang}
          today={today}
          onOpen={(it) => void show(it)}
          onAgain={() => void list.chooseAgain()}
          onHow={() => go({ view: 'settings', section: 'today' })}
          onClose={() => setAsksWhy(false)}
        />
      )}
      {naming && (
        <NewCollection
          words={words}
          onClose={() => setNaming(null)}
          onName={(name) => {
            setNaming(null)
            const meant = sameName([...naming.labels, ...labels.map((l) => l.label)], name)
            if (!naming.labels.includes(meant)) void collect(naming, meant)
          }}
        />
      )}
      {list.undo && (
        <div
          data-holds-notice
          className={`fixed inset-x-4 bottom-[calc(1rem+var(--player-room,0px))] z-overlay ${open ? '' : 'max-lg:bottom-[calc(6.5rem+var(--player-room,0px)+env(safe-area-inset-bottom))]'} mx-auto flex max-w-sm items-center gap-3 rounded-control border border-default bg-surface px-3 py-2 text-body shadow-2`}
        >
          <p role="status" className="min-w-0 flex-1">
            {list.undo.text}
          </p>
          {list.undo.go && (
            <Button
              variant="ghost"
              size="sm"
              onClick={() => {
                list.undo?.go?.()
                list.setUndo(null)
              }}
            >
              {words.show}
            </Button>
          )}
          <Button variant="ghost" size="sm" onClick={list.undo.run}>
            {words.undo}
          </Button>
        </div>
      )}
      {menu && (
        <Drawer words={words} onClose={() => setMenu(false)}>
          {sidebar(() => setMenu(false))}
        </Drawer>
      )}
      {saving && <SavePage words={words} onSaved={savedPage} onClose={() => setSaving(false)} />}
      {shared && (
        <ShareSheet
          words={words}
          shared={shared}
          onSaved={savedPage}
          onClose={() => setShared(null)}
          onKept={(k) => {
            setShared(null)
            void goKept(k.id)
          }}
          onFollow={() => {
            setShared(null)
            setAdding({ address: shared.url })
          }}
          onKnow={() => {
            setShared(null)
            setOpen(null)
            goMemory({ about: shared.title || new URL(shared.url).hostname })
          }}
          onSearch={() => {
            setShared(null)
            setPlace({ show: 'all' })
            setTyped(shared.title || new URL(shared.url).hostname)
            setSearching(true)
          }}
        />
      )}
      {marking && (
        <MarkAllDialog
          words={words}
          // From Today it marks every unread article there is, not the five alone: it says so.
          title={plain(place) ? words.everything : title}
          count={count}
          onYes={() => void markAll()}
          onClose={() => setMarking(false)}
        />
      )}
      {commanding && (
        <CommandBar
          words={words}
          // Only names what runs once it is chosen: no ref is read here.
          // oxlint-disable-next-line react/refs
          commands={barCommands({
            words,
            demo,
            sources,
            folders,
            labels,
            watchers,
            onHome: goHome,
            onPage: openPage,
            onPlace: setPlace,
            onSettings: (section) => go({ view: 'settings', section }),
            onAdd: setAdding,
            onSave: () => setSaving(true),
            onNewWatcher: () => setEditing({}),
            onKeys: () => setKeysShown(true),
          })}
          onClose={() => setCommanding(false)}
        />
      )}
      {keysShown && <KeySheet words={words} here={scope} onClose={() => setKeysShown(false)} />}
      {sharing && (
        <ShareFeed
          words={words}
          label={sharing}
          onClose={() => setSharing('')}
          onChanged={() =>
            api.labels().then(
              (r) => setLabels(r.labels),
              () => {},
            )
          }
        />
      )}
      {muting !== undefined && (
        <MuteDialog
          words={words}
          typed={muting}
          onClose={() => setMuting(undefined)}
          onMuted={(m) => {
            setMuting(undefined)
            // Back to the place without the search, where they are gone.
            const refresh = () => {
              setPlaceOnly((p) => ({ ...p }))
              void followed.reload()
            }
            setPlaceOnly((p) => ({ ...p, show: 'unread', q: undefined }))
            setTyped('')
            setSearching(false)
            void followed.reload()
            list.setUndo({
              text: words.mutedNow(m.hidden),
              run: () => {
                list.setUndo(null)
                api.endMute(m.id).then(refresh, () => setProblem(words.offline))
              },
            })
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
          demo={demo}
          tab={adding === 'mail' ? 'mail' : 'site'}
          address={typeof adding === 'object' ? adding.address : undefined}
          onClose={() => setAdding(false)}
          onAdded={(s) => {
            setAdding(false)
            void followed.reload()
            setPlace({ show: 'unread', source: s.id })
          }}
          onMailFollowed={() => {
            setAdding(false)
            void Promise.all([list.reload(), followed.reload()])
          }}
        />
      )}
    </div>
  )
}

/** A column's chosen width, for its style: `--col-w` stays unset, and the usual width holds, until one is chosen. */
function wide(rem?: number): CSSProperties | undefined {
  return rem ? ({ '--col-w': `${rem}rem` } as CSSProperties) : undefined
}
