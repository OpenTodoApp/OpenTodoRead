import {
  Fragment,
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ComponentProps,
  type CSSProperties,
  type PointerEvent,
} from 'react'
import { flushSync } from 'react-dom'
import {
  api,
  fetched,
  Refusal,
  type Chosen,
  type Front,
  type Entity,
  type Item,
  type Listed,
  type Person,
  type Pin,
  type State,
  type Source,
  type Starter,
  type Arranged,
  type Suggestion,
  type Watcher,
} from './api'
import type { Words } from './i18n/words'
import { ArticleView } from './reader/ArticleView'
import { startDrag } from './reader/drag'
import { Drawer } from './reader/Drawer'
import { DropPanel } from './reader/DropPanel'
import { NewCollection } from './reader/NewCollection'
import { ItemRow, type Decide } from './reader/ItemRow'
import { Piece } from './reader/Piece'
import { Keys } from './reader/Keys'
import { CommandBar } from './keys/CommandBar'
import { KeySheet } from './keys/KeySheet'
import { useKeys } from './keys/useKeys'
import { barCommands } from './reader/barCommands'
import { viewName } from './reader/filters'
import { ListHeader } from './reader/ListHeader'
import { SelectionBar, selectionBarRoom, type Bulk } from './reader/SelectionBar'
import { useSelection } from './reader/useSelection'
import { EmptyList, placeTitle, ProposalNote, SourceErrorNote, SuggestionNote, WebNote } from './reader/ListNotes'
import { CollectMenu } from './reader/DecideMenus'
import { Dialog } from './reader/Dialog'
import { MarkAllDialog, type Marked } from './reader/MarkAllDialog'
import { Pause, useEnough } from './reader/pace'
import { Pills } from './reader/Pills'
import { inOrder } from './reader/arrange'
import { pageTurn } from './reader/original'
import { isToday, plain, putOff, type Place } from './reader/place'
import {
  placeAt,
  stepBack,
  takeItem,
  takeSource,
  takeWatcher,
  queueAt,
  usePage,
  usePlaceKept,
  type MemoryAt,
  type Page,
  type Tab,
} from './reader/route'
import { asIt, backTo, changedBy, moved, stateOf, waits } from './reader/state'
import { LibraryPage } from './library/LibraryPage'
import { KeptPane } from './library/KeptPane'
import { useLibrary } from './library/useLibrary'
import type { Got } from './player/player'
import { useQueue } from './player/useQueue'
import { useQueueAll } from './player/useQueueActions'
import { usePlayer, useShown } from './player/usePlayer'
import { Sidebar, type Home, SidebarEdge } from './reader/Sidebar'
import { originalOf } from './reader/original'
import { SavePage, type Brought } from './reader/SavePage'
import { useBrought } from './reader/useBrought'
import { ShareSheet, sharedFrom, type Shared } from './reader/ShareSheet'
import { TimePage } from './time/TimePage'
import { useSitting } from './time/useSitting'
import { TabBar, tabBarRoom } from './reader/TabBar'
import { FrontDialog } from './fronts/FrontDialog'
import { FrontPageView } from './fronts/FrontPage'
import { drawsOf, fromPlace, noDraws, subjectOf, type Drafted } from './fronts/draws'
import { useFront } from './fronts/useFront'
import { PodcastsPage } from './podcasts/PodcastsPage'
import { QueuePage } from './podcasts/QueuePage'
import { ShowPage } from './podcasts/ShowPage'
import { usePodcasts } from './podcasts/usePodcasts'
import { ExplorePage, inExplore, useExplore } from './reader/ExplorePage'
import { isIn, sameName } from './reader/collections'
import { CollectionsPage } from './collections/CollectionsPage'
import { TidyPage } from './collections/TidyPage'
import { useCovers } from './collections/useCovers'
import { setCollectionHues } from './collections/hues'
import type { ListAct } from './reader/ListMenu'
import { useShaping } from './collections/useShaping'
import { CollectionPlaces, PagesIn } from './reader/CollectionParts'
import { usePagesIn } from './reader/usePagesIn'
import { pinOf, samePin, togglePin } from './reader/pins'
import { useAppearance } from './theme/appearance'
import { articlesIn, episodesIn, isEpisode } from './reader/episodes'
import { useArticle } from './reader/useArticle'
import { cardsGrid, useLook } from './reader/useLook'
import { CompactRow } from './reader/CompactRow'
import type { Narrow } from './reader/Narrow'
import { useColumns, width } from './reader/useColumns'
import { useFollowed } from './reader/useFollowed'
import { periodName } from './library/when'
import { useList } from './reader/useList'
import { ShareFeed } from './reader/ShareFeed'
import { allowToo, articleTag, clearShown } from './notify/device'
import { MuteDialog } from './reader/MuteDialog'
import { WatcherDialog } from './reader/WatcherDialog'
import { TextsWaiting } from './memory/TextsWaiting'
import { GoBackOver } from './memory/GoBackOver'
import { KeepPage } from './memory/KeepPage'
import { Memory } from './memory/Memory'
import { canChangeServer, feel, useTodayForApp } from './appShell'
import { PullToRefresh } from './reader/PullToRefresh'
import { WhyThese } from './reader/WhyThese'
import { useReach } from './offline/reach'
import { readOffline, sendReads, tellPlace } from './offline/reads'
import { refreshCopy } from './offline/copy'
import { FirstSource } from './reader/FirstSource'
import { TodayPage } from './reader/TodayPage'
import { rowOf, withVersionRead } from './reader/versions'
import { useHalfway } from './reader/useHalfway'
import { GalaxyPage, lookFor } from './galaxy/GalaxyPage'
import type { Chosen as OnSky } from './galaxy/GalaxyView'
import { LayOn, type Laying } from './tables/laying'
import { PutOnTable } from './tables/PutOnTable'
import { TablePage } from './tables/TablePage'
import { TablesPage } from './tables/TablesPage'
import { AtlasPage, inNames, type Names } from './atlas/AtlasPage'
import { AddSource } from './sources/AddSource'
import { useDiscover } from './discover/useDiscover'
import { EngineDialog } from './discover/WebEngine'
import { SourcesPage } from './sources/SourcesPage'
import type { StatsGoal } from './stats/StatsView'
import { StatsPage } from './stats/StatsPage'
import { atOnce } from './settings/motion'
import { go } from './settings/route'
import { SettingsView } from './settings/SettingsView'
import { Button, Problem, Resizer, Sheet } from './ui'
import { ServerButton } from './ServerButton'
import { WebsiteLink } from './WebsiteLink'

/** The reader: OpenTodo's sidebar (design A), then the list as "Quiete" (search and, on a phone, pills on the canvas),
 * then the article on a quiet page in large type. On a phone the sidebar is a drawer that the logo opens.
 *
 * This component only places things and wires them: the list lives in useList, the open article in useArticle, what
 * the sidebar lists in useFollowed, a question to the AI in useAsk and the addresses in reader/route. */
export function Reader(props: ComponentProps<typeof Reading>) {
  // What is to go on a table, asked from anywhere under here, until the person says which.
  const [laying, setLaying] = useState<Laying>()
  return (
    <LayOn value={setLaying}>
      <Reading {...props} laying={laying} setLaying={setLaying} />
    </LayOn>
  )
}

function Reading({
  words,
  me,
  version,
  demo,
  settings,
  wanted,
  onWanted,
  onMe = () => {},
  onOut,
  laying,
  setLaying = () => {},
}: {
  words: Words
  me: Person
  version?: string
  demo: boolean
  /** The settings, or one of their sections, in place of what is beside the sidebar. */
  settings?: { section?: string }
  /** What to open, asked for from outside the reader: the episode in the player, or what is lined up. */
  wanted?: number | 'queue'
  /** It is being opened. */
  onWanted?: () => void
  /** The person changed their name, address or picture in the settings. */
  onMe?: (me: Person) => void
  onOut: () => void
  laying?: Laying
  setLaying?: (laying?: Laying) => void
}) {
  const lang = document.documentElement.lang || 'en'
  const reached = useReach()
  const player = usePlayer()
  const { plays, now: inPlayer } = useShown(player)
  const [columns, setColumns] = useColumns()
  const [look, turnLook] = useLook('list')
  const followed = useFollowed(onOut)
  const {
    sources,
    setSources,
    apps,
    labels,
    setLabels,
    suggestions,
    setSuggestions,
    talked,
    watchers,
    setWatchers,
    fronts,
    setFronts,
    setPins,
    chosen,
    setChosen,
  } = followed
  // With the folders in the sidebar, those that stand in for the pins would be there twice.
  const looks = useAppearance()
  const folderTree = !!looks?.sidebarFolders
  // The person's choice: Read opens on every unread article, by date, and nothing is chosen for them.
  const byDate = looks?.fiveFirst === false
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
    chosen: !byDate,
    words,
    onOut,
    onWatcherSeen: watcherSeen,
    onRulesChanged: followed.reload,
    onSaid: (id, said) => setOpen((o) => (o && o.id === id ? { ...o, said } : o)),
  })
  const { items, setItems, shown, paced, batch, today, peek, setPeek, setProblem } = list
  useTodayForApp(today, items)
  const [enough, stop] = useEnough()
  // A page shared to Read from the phone's share menu, until the person chooses what to do with it.
  const [shared, setShared] = useState<Shared | null>(() => sharedFrom(location.pathname, location.search))
  useEffect(() => {
    if (location.pathname === '/share') history.replaceState(null, '', '/')
  }, [])
  // A page in place of the list and the article: the library at /library, the sources at /sources, the statistics at
  // /statistics, the galaxy at /galaxy; or what is under the first page of the memory, at /memory.
  const {
    page: under,
    tab,
    narrow,
    memory: remembered,
    podcast: podcastAt,
    front: frontAt,
    name: nameAt,
    go: setPage,
    goLibrary: setLibrary,
    goMemory: setMemory,
    table: tableAt,
    goPodcast: setPodcast,
    goFront: setFront,
    goTable: setTable,
    goName: setName,
    goArticle,
  } = usePage((p) => {
    if (JSON.stringify(p) === JSON.stringify(place)) return
    setPlaceOnly(p)
  })
  usePlaceKept(place, !under && !remembered && !settings, open?.id)
  // An article opened from the library, Explore, the podcasts, what is to be filed, a front page, a table, the atlas, the memory or what fits in one's time lies over the page, and Back gives it back as it was.
  const laid =
    (!!under &&
      ['/library', '/explore', '/podcasts', '/tidy', '/fronts', '/tables', '/atlas', '/time'].includes(under)) ||
    !!remembered
  const memory = open ? undefined : remembered
  const page = laid && open ? null : under
  const sourcesPage = page === '/sources'
  const statsPage = page === '/statistics'
  const galaxyPage = page === '/galaxy'
  const collectionsPage = page === '/collections'
  // The person selects articles on the galaxy: what to do with them is where the tabs are.
  const [onSky, setOnSky] = useState(false)
  const laidPage = laid && !!page
  // Read again once an article put off or skipped there cannot be had back, for the one that takes its place.
  const discover = useDiscover(() => void followed.reload())
  const [explore, setExplore] = useExplore(under === '/explore' && !list.undo)
  const [names, setNames] = useState<Names>(new Map())
  const podcasts = usePodcasts(under === '/podcasts' && podcastAt !== queueAt ? (podcastAt ?? '') : undefined, words)
  const front = useFront(under === '/fronts' ? frontAt : undefined, words)
  const frontShown = under === '/fronts' ? (fronts.find((f) => f.id === frontAt) ?? front.page) : undefined
  const podcastsRef = useRef<HTMLInputElement>(null)
  // Those that gave most of their last items as episodes: each has its page there, and is no list of articles.
  const shows = useMemo(
    () => sources.filter((s) => s.podcast).sort((a, b) => (b.last ?? '').localeCompare(a.last ?? '')),
    [sources],
  )
  const podcastShown = shows.find((s) => s.id === podcastAt)
  const library = useLibrary(under === '/library' ? tab : undefined, narrow, words)
  const libraryRef = useRef<HTMLInputElement>(null)
  // Keeping a web page by its address, from what is kept.
  const [keeping, setKeeping] = useState(false)
  // Which sources to show first, when something led to them.
  const [careGroup, setCareGroup] = useState<'never' | 'quiet' | 'broken' | undefined>()
  const [menu, setMenu] = useState(false)
  // Why these are the ones of today, once asked.
  const [asksWhy, setAsksWhy] = useState(false)
  // The AI may take its time to choose five more.
  const [moreComing, setMoreComing] = useState(false)
  // Adding a source: a site, the newsletters of the mailbox, or an address to look at at once (a shared page).
  const [saving, setSaving] = useState<Brought | null>(null)
  const [adding, setAdding] = useState<false | 'site' | 'mail' | { address: string } | { subject: Starter }>(false)
  // The subject to mute, from a search, while its dialog is open.
  const [muting, setMuting] = useState<string>()
  // The collection whose feed is open.
  const [sharing, setSharing] = useState('')
  // The watcher dialog: a new watcher, with its words when they are known, or the one to change.
  const [editing, setEditing] = useState<{ watcher?: Watcher; words?: string; web?: boolean; entity?: Entity } | null>(
    null,
  )
  // The front page being made or changed.
  const [drafting, setDrafting] = useState<Drafted | null>(null)
  // The article being dragged; and the one a new collection is being named for.
  const [held, setHeld] = useState<{ item: Item } | null>(null)
  const [naming, setNaming] = useState<Item | null>(null)
  // "Mark all read" waits for a yes, which says how many.
  const [marking, setMarking] = useState<'read' | 'heard'>()
  const [keysShown, setKeysShown] = useState(false)
  const [commanding, setCommanding] = useState(false)
  const [aiReady, setAIReady] = useState(false)
  const listRef = useRef<HTMLUListElement>(null)
  // The page of Today, which scrolls by itself on a computer.
  const todayRef = useRef<HTMLDivElement>(null)
  const addressRef = useRef<HTMLInputElement>(null)
  const pageRef = useRef<HTMLDivElement>(null)

  // An article to open from the address: when the reader opens, or when a notification is touched while it is open. The
  // source of an address is the place it opens on (placeAt), and one to go to later.
  useEffect(() => {
    const look = () => {
      const id = takeItem()
      if (!id) return
      api.item(id).then(
        (r) => void show(r.item),
        () => setProblem(words.offline),
      )
    }
    const later = () => {
      look()
      const source = takeSource()
      if (source) setPlace({ show: 'all', source })
    }
    look()
    addEventListener('popstate', later)
    return () => removeEventListener('popstate', later)
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  // The notification of an article goes once it is open.
  const openId = open?.id
  useEffect(() => {
    if (openId) clearShown(articleTag(openId)).catch(() => {}) // it stays until touched
  }, [openId])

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

  // A list just opened is as the server is now: so are the counts beside it.
  const { recount } = followed
  useEffect(recount, [place, recount])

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

  /** Why something was not done; a session that is over leads to signing in. */
  const failed = useCallback(
    (e: unknown): string => {
      if (e instanceof Refusal && e.status === 401) onOut()
      return e instanceof Refusal && e.message ? e.message : words.offline
    },
    [onOut, words.offline],
  )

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
    const collection = !to.kept && !to.about && to.category
    if (collection && collection !== '-') {
      if (instead) history.replaceState(null, '', '/')
      return setPlace({ show: 'all', label: collection })
    }
    setOpen(null)
    setMemory(to, instead)
  }

  /** Opens a part of the library, narrowed or not; what was searched in it is over. */
  function openLibrary(to: Tab = 'recent', by: Narrow = {}) {
    setMenu(false)
    setOpen(null)
    library.setTyped('')
    if (under === '/library' && tab === to) void library.reload()
    setLibrary(to, false, by)
    window.scrollTo({ top: 0 })
  }

  /** Opens the page of a podcast; the first one of the podcasts without an id. */
  function openPodcast(id = '', instead?: boolean) {
    setMenu(false)
    setOpen(null)
    podcasts.setTyped(undefined)
    setPodcast(id, instead)
    window.scrollTo({ top: 0 })
  }

  /** Opens a page the person made. */
  function openFront(id: string) {
    setMenu(false)
    setOpen(null)
    if (under === '/fronts' && frontAt === id) void front.reload()
    setFront(id)
    window.scrollTo({ top: 0 })
  }

  function newFront(draft: Drafted = { ...noDraws, name: '' }) {
    setMenu(false)
    setDrafting(draft)
  }

  function frontSaved(f: Front) {
    setDrafting(null)
    setFronts((all) => (all.some((x) => x.id === f.id) ? all.map((x) => (x.id === f.id ? f : x)) : [...all, f]))
    openFront(f.id)
  }

  /** Removes a page; taken back, it is made again as it was. */
  async function removeFront(f: Front) {
    try {
      await api.removeFront(f.id)
    } catch (e) {
      return setProblem(failed(e))
    }
    setFronts((all) => all.filter((x) => x.id !== f.id))
    setPlace({ show: 'unread' })
    list.setUndo({
      text: words.fronts.removed(f.name),
      run: () => {
        list.setUndo(null)
        api.addFront({ ...drawsOf(f), name: f.name }).then(frontSaved, (e) => setProblem(failed(e)))
      },
    })
  }

  /** The thumb on an article of a front page; refused, it leaves the page. */
  async function correctOnFront(item: Item, more: boolean) {
    const again = item.said === more
    await list.correct(item, more)
    if (!more && !again)
      list.setUndo({
        text: words.fronts.dropped,
        run: () => {
          list.setUndo(null)
          api.uncorrect(item.id).then(front.reload, () => setProblem(words.offline))
        },
      })
    await front.reload()
  }

  /** Opens the page of a name, over an article too: Back is at the article again. */
  function openName(id: number, instead?: boolean) {
    setMenu(false)
    setOpen(null)
    setName(id, instead)
  }

  /** The podcast a list would be of; its folder's, when it holds nothing else: the first page of the podcasts. A source
   * with no item yet (no last) says nothing of what its folder holds. */
  function podcastOf(p: Place): string | undefined {
    if (p.source) return shows.find((s) => s.id === p.source)?.id
    const inside = p.folder ? sources.filter((s) => s.folder === p.folder && (s.podcast || s.last)) : []
    return inside.length > 0 && inside.every((s) => s.podcast) ? '' : undefined
  }

  // A podcast just followed, or named in the address, is known to be one only once the sources are read.
  const strayed = under || remembered || settings || openID ? undefined : podcastOf(place)
  useEffect(() => {
    if (strayed === undefined) return
    // The list under the page is today's, so that Back does not come here again.
    // oxlint-disable-next-line react/set-state-in-effect
    setPlaceOnly({ show: 'unread' })
    openPodcast(strayed, true)
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [strayed])

  function setPlace(p: Place) {
    const podcast = podcastOf(p)
    if (podcast !== undefined) return openPodcast(podcast)
    setPage(null)
    setPlaceOnly(p)
    cameFrom.current = 0
    setOpen(null)
    setMenu(false)
  }

  /** Goes to a place named somewhere: a source or a folder shows what the person chose for it. */
  function visit(p: Place) {
    const show =
      (p.source && sources.find((s) => s.id === p.source)?.show) || (p.folder && followed.shows[p.folder]) || p.show
    setPlace({ ...p, show })
  }

  /** Changes what the list shows; a source and a folder remember it. */
  function showIn(p: Place) {
    const { source, folder, show } = p
    if (source || folder) {
      if (source) setSources((list) => list.map((s) => (s.id === source ? { ...s, show } : s)))
      else followed.setShows((all) => ({ ...all, [folder!]: show }))
      api.setListOrder({ source, folder, show }).catch(() => setProblem(words.offline))
    }
    setPlace(p)
  }

  /** Puts the folders and the sources in the person's order: at once here, then on the server. */
  function arrange(to: Arranged[]) {
    if (to.length) setSources((list) => inOrder(list, to))
    api.arrange(to.filter((f) => f.folder || f.sources.length)).then(
      (r) => setSources(r.sources),
      () => {
        setProblem(words.offline)
        void followed.reload()
      },
    )
  }

  // A watcher is born from a search: it keeps the words searched.
  async function watch(q: string) {
    try {
      const { watcher } = await api.addWatcher({ name: viewName(words, q), words: q.trim() })
      setWatchers((list) => [...list, watcher])
      setPlace({ show: 'all', watcher })
    } catch (err) {
      setProblem(err instanceof Refusal && err.message ? err.message : words.offline)
    }
  }

  /** Has a source tell every new article to the person's devices, or no more. */
  async function notifySource(s: Source, on: boolean) {
    const asked = on ? allowToo(words) : undefined // at once: a browser asks only on a click
    const said = (text: string, stay?: number) =>
      list.setUndo({
        text,
        stay,
        run: () => {
          list.setUndo(null)
          void notifySource(s, !on)
        },
      })
    try {
      setSources((await api.changeSources([s.id], { notify: on })).sources)
      said(on ? words.notifyNow(s.name) : words.notifyNoMore(s.name))
      const not = await asked
      if (not) said(not, 15_000)
    } catch (err) {
      list.setUndo({
        text: err instanceof Refusal && err.message ? err.message : words.offline,
        run: () => list.setUndo(null),
      })
    }
  }

  // Sources just followed are read in the background: their articles are looked for until they had the time to come.
  const [arriving, setArriving] = useState(false)
  const reloadList = useRef(list.reload)
  useEffect(() => {
    reloadList.current = list.reload
  })

  useEffect(() => {
    if (!arriving) return
    let times = 0
    const t = setInterval(() => {
      void Promise.all([reloadList.current(), reloadFollowed()])
      if (++times === 8) setArriving(false)
    }, 1500)
    return () => clearInterval(t)
  }, [arriving, reloadFollowed])

  // The watcher shown, as it is now. While it looks on the web it is asked again, and then what it found is listed.
  const watcherHere = place.watcher && (watchers.find((w) => w.id === place.watcher!.id) ?? place.watcher)
  const looking = !!watcherHere?.webNow
  useEffect(() => {
    if (!looking) return
    const t = setInterval(
      () =>
        api.watchers().then(
          (r) => setWatchers(r.watchers),
          () => {},
        ),
      3000,
    )
    return () => {
      clearInterval(t)
      setPlaceOnly((p) => (p.watcher ? { ...p } : p))
    }
  }, [looking, setWatchers])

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
    const set = (within: boolean) => {
      const change = (i: Item) =>
        i.id !== item.id
          ? i
          : {
              ...i,
              labels: within ? [...new Set([...i.labels, label])].sort() : i.labels.filter((l) => !isIn(l, label)),
              keptIn: !within && i.keptIn && isIn(i.keptIn, label) ? undefined : i.keptIn,
              aiLabels: i.aiLabels?.filter((l) => (within ? l.label !== label : !isIn(l.label, label))),
            }
      setItems((list) => list.map(change))
      setOpen((o) => (o ? change(o) : o))
      setExplore((e) => e && inExplore(e, (list) => list.map(change)))
      podcasts.change((list) => list.map(change))
      front.change((list) => list.map(change))
      setNames((all) => inNames(all, (list) => list.map(change)))
    }
    set(on)
    try {
      await api.label(item.id, label, on)
    } catch (err) {
      // As it was, with what was below it too.
      const was = (i: Item) =>
        i.id === item.id ? { ...i, labels: item.labels, keptIn: item.keptIn, aiLabels: item.aiLabels } : i
      setItems((list) => list.map(was))
      setOpen((o) => (o ? was(o) : o))
      setExplore((e) => e && inExplore(e, (list) => list.map(was)))
      podcasts.change((list) => list.map(was))
      front.change((list) => list.map(was))
      setNames((all) => inNames(all, (list) => list.map(was)))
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

  const heardIn = (folder: string): Marked => ({
    title: folder,
    folder,
    count: episodesIn(sources.filter((s) => s.folder === folder)),
  })

  function countUnread(of: Item, by: number) {
    const add = (n = 0) => Math.max(0, n + by)
    setSources((list) =>
      list.map((s) =>
        s.id === of.sourceId
          ? { ...s, unread: add(s.unread), episodes: isEpisode(of) ? add(s.episodes) : s.episodes }
          : s,
      ),
    )
  }

  // What the person goes through in the time they have.
  const { sitting: timely, run } = useSitting()

  /** Changes an article everywhere it is shown; not in the list when it is told apart (list.decided). */
  function put(item: Item, change: Partial<Item>, inList = true) {
    const set = (i: Item) => {
      if (i.id === item.id) return { ...i, ...change }
      return change.read === undefined ? i : withVersionRead(i, item.id, change.read)
    }
    const all = (list: Item[]) => list.map(set)
    if (inList) setItems(all)
    list.changeWaiting(all)
    setExplore((e) => e && inExplore(e, all))
    podcasts.change(all)
    front.change(all)
    setNames((was) => inNames(was, all))
    library.setItems(all)
    timely?.change(all)
    article.changeSimilar(all)
    setOpen((o) => (o ? set(o) : o))
    // What is read or put off is not among the unread.
    const counts = (i: Item) => Number(!i.read && !putOff(i))
    const by = counts({ ...item, ...change }) - counts(item)
    if (by) countUnread(item, by)
  }

  /** Where an article is now, as told to the server; without it, what was read is told later. */
  function tell(id: number, state: State, change: Parameters<typeof api.setItem>[1]) {
    api.setItem(id, change).catch((err) => readOffline(id, state, err) || setProblem(words.offline))
  }

  /** The end of an article was reached, or the person says that it is read, or is not. */
  function patch(id: number, { read }: Pick<Item, 'read'>) {
    const item =
      open?.id === id
        ? open
        : [
            ...items,
            ...library.items,
            ...podcasts.items,
            ...front.items,
            ...(run?.pieces ?? []).map((p) => p.item),
          ].find((i) => i.id === id)
    const state = read ? 'read' : 'started'
    if (item) put(item, moved(state))
    tell(id, state, { state })
  }

  /** Shows where the person is in an episode or an article, as the player told the server. */
  function heard(id: number, at: Got) {
    const got = 'place' in at ? { place: at.place } : { position: at.finished ? undefined : at.position }
    const set = (i: Item) => (i.id === id ? { ...i, ...got } : i)
    setItems((list) => list.map(set))
    podcasts.change((list) => list.map(set))
    setNames((all) => inNames(all, (list) => list.map(set)))
    setOpen((o) => (o ? set(o) : o))
    if (at.finished) patch(id, { read: true })
  }

  const { failed: unqueued, items: queued, queue } = useQueue()
  useEffect(() => {
    // oxlint-disable-next-line react/set-state-in-effect
    if (unqueued) setProblem(words.offline)
  }, [unqueued, words.offline, setProblem])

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
    if (wanted === 'queue') return openPodcast(queueAt)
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

  const dropping = useBrought(demo, setSaving)

  /** A page just saved is the first of those to read: there it is seen. */
  function savedPage() {
    setSaving(null)
    setShared(null)
    setOpen(null)
    openLibrary('toread')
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
    const change: Partial<Item> = until
      ? moved('later', until)
      : { later: undefined, state: stateOf(item) === 'later' ? 'new' : stateOf(item) }
    // Put off, it is still to read, also when it was opened before.
    list.decided(
      item,
      text,
      change,
      () => {
        put({ ...item, ...change }, asIt(item, change), false)
        tell(item.id, stateOf(item), backTo(item))
      },
      until ? () => (isEpisode(item) ? openPodcast() : openLibrary('toread')) : undefined,
    )
    put(item, change, false)
    api.setItem(item.id, { later: until }).then(
      () => refreshCopy(20_000),
      () => setProblem(words.offline),
    )
  }

  /** Says that an article is as if never opened, and can be undone for a while. */
  function renew(item: Item) {
    const change = moved('new')
    put(item, change)
    tell(item.id, 'new', { state: 'new' })
    list.setUndo({
      text: words.library.moved.new,
      run: () => {
        list.setUndo(null)
        put({ ...item, ...change }, asIt(item, change))
        tell(item.id, stateOf(item), backTo(item))
      },
    })
    refreshCopy(20_000)
  }

  function skip(item: Item) {
    if (stateOf(item) === 'skipped') return renew(item)
    if (item.read) return
    const state = stateOf(item) === 'started' ? 'read' : 'skipped'
    const change = moved(state)
    list.decided(item, words.skipped, change, () => {
      put({ ...item, ...change }, asIt(item, change), false)
      tell(item.id, stateOf(item), backTo(item))
    })
    put(item, change, false)
    tell(item.id, state, { read: true })
  }

  /** The person says that they read an article or heard an episode, which leaves the player, what is lined up and the
   * first page of the podcasts, and would start over. Of one that was, that it was not. */
  function finish(item: Item) {
    if (stateOf(item) === 'read') return renew(item)
    const episode = isEpisode(item)
    // Its last word on where it is comes before ours.
    if (player?.shown().now?.item.id === item.id) player.close()
    const lined = queued.some((i) => i.id === item.id)
    if (lined) queue?.leave(item.id)
    const change = { ...moved('read'), ...(episode && { position: undefined }) }
    list.decided(item, episode ? words.heard : words.library.moved.read, change, () => {
      put({ ...item, ...change }, asIt(item, change), false)
      tell(item.id, stateOf(item), backTo(item))
      if (lined) queue?.add([item])
    })
    put(item, change, false)
    tell(item.id, 'read', { state: 'read', ...(episode && { position: 0 }) })
    refreshCopy(20_000)
  }

  /** A pull on a phone: the sources are asked for what is new, then the list and the counts are read again. */
  async function pulled() {
    await api.refreshAll().catch(() => undefined)
    await new Promise((r) => setTimeout(r, 1500))
    await Promise.all([list.reload(), followed.reload()]).catch(() => setProblem(words.offline))
  }

  /** Keeps an article, and says so in the list and the page; gives the kept id. */
  async function keep(item: Item): Promise<number> {
    if (item.kept) return item.kept
    const { kept } = await api.keep(item.id)
    put(item, { kept: kept.id })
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
    else if (kind === 'memory') void remember(item)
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

  /** Keeps an article, and says where to find it; one kept already stays as it is. */
  async function remember(item: Item) {
    if (item.kept) return
    try {
      const kept = await keep(item)
      list.setUndo({
        text: words.kept,
        go: () => {
          setOpen(null)
          void goKept(kept)
        },
        run: () => {
          list.setUndo(null)
          api.forget(kept).then(
            () => notKept(item.id),
            () => setProblem(words.offline),
          )
        },
      })
    } catch {
      setProblem(words.offline)
    }
  }

  /** Says in the list and the page that an article is out of the memory. */
  // It stays in the collections it was in.
  const notKept = (id: number) => patchKept(id, { kept: undefined, keptIn: undefined })
  /** The collections of something kept are those of its article. */
  function placedIn(id: number, collections: string[]) {
    patchKept(id, { labels: collections })
    api.labels().then(
      (r) => setLabels(r.labels),
      () => setProblem(words.offline),
    )
  }
  /** Says in the list and the page what changed of what is kept. */
  function patchKept(id: number, to: Partial<Item>) {
    const none = (i: Item) => (i.id === id ? { ...i, ...to } : i)
    setItems((l) => l.map(none))
    library.setItems((l) => l.map(none))
    front.change((l) => l.map(none))
    setOpen((o) => (o ? none(o) : o))
  }

  /** The ways to an article's whole text and back; the demo does not read pages, and what changed in one is whole. */
  const pageWays = (id: number, source: string) => ({
    onPage: demo || sources.some((s) => s.id === source && s.watch) ? undefined : () => void article.takePage(id),
    onFeed: () => void article.leavePage(id),
  })

  /** Keeps the open article. */
  function keepOpen(item: Item) {
    void keep(item).then(
      () => feel('success'),
      () => article.setProblem(words.offline),
    )
  }

  async function show(item: Item) {
    setPeek(null)
    selection.end()
    if (!open) cameFrom.current = window.scrollY
    article.show(item)
    if (item.edited) put(item, { edited: undefined }) // seen: its row does not say it any more
    window.scrollTo({ top: 0 }) // on a phone the article replaces the list
    // Opened is not read: its end is, or the person says so (ArticleView).
    if (!item.read || stateOf(item) === 'skipped') put(item, moved('started'))
    try {
      await article.fill(item.id)
    } catch {
      article.setProblem(navigator.onLine ? words.offline : words.notOnDevice)
    }
  }

  async function nextFive() {
    try {
      // After days away the next best of them, not the newest, while any are left.
      if (away?.rest) {
        setMoreComing(true)
        await list.chooseAgain()
      }
      // None left after all: the counts are read again, and the page says that this was everything.
      else if (!(await list.nextFive())) return await followed.reload()
    } catch {
      setProblem(words.offline)
      return
    } finally {
      setMoreComing(false)
    }
    listRef.current?.scrollTo?.({ top: 0 })
    todayRef.current?.scrollTo?.({ top: 0 })
    window.scrollTo({ top: 0 })
  }

  async function markAll({ source, folder }: Marked) {
    const episodes = marking === 'heard'
    setMarking(undefined)
    const upTo = podcastShown ? podcasts.show?.upTo : page === '/podcasts' ? podcasts.area?.fresh.upTo : list.upTo
    try {
      await api.markRead({ source, folder, upTo: upTo ?? 0, ...(episodes && !source && { episodes }) })
      await Promise.all([podcasts.reload(), list.reload(), followed.reload()])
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
      // A collection with an order of its own goes back to it.
      const own = !!place.label && order === 'newest'
      setPlaceOnly((p) => ({ ...p, order: source || folder || own ? undefined : order }))
      listRef.current?.scrollTo?.({ top: 0 })
    } catch {
      setProblem(words.offline)
    }
  }

  /** Turns the list of the podcast shown, which remembers it. */
  async function turnPodcast(source: string) {
    const order = podcasts.show?.order === 'oldest' ? 'newest' : 'oldest'
    try {
      await api.setListOrder({ source, order })
      await podcasts.reload()
    } catch {
      setProblem(words.offline)
    }
  }

  const collections = labels.map((l) => l.label)
  useEffect(() => setCollectionHues(labels), [labels])
  const covers = useCovers(under === '/collections' && !over, labels)
  const shaping = useShaping({
    words,
    labels,
    setLabels,
    onUndo: list.setUndo,
    onFailed: (e) => setProblem(failed(e)),
    onMoved: (from, to) => {
      // The list of what was renamed, joined or put inside another is that of where it is now.
      if (place.label && isIn(place.label, from) && !under) {
        if (to) setPlace({ ...place, label: to + place.label.slice(from.length) })
        else openPage('/collections')
      } else void list.reload()
      void followed.reload()
    },
  })
  const currentSource = place.source ? sources.find((s) => s.id === place.source) : undefined
  const title = placeTitle(words, place, currentSource, byDate)
  const count = currentSource
    ? currentSource.unread
    : place.folder
      ? articlesIn(sources.filter((s) => s.folder === place.folder))
      : plain(place)
        ? articlesIn(sources)
        : 0
  // The episodes that can be marked heard here: of the podcast shown, of the folder, or of every podcast and of each folder.
  const everyEpisode = episodesIn(sources)
  const toHear: Marked[] = podcastShown
    ? [{ title: podcastShown.name, count: podcastShown.unread, source: podcastShown.id }]
    : page === '/podcasts'
      ? [
          { title: words.podcasts, count: everyEpisode },
          ...folders.map(heardIn).filter((f) => f.count > 0 && f.count < everyEpisode),
        ]
      : place.folder
        ? [heardIn(place.folder)]
        : []
  // Unread beyond those in view: what "the rest stays here" counts.
  const unreadShown = shown.filter((i) => !i.read && !putOff(i)).length
  const rest = paced ? Math.max(0, count - unreadShown) : 0
  // "Done, or keep going?" comes once the five are gone through: each opened, put off or skipped.
  const through = shown.every((i) => !waits(i))
  // Today is a page of its own, which ends by itself; the other lists to read stop when the person says so.
  const onToday = isToday(place) && !byDate
  const resting = paced && enough && items.length > 0 && !onToday
  // A list by date says which day, or month, its rows are of; a collection in its own order is not by date.
  const byDay = list.order !== 'own' && !onToday

  // What a collection holds beside articles.
  // Going back over a few highlights of it.
  const [sitting, setSitting] = useState<string>()
  const pagesIn = usePagesIn(place.label, !!under || !!remembered || !!open)

  // The list whose articles can be chosen, to decide on many at once: that of a place, or a part of the library.
  const inLists = !memory && !page && !over && !laid && !onToday
  const chooseIn: Listed | undefined = inLists
    ? place
    : page === '/library' && !over
      ? library.q || tab !== 'kept'
        ? library.of
        : undefined
      : undefined
  const listed = inLists ? items : library.items
  const selection = useSelection(JSON.stringify(chooseIn ?? null))
  const canSelect = !!chooseIn && listed.length > 0 && !resting
  const [changing, setChanging] = useState(false)
  // Things kept are being chosen in the memory, whose bar is where the tabs are.
  const [choosingKept, setChoosingKept] = useState(false)
  // What the person files with a key: an article, or all those chosen.
  const [filing, setFiling] = useState<number | 'chosen'>()
  // Why the last thing asked about many was not done.
  const [refused, setRefused] = useState('')
  /** Begins choosing, or ends it. */
  function select(item?: Item) {
    if (!canSelect) return
    selection.start(item?.id)
    setRefused('')
    feel('selection')
    // What was in the rows is gone, so that they moved.
    if (item)
      requestAnimationFrame(() =>
        document.querySelector(`[data-id="${item.id}"]`)?.scrollIntoView?.({ block: 'nearest' }),
      )
  }
  function pick(item: Item, range: boolean) {
    selection.press(
      item.id,
      (inLists ? shown : library.items).map((i) => i.id),
      range,
    )
    feel('selection')
  }
  /** Chooses everything the list holds, also what is not on the screen, or all there is in it from a source. */
  async function pickAll(source?: string) {
    if (!chooseIn) return
    setChanging(true)
    setRefused('')
    try {
      selection.add((await api.itemIds({ ...chooseIn, ...(source && { source }) })).ids)
    } catch (e) {
      setRefused(failed(e))
    } finally {
      setChanging(false)
    }
  }
  const readAgain = () => Promise.all([inLists ? list.reload() : library.reload(), followed.reload(), queue?.load()])
  /** Makes one change to all those chosen, which can be taken back for a while. */
  async function change(bulk: Bulk): Promise<boolean> {
    const ids = [...selection.ids]
    if (!ids.length || changing) return false
    // Its last word on where it is comes before ours.
    if (bulk.do === 'read' && ids.includes(player?.shown().now?.item.id ?? -1)) player?.close()
    setChanging(true)
    setRefused('')
    let done
    try {
      const until = bulk.do === 'later' && bulk.until !== 'someday' ? bulk.until : undefined
      done = await api.bulk({ ids, ...bulk, until })
    } catch (e) {
      setRefused(failed(e))
      return false
    } finally {
      setChanging(false)
    }
    selection.end()
    const { changed, kept, undo } = done
    if (!undo) return true
    const here = listed.filter((i) => selection.ids.has(i.id))
    here.forEach((i) => put(i, changedBy(bulk, i, kept)))
    if (inLists) {
      // As after one decision, what no longer belongs to the list leaves it.
      const leaves =
        (place.show === 'unread' && ['read', 'later', 'skip'].includes(bulk.do)) ||
        (bulk.do === 'unlabel' && place.label === bulk.label)
      if (leaves) setItems((l) => l.filter((i) => !selection.ids.has(i.id)))
      // What is not on the screen changed too, or nothing is left on it: the list is read again.
      if (here.length < ids.length || (leaves && here.length === items.length)) void list.reload()
    }
    void followed.reload()
    if (bulk.do === 'read') void queue?.load()
    refreshCopy(20_000)
    feel('success')
    const w = words.many
    list.setUndo({
      text: bulk.do === 'label' || bulk.do === 'unlabel' ? w[bulk.do](changed, bulk.label) : w[bulk.do](changed),
      stay: 12_000, // it may be about hundreds
      go:
        bulk.do === 'later'
          ? () => openLibrary('toread')
          : bulk.do === 'keep'
            ? () => openLibrary('kept')
            : bulk.do === 'label'
              ? () => setPlace({ show: 'all', label: bulk.label })
              : undefined,
      run: () => {
        list.setUndo(null)
        api.undoBulk(undo).then(
          () => void readAgain(),
          (e) => setProblem(failed(e)),
        )
      },
    })
    return true
  }
  /** Skips what else came in while the person was away, which can be taken back for a while. */
  async function skipRest() {
    // Today is a list too, whatever is over it.
    const again = () => void Promise.all([list.reload(), followed.reload()])
    try {
      const { changed, undo } = await api.skipRest()
      again()
      feel('success')
      list.setUndo({
        text: words.many.skip(changed),
        stay: 12_000,
        run: () => {
          list.setUndo(null)
          if (undo) api.undoBulk(undo).then(again, (e) => setProblem(failed(e)))
        },
      })
    } catch (e) {
      setProblem(failed(e))
    }
  }
  /** What a card can decide where many can be chosen. */
  const choosing = (item: Item): Decide => ({
    ...deciding(item),
    ...(selection.on
      ? { selected: peek === item.id, picked: selection.ids.has(item.id), onPick: pick }
      : { onSelect: canSelect ? select : undefined }),
  })
  const selectIt = canSelect ? { on: selection.on, run: () => (selection.on ? selection.end() : select()) } : undefined
  const chosenFrom = [...new Map(listed.filter((i) => selection.ids.has(i.id)).map((i) => [i.sourceId, i.source]))].map(
    ([id, name]) => ({ id, name }),
  )
  const selectionBar = selection.on && canSelect && (
    <SelectionBar
      words={words}
      lang={lang}
      ids={selection.ids}
      items={listed}
      collections={collections}
      sources={inLists && place.source ? [] : chosenFrom.slice(0, 4)}
      busy={changing}
      problem={refused}
      onAll={(source) => void pickAll(source)}
      onDo={change}
      onDone={selection.end}
    />
  )

  // What each key does here (keys/shortcuts.ts has them all). On a page of its own (the memory, the sources…) there is no
  // list to move in.
  const inLibrary = under === '/library' && (!!open || !library.typed.trim() || library.loaded)
  const scope =
    memory || (page && page !== '/library') || settings ? 'everywhere' : open && !selection.on ? 'article' : 'list'
  const around = inLibrary ? library.items : open && under === '/fronts' ? front.items : laid ? [] : shown
  const at = rowOf(around, open?.id ?? peek)
  const peeked = open && !selection.on ? undefined : around[at]
  // After the last of five at a time, the list goes on with the rest: who reads on does not come back to ask for it.
  const following =
    at < 0
      ? undefined
      : (around[at + 1] ?? (inLibrary || laid || onToday ? undefined : items[rowOf(items, open?.id) + 1]))
  const before = at > 0 ? around[at - 1] : undefined
  /** Opens the next article, or the one before, which leaves the open one as it is. */
  function step(to: Item | undefined, on: boolean) {
    if (!to || !open) return false
    if (on && looks?.readOnNext && !open.read && !putOff(open) && !isEpisode(open)) patch(open.id, { read: true })
    void show(to)
  }
  const filed = open?.id === filing ? open : around.find((i) => i.id === filing)
  /** Marks the article a person is on, read or not, and goes on to the next: open when it was, else its row. */
  function mark(item: Item, read: boolean) {
    if (item.read !== read) patch(item.id, { read })
    const after = open ? following : around[at + 1]
    if (at < 0 || !after) return
    if (open) void show(after)
    else setPeek(after.id)
  }
  // Going from one article to the next, the rest of a long list is there before its end; each part is asked for once.
  const goingOn = inLibrary ? library : laid || onToday ? undefined : list
  const nearEnd = !!open && !!goingOn?.hasMore && rowOf(goingOn.items, open.id) >= Math.max(0, goingOn.items.length - 3)
  const askedAt = useRef(0)
  useEffect(() => {
    if (!nearEnd || !goingOn || askedAt.current === goingOn.items.length) return
    askedAt.current = goingOn.items.length
    goingOn.more().catch(() => {}) // the list says so when it is looked at
  }, [nearEnd, goingOn])
  useKeys(scope, {
    commands: () => setCommanding(true),
    search: () => search(),
    sidebar: () => setColumns({ strip: !columns.strip }),
    columns: () => setColumns({ one: !columns.one }),
    help: () => setKeysShown(true),
    undo: () => (list.undo ? list.undo.run() : false),
    goToday: () => goHome('today'),
    goPodcasts: () => goHome('podcasts'),
    goLibrary: () => goHome('library'),
    goKept: () => openLibrary('kept'),
    goCollections: () => goHome('collections'),
    goGalaxy: () => goHome('galaxy'),
    goTables: () => goHome('tables'),
    goAtlas: () => openPage('/atlas'),
    goTime: () => openPage('/time'),
    goExplore: () => goHome('explore'),
    goSettings: () => go({ view: 'settings' }),
    // Deciding in the list: the keys move between rows, and act on the one they are on.
    next: () => (around[at + 1] ? setPeek(around[at + 1].id) : false),
    previous: () => (at > 0 ? setPeek(around[at - 1].id) : false),
    ...(selection.on
      ? {
          open: () => (peeked ? pick(peeked, false) : false),
          select: () => (peeked ? pick(peeked, false) : false),
          later: () => void change({ do: 'later', until: 'someday' }),
          skip: () => void change({ do: 'skip' }),
          readRow: () => void change({ do: 'read' }),
          file: () => (selection.ids.size ? setFiling('chosen') : false),
          leave: selection.end,
        }
      : {
          open: () => (peeked ? void show(peeked) : false),
          select: () => (canSelect ? select(peeked) : false),
          later: () => (peeked ? later(peeked, 'someday') : false),
          skip: () => (peeked ? skip(peeked) : false),
          file: () => (peeked ? setFiling(peeked.id) : false),
          leave: () => (peeked ? setPeek(null) : false),
          readNext: () => (peeked ? mark(peeked, true) : false),
          unreadNext: () => (peeked ? mark(peeked, false) : false),
          readRow: () => (peeked ? patch(peeked.id, { read: !peeked.read }) : false),
        }),
    nextArticle: () => step(following, true),
    previousArticle: () => step(before, false),
    markRead: () => (open ? patch(open.id, { read: !open.read }) : false),
    readOn: () => (open ? mark(open, true) : false),
    unreadOn: () => (open ? mark(open, false) : false),
    whole: () => {
      const turn = open && pageTurn(open, article.page, pageWays(open.id, open.sourceId))
      return turn ? turn() : false
    },
    keep: () => (open && !open.kept ? keepOpen(open) : false),
    fileIt: () => (open ? setFiling(open.id) : false),
    original: () => {
      const url = open && originalOf(open)
      if (!url) return false
      window.open(url, '_blank', 'noopener,noreferrer')
    },
    close: () => article.close(),
  })

  useEffect(() => {
    const id = open?.id ?? peek
    if (id) document.querySelectorAll(`[data-id="${id}"]`).forEach((row) => row.scrollIntoView?.({ block: 'nearest' }))
  }, [open, peek])

  // The five of today, while the five in view are today's: shown as their own small edition.
  const fiveView = onToday && !!today && today.picks.length > 0 && batch.join() === today.picks.map((x) => x.id).join()
  // On a day that brought fewer than five, what waits under To read goes on after them.
  // Back after days away: the five are of all of them.
  const away = fiveView ? today.away : undefined
  const waiting = (onToday && (fiveView || items.length === 0) && today?.waiting) || nothing
  // Nothing to list, and nothing that says why: the empty list does.
  const empty =
    list.loaded &&
    items.length === 0 &&
    waiting.length === 0 &&
    rest === 0 &&
    pagesIn.known &&
    pagesIn.pages.length === 0
  // Who follows nothing is asked for a first site, in place of the list to read.
  const first = empty && followed.known && sources.length === 0 && plain(place) && place.show === 'unread' && !open
  const canMarkAll =
    (place.show === 'unread' || (plain(place) && place.show === 'all')) &&
    !place.label &&
    !place.entity &&
    items.length > 0 &&
    count > 0

  // Next after the open article: the next of those in view (the five first) not yet read nor put off, then any.
  function nextAfter(it: Item): Item | undefined {
    // After something to hear, nothing to read.
    if (under === '/podcasts' || under === '/tidy' || remembered || isEpisode(it)) return undefined
    if (under === '/library') {
      const at = library.items.findIndex((i) => i.id === it.id)
      return tab === 'toread' && !library.q ? library.items.slice(at + 1).find((i) => !i.read) : undefined
    }
    if (under === '/time') return undefined // ArticleView has what comes after (inTime)
    const left = (i: Item) => i.id !== it.id && waits(i)
    if (under === '/fronts') return front.items.find(left)
    if (under === '/explore') return explore?.shelves.flatMap((s) => s.items).find(left)
    const at = rowOf(shown, it.id)
    return shown.slice(at + 1).find(left) ?? shown.find(left) ?? items.find(left)
  }
  // The open article is what one is at in the time they have: it leads to what comes after it, without going back.
  const inTime = under === '/time' && !!open && run?.pieces[run.at]?.item.id === open.id ? run : undefined
  function onFromPiece(done: boolean) {
    timely?.next(done)
    const after = inTime?.pieces[inTime.at + 1]
    if (after?.as === 'read') void show(after.item)
    else article.close()
  }
  // Today's own page, unless there is nothing at all to show.
  const todayPage = onToday && (items.length > 0 || waiting.length > 0)
  // From Today an article always has the whole window; from a list, unless the person wants the two side by side.
  const whole = columns.one || onToday || laid
  /** Searches the web for sites about a subject, in Explore. */
  function findSites(about: string) {
    setAdding(false)
    openPage('/explore')
    void discover.search(about.trim())
  }
  /** What a card of the list can decide. */
  const deciding = (item: Item): Decide => ({
    selected: peek === item.id && !open,
    leaving: list.leaving[item.id],
    collections,
    onLater: later,
    // Out of the collection looked at, its card goes, with a way back.
    onCollect: (it, c, on) => (!on && place.label === c ? collect(it, c) : setLabel(it, c, on)),
    onSkip: skip,
    onRead: finish,
    onKeep: (it) => (it.kept ? goMemory({ category: it.labels[0] ?? '-' }) : void remember(it)),
    memory: {
      demo,
      onForgotten: (it) => notKept(it.id),
      onPlaced: (it, collections) => placedIn(it.id, collections),
      onProblem: setProblem,
      onOpen: (it) => void show(it),
    },
    onGrab: grab,
  })
  /** What a card of Explore can decide: gone at once, as it is nowhere else on the page. */
  const exploring = (item: Item): Decide => {
    const gone = (it: Item) => {
      setExplore((e) => e && inExplore(e, (list) => list.filter((i) => i.id !== it.id)))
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
      onRead: (it) => {
        finish(it)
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
    if (isEpisode(it)) put(it, { position: undefined })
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
  // What Read has to ask: over a list, or before the end of Today. Not in a collection, which it is never about.
  const notes = looks?.suggestions !== false && !place.label && (
    <>
      {paced && !resting && list.proposal && (
        <ProposalNote words={words} proposal={list.proposal} onAnswer={(p, yes) => void list.answerProposal(p, yes)} />
      )}
      {suggestions[0] && !(paced && !resting && list.proposal) && (
        <SuggestionNote words={words} suggestion={suggestions[0]} onAdopt={(g) => void adopt(g)} onDecline={decline} />
      )}
    </>
  )
  // Reading, an article has the window to itself: the sidebar and the list are gone until it is closed.
  const reading = !!open && whole && !memory && !page && !over
  // Which of the places always at hand what is shown belongs to: the memory is part of the
  // library, and whatever else is not Today is part of Explore.
  const home: Home | undefined = over
    ? undefined
    : page === '/library' || memory
      ? 'library'
      : collectionsPage || page === '/tidy'
        ? 'collections'
        : galaxyPage
          ? 'galaxy'
          : page === '/podcasts'
            ? 'podcasts'
            : page === '/tables'
              ? 'tables'
              : page === '/fronts' || page === '/time'
                ? undefined
                : page
                  ? 'explore'
                  : isToday(place)
                    ? 'today'
                    : place.label
                      ? 'collections'
                      : 'explore'
  function goHome(to: Home) {
    if (to === 'collections') return openPage('/collections')
    if (to === 'library') return openLibrary()
    if (to === 'today') setPlace({ show: 'unread' })
    else if (to === 'podcasts') openPodcast()
    else if (to === 'galaxy') openPage('/galaxy')
    else if (to === 'tables') openPage('/tables')
    else openPage('/explore')
    window.scrollTo({ top: 0 })
  }
  // What is shown, as it would be pinned.
  const lineUp = useQueueAll(under === '/library' ? library.items : items)
  const here: Place = podcastShown ? { show: 'all', source: podcastShown.id } : place
  const pinHere = pinOf(here)
  const asFront = fromPlace(place, title)
  const pin = (name: string) => pinHere && turnPin({ ...pinHere, name })
  /** Pinning a collection, or taking its pin away. */
  function pinAct(label: string): ListAct[] {
    const it = { kind: 'label' as const, ref: label, name: label }
    const on = pins.some((p) => samePin(p, it))
    return [{ icon: 'pin', label: on ? words.unpinIt : words.pinIt, run: () => turnPin(it) }]
  }
  function turnPin(it: Pin) {
    const was = followed.pins
    const next = togglePin(pins, it)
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
  function openPage(to: Page, group?: 'never' | 'quiet' | 'broken') {
    setMenu(false)
    setOpen(null)
    setCareGroup(group)
    setPage(to)
  }
  /** Opens the galaxy on an article, a collection or a source. */
  function seeInGalaxy(what: Partial<OnSky>) {
    lookFor(what)
    openPage('/galaxy')
  }
  function goFromStats(g: StatsGoal) {
    if (g.to === 'sources') openPage('/sources', g.care)
    else if (g.to === 'settings') go({ view: 'settings', section: g.section })
    else goMemory({ about: g.about })
    window.scrollTo({ top: 0 })
  }
  /** Goes to the search of the library, with the keyboard on it (synchronously, so a phone opens it). */
  function find(by?: Narrow) {
    flushSync(() => {
      if (page !== '/library') openLibrary('recent', by)
      setMenu(false)
    })
    window.scrollTo({ top: 0 })
    libraryRef.current?.focus()
  }

  /** Goes to the search: of the podcasts on their pages, else of the library, which begins from the source, the folder or
   * the collection shown when it is asked for there. */
  function search(here = true) {
    if (page === '/podcasts' && !over) {
      flushSync(() => {
        if (podcastAt) openPodcast()
        podcasts.setTyped(podcasts.typed ?? '')
      })
      return podcastsRef.current?.focus()
    }
    if (first) return addressRef.current?.focus()
    const { source, folder, label } = place
    atOnce(() => find(here && inLists ? { source, folder, label } : undefined))
  }
  /** What an episode does on the pages of the podcasts. */
  const episodes = { onOpen: (it: Item) => void show(it), onListen: listenTo, decide: deciding }
  const room = { one: !!columns.one, onToggle: () => setColumns({ one: !columns.one }) }
  const sidebar = (onClose?: () => void) => (
    <Sidebar
      strip={!onClose && columns.strip}
      words={words}
      me={me}
      place={memory || over || (page && !podcastShown) ? undefined : here}
      home={home}
      fronts={fronts}
      front={page === '/fronts' && !over ? frontAt : undefined}
      onFront={openFront}
      onNewFront={sources.length > 0 ? () => newFront() : undefined}
      pins={pins}
      apps={apps}
      sources={sources}
      watchers={watchers}
      folders={folderTree}
      settings={over}
      byDate={byDate}
      onPlace={visit}
      onArrange={arrange}
      onHome={goHome}
      onSearch={() => search(false)}
      onAdd={
        demo
          ? undefined
          : {
              follow: () => {
                setMenu(false)
                setAdding('site')
              },
              save: (it) => {
                setMenu(false)
                setSaving(it)
              },
            }
      }
      onTime={() => openPage('/time')}
      timed={page === '/time' && !over}
      onSettings={(section) => {
        setMenu(false)
        go({ view: 'settings', section })
      }}
      onClose={onClose}
    />
  )

  return (
    <div
      className={`flex min-h-dvh flex-col lg:bg-sidebar ${over ? 'max-lg:bg-ground' : 'max-lg:bg-surface'} lg:h-[calc(100dvh-var(--player-room,0px))] lg:min-h-0 ${open || over ? '' : selectionBar || choosingKept ? selectionBarRoom : tabBarRoom}`}
    >
      {reached !== 'server' && (
        <p role="status" className="bg-info-soft px-4 py-1.5 text-center text-meta text-on-info-soft">
          {reached === 'no-network' ? words.offlineCopy : words.serverCopy}
        </p>
      )}
      {demo && (
        <div className="flex items-center justify-center gap-3 bg-warning-soft px-4 py-1.5 text-meta text-on-warning-soft">
          <p role="status">{words.demo}</p>
          {canChangeServer() ? (
            <ServerButton label={words.ownServer} size="sm" />
          ) : (
            <WebsiteLink className="ui-btn--sm shrink-0" />
          )}
        </div>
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
          {held && <DropPanel words={words} lang={lang} item={held.item} labels={labels} />}
          <SidebarEdge words={words} strip={!!columns.strip} onToggle={() => setColumns({ strip: !columns.strip })} />
        </aside>
        <Sheet whole={reading}>
          {under === '/library' && !over && (
            <div className={open ? 'hidden' : 'contents'}>
              <LibraryPage
                words={words}
                lang={lang}
                library={library}
                tab={tab}
                sources={sources}
                collections={collections}
                onNarrow={(by) => {
                  setPeek(null)
                  setLibrary(tab, true, by)
                }}
                onQueue={lineUp}
                peek={peek}
                canAsk={aiReady}
                fieldRef={libraryRef}
                kept={
                  <KeptPane
                    words={words}
                    lang={lang}
                    collections={collections}
                    away={!!open}
                    demo={demo}
                    onOut={failed}
                    onOpenKept={(id) => void goKept(id)}
                    onShelf={(category) => goMemory({ category })}
                    onCollection={(label) => setPlace({ show: 'all', label })}
                    onCollections={() => openPage('/collections')}
                  />
                }
                onTab={(to) => {
                  setPeek(null)
                  setLibrary(to, true, narrow)
                }}
                onOpen={(it) => void ('labels' in it ? show(it) : openById(it.id))}
                onOpenKept={(id) => void goKept(id)}
                onAskMemory={(about) => goMemory({ about })}
                onAdd={demo ? undefined : () => (tab === 'kept' ? setKeeping(true) : setSaving({}))}
                onWatch={(q) => void watch(q)}
                onMute={setMuting}
                onGalaxy={() => goHome('galaxy')}
                onName={openName}
                onTime={() => openPage('/time')}
                onMenu={() => setMenu(true)}
                onSelect={selectIt}
                choosing={selectionBar}
                decide={choosing}
              />
            </div>
          )}
          {under === '/podcasts' && !over && (
            <div className={open ? 'hidden' : 'contents'}>
              {podcastAt === queueAt ? (
                <QueuePage
                  words={words}
                  lang={lang}
                  onBack={() => stepBack(() => openPodcast('', true), '/podcasts')}
                  {...episodes}
                />
              ) : podcastAt ? (
                podcastShown && (
                  <ShowPage
                    key={podcastAt}
                    source={podcastShown}
                    podcasts={podcasts}
                    words={words}
                    lang={lang}
                    pin={{ on: pins.some((p) => samePin(p, pinHere)), run: () => pin(podcastShown.name) }}
                    onBack={() => stepBack(() => openPodcast('', true), '/podcasts')}
                    onTurn={() => void turnPodcast(podcastShown.id)}
                    onNotify={demo ? undefined : () => void notifySource(podcastShown, !podcastShown.notify)}
                    onMarkAll={podcastShown.unread > 0 ? () => setMarking('heard') : undefined}
                    onMenu={() => setMenu(true)}
                    {...episodes}
                  />
                )
              ) : (
                <PodcastsPage
                  podcasts={podcasts}
                  shows={shows}
                  words={words}
                  lang={lang}
                  fieldRef={podcastsRef}
                  onShow={openPodcast}
                  onAdd={() => setAdding('site')}
                  onMarkAll={everyEpisode > 0 ? () => setMarking('heard') : undefined}
                  onMenu={() => setMenu(true)}
                  {...episodes}
                />
              )}
            </div>
          )}
          {under === '/time' && !over && (
            <div className={open ? 'hidden' : 'contents'}>
              <TimePage
                words={words}
                lang={lang}
                decide={deciding}
                onOpen={(it) => void show(it)}
                onToday={() => goHome('today')}
                onMenu={() => setMenu(true)}
              />
            </div>
          )}
          {under === '/fronts' && !over && frontShown && (
            <div className={open ? 'hidden' : 'contents'}>
              <FrontPageView
                key={frontShown.id}
                front={frontShown}
                got={front}
                words={words}
                lang={lang}
                decide={deciding}
                onOpen={(it) => void show(it)}
                onVersion={(id) => void openById(id)}
                onListen={listenTo}
                onCorrect={(it, more) => void correctOnFront(it, more)}
                onEdit={() => newFront(frontShown)}
                onRemove={() => void removeFront(frontShown)}
                onFind={!demo && subjectOf(frontShown) ? () => findSites(subjectOf(frontShown)) : undefined}
                onMenu={() => setMenu(true)}
              />
            </div>
          )}
          {under === '/tables' && !over && (
            <div className={open ? 'hidden' : 'contents'}>
              {tableAt ? (
                <TablePage
                  key={tableAt}
                  id={tableAt}
                  words={words}
                  lang={lang}
                  away={!!open}
                  onBack={() => stepBack(() => setTable('', true), '/tables')}
                  onOpenItem={(id) => void openById(id)}
                  onOpenKept={(id) => void goKept(id)}
                  onMenu={() => setMenu(true)}
                  onOut={onOut}
                />
              ) : (
                <TablesPage
                  words={words}
                  lang={lang}
                  collections={collections}
                  onTable={setTable}
                  onMenu={() => setMenu(true)}
                  onOut={onOut}
                />
              )}
            </div>
          )}
          {under === '/explore' && !over && (
            <div className={open ? 'hidden' : 'contents'}>
              <ExplorePage
                found={demo ? undefined : discover}
                onLook={(address) => setAdding({ address })}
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
                onPlace={visit}
                onName={(e) => openName(e.id)}
                onAtlas={() => openPage('/atlas')}
                onSources={() => openPage('/sources')}
                onStats={() => openPage('/statistics')}
                onCollections={() => openPage('/collections')}
                onNewWatcher={() => setEditing({})}
                onFollowSubject={(subject) => setEditing({ words: subject, web: true })}
                onMenu={() => setMenu(true)}
              />
            </div>
          )}
          {under === '/tidy' && !over && (
            <div className={open ? 'hidden' : 'contents'}>
              <TidyPage
                words={words}
                collections={collections}
                onBack={() => openPage('/collections')}
                onOpen={(t) => void (t.id ? openById(t.id) : goKept(t.kept!))}
                onMenu={() => setMenu(true)}
                onDone={(text, back) => {
                  feel('success')
                  void followed.reload()
                  list.setUndo({
                    text,
                    stay: 12_000,
                    run: () => {
                      list.setUndo(null)
                      back().then(
                        () => void followed.reload(),
                        (e) => setProblem(failed(e)),
                      )
                    },
                  })
                }}
              />
            </div>
          )}
          {under === '/atlas' && !over && (
            <div className={open ? 'hidden' : 'contents'}>
              <AtlasPage
                words={words}
                lang={lang}
                id={nameAt}
                names={names}
                setNames={setNames}
                demo={demo}
                decide={deciding}
                onName={(e, instead) => openName(e.id, instead)}
                onFront={() => openPage('/atlas')}
                onOpen={(it) => void openById(it.id)}
                onOpenKept={(id) => void goKept(id)}
                onChanged={() => void followed.reload()}
                onAll={(e) => setPlace({ show: 'all', entity: e })}
                onSource={(id) => visit({ show: 'all', source: id })}
                onWatch={(e) => setEditing({ entity: e })}
                onKnow={(about) => goMemory({ about })}
                onBack={() => stepBack(() => openPage('/atlas'))}
                onMenu={() => setMenu(true)}
                onOut={onOut}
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
                at={remembered}
                collections={collections}
                onCollections={() => void followed.reload()}
                away={!!open}
                onAt={goMemory}
                onMenu={() => setMenu(true)}
                onOut={onOut}
                onOpenItem={openFromMemory}
                onUndo={list.setUndo}
                onChoosing={setChoosingKept}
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
              onLinked={() => void followed.reload()}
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
              onOpenSource={(id) => visit({ show: 'all', source: id })}
              onSettings={() => go({ view: 'settings', section: 'sources' })}
              onSubject={demo ? undefined : findSites}
              onChanged={() => {
                refreshCopy()
                void followed.reload()
              }}
            />
          ) : collectionsPage ? (
            <CollectionsPage
              words={words}
              labels={labels}
              covers={covers}
              acts={(label) => [
                ...shaping.acts(label, [
                  ...pinAct(label),
                  ...(demo ? [] : [{ icon: 'share-2' as const, label: words.shareFeed, run: () => setSharing(label) }]),
                ]),
                shaping.removal(label),
              ]}
              onOpen={(label) => visit({ show: 'all', label })}
              onNew={() => shaping.make()}
              onTidy={() => openPage('/tidy')}
              onOrder={shaping.order}
              onNest={shaping.nest}
              onMenu={() => setMenu(true)}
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
              onList={(by, id) => visit(by === 'source' ? { show: 'all', source: id } : { show: 'all', label: id })}
              collections={collections}
              demo={demo}
              onChanged={() => {
                refreshCopy(20_000)
                void followed.reload()
              }}
              onPicking={setOnSky}
              followed={sources.map((s) => s.id).join()}
              onSubject={demo ? undefined : findSites}
              onStart={(id) =>
                void api.starters(lang).then(
                  (r) => {
                    const subject = r.subjects.find((s) => s.id === id)
                    if (subject) setAdding({ subject })
                  },
                  () => setProblem(words.offline),
                )
              }
              onMenu={() => setMenu(true)}
              onOut={onOut}
            />
          ) : first ? (
            <FirstSource
              words={words}
              inputRef={addressRef}
              onLook={(address) => setAdding({ address })}
              onSubject={demo ? undefined : findSites}
              onStart={(subject) => setAdding({ subject })}
              onMail={() => setAdding('mail')}
              onMenu={() => setMenu(true)}
            />
          ) : (
            <>
              {!open && <PullToRefresh words={words} onRefresh={pulled} />}
              <div className="flex w-full min-w-0 flex-1 lg:min-h-0">
                <section
                  aria-label={title}
                  className={`w-full min-w-0 flex-col lg:min-h-0 lg:flex-1 ${todayPage ? '' : whole ? 'lg:*:pr-(--page-side) lg:*:pl-(--page-side) lg:pt-10' : ''} ${open ? 'hidden' : 'flex'} ${whole ? '' : 'lg:flex lg:border-r lg:border-default'}`}
                >
                  {!todayPage && (!onToday || list.loaded) && (
                    <ListHeader
                      words={words}
                      title={title}
                      count={place.show === 'unread' && !onToday ? count : 0}
                      of={paced && !resting && unreadShown > 0 && unreadShown < count ? unreadShown : undefined}
                      lang={lang}
                      onSearch={() => search()}
                      dates={
                        byDay && (items.length > 0 || place.month)
                          ? {
                              of: place,
                              at: place.month,
                              onPick: (month) => {
                                setPlaceOnly((p) => ({ ...p, month }))
                                setPeek(null)
                                listRef.current?.scrollTo?.({ top: 0 })
                                window.scrollTo({ top: 0 })
                              },
                            }
                          : undefined
                      }
                      onMenu={() => setMenu(true)}
                      columns={onToday ? undefined : { ...room, away: !!open }}
                      look={{ at: look, run: turnLook }}
                      order={
                        items.length > 0 && !onToday && place.show !== 'read'
                          ? { oldest: list.order === 'oldest', onTurn: () => void turn() }
                          : undefined
                      }
                      onNotify={
                        currentSource && !demo && fetched(currentSource)
                          ? {
                              on: !!currentSource.notify,
                              run: () => void notifySource(currentSource, !currentSource.notify),
                            }
                          : undefined
                      }
                      onQueue={place.label ? lineUp : undefined}
                      onMarkAll={canMarkAll && !onToday ? () => setMarking('read') : undefined}
                      onMarkHeard={place.folder && toHear[0]?.count > 0 ? () => setMarking('heard') : undefined}
                      onSelect={selectIt}
                      onEdit={
                        place.watcher
                          ? { label: words.editWatcher, run: () => setEditing({ watcher: watcherHere }) }
                          : undefined
                      }
                      onKeep={
                        labels.some((l) => l.temporary && l.label === place.label)
                          ? () => keepLabel(place.label!)
                          : undefined
                      }
                      more={[
                        ...(place.label && (pagesIn.pages.some((k) => k.markCount > 0) || items.some((i) => i.kept))
                          ? [
                              {
                                icon: 'rotate-cw' as const,
                                label: words.goBackOver,
                                run: () => setSitting(place.label),
                              },
                            ]
                          : []),
                        ...(place.label && (pagesIn.pages.length > 0 || items.length > 0)
                          ? [
                              {
                                icon: 'lamp-desk' as const,
                                label: words.tables.lay,
                                run: () =>
                                  setLaying({
                                    what: { collection: place.label!, highlights: true },
                                    name: place.label!.split('/').at(-1),
                                  }),
                              },
                            ]
                          : []),
                        ...(place.label || place.source
                          ? [
                              {
                                icon: 'orbit' as const,
                                label: words.galaxy.see,
                                run: () =>
                                  seeInGalaxy(
                                    place.label
                                      ? { by: 'collection', group: place.label }
                                      : { by: 'source', group: place.source },
                                  ),
                              },
                            ]
                          : []),
                        ...(asFront
                          ? [{ icon: 'newspaper' as const, label: words.fronts.fromThis, run: () => newFront(asFront) }]
                          : []),
                        ...(place.label && collections.includes(place.label) ? shaping.acts(place.label) : []),
                      ]}
                      last={place.label && collections.includes(place.label) ? shaping.removal(place.label) : undefined}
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
                        place.watcher ? 'watchers' : place.label ? 'collections' : place.entity ? 'atlas' : 'deciding'
                      }
                      phone={{ pills: !onToday }}
                    >
                      {place.label && (
                        <CollectionPlaces
                          words={words}
                          collections={collections}
                          at={place.label}
                          onCollection={(label) => setPlace({ show: 'all', label })}
                        />
                      )}
                      {pagesIn.pages.length > 0 && <TextsWaiting words={words} />}
                      <Pills place={place} words={words} byDate={byDate} onPlace={showIn} />
                    </ListHeader>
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
                  {watcherHere && <WebNote words={words} watcher={watcherHere} onEngine={() => discover.ask(true)} />}
                  <div className="px-4">
                    <Problem>{list.problem}</Problem>
                  </div>
                  {resting && (
                    <Pause words={words} rest={count} enough onGo={() => stop(false)} onStop={() => stop(true)} />
                  )}
                  {todayPage ? (
                    <div ref={todayRef} className="flex-1 overflow-y-auto">
                      <TodayPage
                        words={words}
                        lang={lang}
                        me={me}
                        picks={shown.filter((i) => !putOff(i) && !(i as Chosen).skipped)}
                        waiting={waiting}
                        halfway={halfway.find((i) => i.id !== inPlayer?.item.id && !waiting.includes(i))}
                        away={away?.days}
                        more={rest > 0}
                        decide={deciding}
                        onOpen={(it) => void show(it)}
                        onVersion={(id) => void openById(id)}
                        onListen={listenTo}
                        onCorrect={(it, more) => void list.correct(it, more)}
                        onResume={resume}
                        onLetGo={letGo}
                        onMore={() => void nextFive()}
                        busy={moreComing}
                        onSkipRest={away?.rest ? () => void skipRest() : undefined}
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
                      className={
                        look === 'cards'
                          ? `${cardsGrid} flex-1 overflow-y-auto ${whole ? 'lg:gap-x-12 lg:*:-mx-3' : ''} ${empty ? 'hidden' : ''}`
                          : `row-list flex-1 overflow-y-auto pb-4 lg:px-1 ${whole ? 'lg:*:-mx-3' : ''} max-lg:flex-none max-lg:px-2 ${empty ? 'hidden' : ''}`
                      }
                    >
                      {place.label && list.loaded && place.show === 'all' && !place.month && (
                        <PagesIn
                          words={words}
                          lang={lang}
                          demo={demo}
                          collection={place.label}
                          pages={pagesIn.pages}
                          onOpen={(id) => void goKept(id)}
                          onChanged={() => {
                            pagesIn.reload()
                            void followed.reload()
                          }}
                          onMore={pagesIn.more}
                        />
                      )}
                      {(resting || onToday ? [] : shown).map((item, i, all) => {
                        const row = {
                          item,
                          words,
                          lang,
                          number: list.order === 'own' ? i + 1 : undefined,
                          active: open?.id === item.id,
                          onOpen: (it: Item) => void show(it),
                          onVersion: (id: number) => void openById(id),
                          onCorrect: (it: Item, more: boolean) => void list.correct(it, more),
                          decide: choosing(item),
                        }
                        const over = byDay ? periodName(item.published, lang) : ''
                        return (
                          <Fragment key={item.id}>
                            {over && (i === 0 || over !== periodName(all[i - 1].published, lang)) && (
                              <li className="list-day col-span-full">
                                <h2>{over}</h2>
                              </li>
                            )}
                            {look === 'cards' ? (
                              <Piece inList {...row} />
                            ) : look === 'compact' ? (
                              <CompactRow sourced={!place.source} {...row} />
                            ) : (
                              <ItemRow within={place.label} sourced={!place.source} {...row} />
                            )}
                          </Fragment>
                        )
                      })}
                      {list.loaded && paced && !resting && through && (rest > 0 || items.length > 0) && (
                        <li className="col-span-full">
                          <Pause words={words} rest={rest} onGo={() => void nextFive()} onStop={() => stop(true)} />
                        </li>
                      )}
                      {list.hasMore && !paced && (
                        <li className="col-span-full px-2 pt-2">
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
                      arriving={arriving}
                      source={sources.find((s) => s.id === place.source)}
                      onAdd={() => setAdding('site')}
                      onImport={() => go({ view: 'settings', section: 'sources' })}
                      onAll={
                        (place.source || place.folder) && place.show === 'unread'
                          ? () => setPlace({ ...place, show: 'read' })
                          : undefined
                      }
                      onWeb={
                        watcherHere && !watcherHere.web && !demo
                          ? () => setEditing({ watcher: watcherHere, web: true })
                          : undefined
                      }
                    />
                  )}
                  {selectionBar}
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
                        onGalaxy={() => seeInGalaxy({ trail: [open.id] })}
                        onSource={
                          shows.some((s) => s.id === open.sourceId) ? () => openPodcast(open.sourceId) : undefined
                        }
                        words={words}
                        columns={onToday || laid ? undefined : room}
                        whole={whole}
                        onTextWidth={() => setColumns({ article: undefined })}
                        item={open}
                        lang={lang}
                        labels={collections}
                        ai={aiReady}
                        summary={article.summary}
                        summing={article.summing}
                        summaryWriting={demo ? undefined : article.summaryWriting}
                        failed={article.problem}
                        page={article.page}
                        {...pageWays(open.id, open.sourceId)}
                        readAtEnd={looks?.readAtEnd !== false}
                        onWritten={demo ? undefined : () => void article.fill(open.id).catch(() => {})}
                        similar={article.similar}
                        onSummarise={article.summarise}
                        translation={article.translation}
                        onTranslate={article.translate}
                        into={article.into}
                        onInto={(choice) => void article.translateTo(choice)}
                        onAsk={async (ask) => (await api.passage({ item: open.id }, ask, lang)).text}
                        onAbout={(e) => openName(e.id)}
                        onOpen={(it) => void show(it)}
                        onBack={article.close}
                        onPatch={patch}
                        onCorrect={(more) => void list.correct(open, more)}
                        onLabel={(_, label, on) => void setLabel(open, label, on)}
                        onRemoveAILabels={removeAILabels}
                        decide={deciding}
                        marks={open.kept ? article.marks : []}
                        onKeep={() => keepOpen(open)}
                        inMemory={{
                          demo,
                          onForgotten: () => notKept(open.id),
                          onPlaced: (collections) => placedIn(open.id, collections),
                          onProblem: article.setProblem,
                        }}
                        onMark={(quote, at, note) => void article.mark(keep, quote, at, note)}
                        onMarkNote={(id, note) => void article.changeMarks(() => api.changeMark(id, { note }))}
                        onUnmark={(id) => void article.changeMarks(() => api.removeMark(id))}
                        otd={article.otd}
                        known={article.known}
                        seen={article.seen}
                        onOpenKept={(id) => void goKept(id)}
                        next={nextAfter(open)}
                        advance={looks?.advance !== false}
                        steps={
                          at >= 0 && !inTime
                            ? {
                                // Said where a number is what the list is of, and not on Today, which is not a list to empty.
                                left: inLibrary || laid || onToday ? 0 : count,
                                next: following && (() => void step(following, true)),
                                previous: before && (() => void step(before, false)),
                              }
                            : undefined
                        }
                        inTime={inTime}
                        onPieceRead={(at) => timely?.read(open.id, at)}
                        onPieceDone={onFromPiece}
                        onNextNear={article.comeNext}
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
      {!open && !over && !selectionBar && !choosingKept && !onSky && (
        <TabBar
          words={words}
          current={page === '/time' ? 'library' : home}
          byDate={byDate}
          onTab={goHome}
          onAsk={() => find(inLists && place.label ? { label: place.label } : undefined)}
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
      {shaping.dialog}
      {filing && (filing === 'chosen' || filed) && (
        <Dialog title={words.toCollection} words={words} onClose={() => setFiling(undefined)} sheet>
          <div className="-mx-2">
            <CollectMenu
              words={words}
              collections={collections}
              chosen={filed?.labels ?? []}
              about={{ ids: filed ? [filed.id] : [...selection.ids] }}
              onChoose={(label, on) => {
                if (filed) return collect(filed, label)
                setFiling(undefined)
                return change({ do: on ? 'label' : 'unlabel', label })
              }}
              onClose={() => setFiling(undefined)}
            />
          </div>
        </Dialog>
      )}
      {naming && (
        <NewCollection
          words={words}
          onClose={() => setNaming(null)}
          onName={(name) => {
            setNaming(null)
            const meant = sameName([...naming.labels, ...collections], name)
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
      {laying && (
        <PutOnTable
          laying={laying}
          words={words}
          onDone={(t, back) => {
            setLaying(undefined)
            selection.end()
            if (!back) {
              setOpen(null)
              return setTable(t.id)
            }
            feel('success')
            list.setUndo({
              text: words.tables.laid(t.name || words.tables.untitled),
              go: () => {
                setOpen(null)
                setTable(t.id)
              },
              run: () => {
                list.setUndo(null)
                back().catch((e) => setProblem(failed(e)))
              },
            })
          }}
          onClose={() => setLaying(undefined)}
        />
      )}
      {menu && (
        <Drawer words={words} onClose={() => setMenu(false)}>
          {sidebar(() => setMenu(false))}
        </Drawer>
      )}
      {saving && (
        <SavePage
          words={words}
          brought={saving}
          collections={collections}
          collection={place.label}
          onSaved={savedPage}
          onClose={() => setSaving(null)}
        />
      )}
      {dropping && (
        <p
          role="status"
          className="pointer-events-none fixed inset-3 z-50 grid place-items-center rounded-surface border-2 border-dashed border-accent bg-surface/90 text-h3 font-semibold text-strong"
        >
          {words.dropToSave}
        </p>
      )}
      {sitting && (
        <GoBackOver
          words={words}
          category={sitting}
          onRead={(id) => {
            setSitting(undefined)
            void goKept(id)
          }}
          onClose={() => setSitting(undefined)}
        />
      )}
      {keeping && (
        <KeepPage
          words={words}
          onClose={() => setKeeping(false)}
          onKept={(k) => {
            setKeeping(false)
            void goKept(k.id)
          }}
          onImported={(r) => {
            setKeeping(false)
            goMemory({ category: r.from })
            // What came in brings its own collections, inside that one.
            api.labels().then(
              (l) => setLabels(l.labels),
              () => setProblem(words.offline),
            )
          }}
        />
      )}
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
            openLibrary()
            library.setTyped(shared.title || new URL(shared.url).hostname)
          }}
        />
      )}
      {marking && (
        <MarkAllDialog
          words={words}
          heard={marking === 'heard'}
          of={
            marking === 'heard'
              ? toHear
              : // From Today it marks every unread article there is, not the five alone: it says so.
                [{ title: plain(place) ? words.everything : title, count, source: place.source, folder: place.folder }]
          }
          onYes={(it) => void markAll(it)}
          onClose={() => setMarking(undefined)}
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
            onTab: openLibrary,
            onPage: openPage,
            byDate,
            onPlace: visit,
            onSettings: (section) => go({ view: 'settings', section }),
            onAdd: setAdding,
            onSave: () => setSaving({}),
            onNewWatcher: () => setEditing({}),
            fronts,
            onFront: openFront,
            onNewFront: sources.length > 0 ? () => newFront() : undefined,
            onNewCollection: () => {
              openPage('/collections')
              shaping.make()
            },
            onKeys: () => setKeysShown(true),
          })}
          onClose={() => setCommanding(false)}
        />
      )}
      {keysShown && (
        <KeySheet
          words={words}
          here={scope}
          onChange={() => {
            setKeysShown(false)
            go({ view: 'settings', section: 'keyboard' })
          }}
          onClose={() => setKeysShown(false)}
        />
      )}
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
            refresh()
            if (inLibrary) library.setTyped('')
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
          typed={editing.words}
          web={editing.web}
          entity={editing.entity}
          demo={demo}
          onClose={() => setEditing(null)}
          onSaved={watcherSaved}
          onRemoved={() => editing.watcher && watcherRemoved(editing.watcher.id)}
        />
      )}
      {drafting && (
        <FrontDialog
          words={words}
          draft={drafting}
          sources={sources.filter((s) => !s.podcast)}
          collections={collections}
          talked={talked}
          onClose={() => setDrafting(null)}
          onSaved={frontSaved}
        />
      )}
      {discover.asking && (
        <EngineDialog
          words={words}
          searching={!!discover.about}
          onClose={() => (discover.problem === 'no_engine' ? discover.close() : discover.ask(false))}
          onReady={() => {
            discover.ask(false)
            void followed.reload() // what could not look on the web tries again
            if (discover.about) void discover.search(discover.about)
          }}
        />
      )}
      {adding && (
        <AddSource
          words={words}
          folders={folders}
          demo={demo}
          tab={adding === 'mail' ? 'mail' : 'site'}
          address={typeof adding === 'object' && 'address' in adding ? adding.address : undefined}
          subject={typeof adding === 'object' && 'subject' in adding ? adding.subject : undefined}
          onClose={() => setAdding(false)}
          onSubject={demo ? undefined : findSites}
          onAdded={(s) => {
            setAdding(false)
            const found = discover.sites.find((p) => p.site.url === s.url)
            if (found) void discover.follow(found.site, s)
            void followed.reload()
            setPlace({ show: 'all', source: s.id })
          }}
          onMailFollowed={() => {
            setAdding(false)
            void Promise.all([list.reload(), followed.reload()])
          }}
          onManyFollowed={(_, folder) => {
            setAdding(false)
            void followed.reload()
            setPlace({ show: 'all', folder: folder || undefined })
            setArriving(true)
          }}
        />
      )}
    </div>
  )
}

const nothing: Item[] = []

/** A column's chosen width, for its style: `--col-w` stays unset, and the usual width holds, until one is chosen. */
function wide(rem?: number): CSSProperties | undefined {
  return rem ? ({ '--col-w': `${rem}rem` } as CSSProperties) : undefined
}
