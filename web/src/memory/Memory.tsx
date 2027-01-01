import { useCallback, useEffect, useRef, useState } from 'react'
import { api, Refusal, type Dossier, type Echo, type Kept } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { Button, Icon, Problem, SIDEBAR_HEADING } from '../ui'
import { KeptLine } from '../library/LibraryRow'
import { isIn, levels } from '../reader/collections'
import { startDrag } from '../reader/drag'
import { file } from '../reader/KeptMenu'
import { ListMenu, type ListAct } from '../reader/ListMenu'
import { useSelection } from '../reader/useSelection'
import { KeptBar } from './KeptBar'
import { MenuButton } from '../reader/MenuButton'
import { memoryAddress, stepBack, type MemoryAt } from '../reader/route'
import { Places } from './MemoryList'
import { DossierView } from './Dossier'
import { GoBackOver } from './GoBackOver'
import { KeepPage } from './KeepPage'
import { KeptView } from './KeptView'
import { TextsWaiting } from './TextsWaiting'

/** How many kept things are chosen at once at most. */
const most = 2000

/** What is kept, beyond its first page, which is part of the library: all of it, or what is in no collection. On a
 * computer the collections stand beside the list, each a page of its own. A kept article opens as the article it is, over
 * all of this; what is none (a web page, a book) has a page of its own, beside the list or over it. */
export function Memory({
  words,
  lang,
  ai = false,
  demo = false,
  at,
  collections,
  away = false,
  onAt,
  onMenu,
  onOut,
  onCollections,
  onOpenItem,
  onUndo,
  onChoosing,
}: {
  words: Words
  lang: string
  /** The person set up an AI, which can be asked about the words they select. */
  ai?: boolean
  demo?: boolean
  /** What it shows, which its address says. */
  at: MemoryAt
  collections: string[]
  /** An article is open over it. */
  away?: boolean
  /** Goes elsewhere in it, a step in the history, or instead of the step the person is on. */
  onAt: (to: MemoryAt, instead?: boolean) => void
  onMenu: () => void
  onOut: () => void
  /** Something was put in a collection or taken out, which may have made or emptied one. */
  onCollections: () => void
  /** Opens an article over the memory, which goes to `under` first when given; says whether it could. */
  onOpenItem: (id: number, under?: MemoryAt) => Promise<boolean>
  /** Says what was done to many, which can be taken back for a while. */
  onUndo: (undo: { text: string; stay: number; run: () => void } | null) => void
  /** The bar for those chosen is at the foot of the screen, or no longer. */
  onChoosing: (on: boolean) => void
}) {
  const category = at.category ?? ''
  const asking = at.about
  const [typed, setTyped] = useState('')
  const [q, setQ] = useState('')
  const [list, setList] = useState<Kept[]>([])
  const [next, setNext] = useState<string>()
  const [loaded, setLoaded] = useState(false)
  const [unplaced, setUnplaced] = useState(0)
  const [read, setRead] = useState<Kept | null>(null)
  const open = read?.id === at.kept ? read : null
  const [links, setLinks] = useState<{ related: Kept[]; echoes: Echo[] }>({ related: [], echoes: [] })
  const [problem, setProblem] = useState('')
  const [ordering, setOrdering] = useState(false)
  const [ordered, setOrdered] = useState('')
  // Asking what the person knows of a subject: the dossier takes the place of the list and the page.
  const [told, setTold] = useState<{ subject: string; dossier: Dossier }>()
  const dossier = told?.subject === asking ? told?.dossier : undefined
  const [answering, setAnswering] = useState(false)

  // Keeping a web page by its address.
  const [keeping, setKeeping] = useState(false)

  const reason = useCallback(
    (e: unknown): string => {
      if (e instanceof Refusal && e.status === 401) onOut()
      return e instanceof Refusal && e.message ? e.message : words.offline
    },
    [onOut, words.offline],
  )
  const failed = useCallback((e: unknown) => setProblem(reason(e)), [reason])

  const loadUnplaced = useCallback(async () => {
    try {
      setUnplaced((await api.categories()).unplaced)
    } catch (e) {
      failed(e)
    }
  }, [failed])

  const load = useCallback(
    async (before?: string) => {
      try {
        const r = await api.memory({ q, category, before })
        setList((l) => (before ? [...l, ...r.kept] : r.kept))
        setNext(r.next)
        setLoaded(true)
        setProblem('')
      } catch (e) {
        failed(e)
      }
    },
    [q, category, failed],
  )

  useEffect(() => {
    // Reading the server is the external system these effects follow; the state is set when it answers.
    // oxlint-disable-next-line react/set-state-in-effect
    void loadUnplaced()
  }, [loadUnplaced])
  useEffect(() => {
    // oxlint-disable-next-line react/set-state-in-effect
    void load()
  }, [load])
  useEffect(() => {
    const t = setTimeout(() => setQ(typed.trim()), 250)
    return () => clearTimeout(t)
  }, [typed])

  useEffect(() => {
    // On a phone each of its pages starts at its top.
    window.scrollTo({ top: 0 })
  }, [at])
  // Going back over a few highlights, of a category or of all.
  const [sitting, setSitting] = useState<string>()
  const toFront = () => stepBack(() => onAt({}), memoryAddress({}))
  /** From a kept thing or a subject, the way the person came; else the list or the first page under it. */
  const leave = () => stepBack(() => onAt({ category: at.category }, true))
  /** Beside the list, another kept thing takes the place of the open one; elsewhere it is a step. */
  const page = (id: number, instead = false) => onAt({ category: at.category, kept: id }, instead)
  // What was opened as an article, to read again on coming back: it may have been changed or taken out there.
  const opened = useRef<number>(undefined)
  /** Opens something kept: the article it is, or else its page. */
  async function show(id: number, instead = false) {
    const known = list.find((k) => k.id === id)
    if (known && !known.itemId) return page(id, instead)
    try {
      const itemId = known?.itemId ?? (await api.kept(id)).kept.itemId
      opened.current = id
      if (itemId && (await onOpenItem(itemId))) return
    } catch {
      // its page says what is wrong
    }
    page(id, instead)
  }
  const openItem = async (id: number) => {
    if (!(await onOpenItem(id))) setProblem(words.offline)
  }
  useEffect(() => {
    const id = opened.current
    if (away || !id) return
    opened.current = undefined
    const held = (k: Kept) =>
      !category || (category === '-' ? k.collections.length === 0 : k.collections.some((c) => isIn(c, category)))
    api.kept(id).then(
      ({ kept }) => setList((l) => l.flatMap((k) => (k.id !== id ? [k] : held(kept) ? [kept] : []))),
      (e) => e instanceof Refusal && e.status === 404 && setList((l) => l.filter((k) => k.id !== id)),
    )
    void loadUnplaced()
    // Only on coming back.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [away])
  /** In the list, all and what is in no collection take the place of each other, so that Back is on the first page. */
  const choose = (to: '' | '-') => onAt({ category: to }, at.category !== undefined && !at.kept && !asking)
  const collection = (name: string) => onAt({ category: name })
  const refiled = () => {
    onCollections()
    return loadUnplaced()
  }

  const look = useCallback(async (id: number) => {
    // Without a network the thing itself is on the device, and what is around it may not be.
    const [k, l] = await Promise.all([api.kept(id), api.related(id).catch(() => ({ related: [], echoes: [] }))])
    return {
      itemId: k.kept.itemId,
      put: () => {
        setRead(k.kept)
        setLinks(l)
      },
    }
  }, [])
  // An address may name a kept article: it opens as such, over the list it is in.
  const asArticle = useRef((_: number): Promise<boolean> => Promise.resolve(false))
  useEffect(() => {
    asArticle.current = (itemId) => onOpenItem(itemId, { category: at.category })
  })
  const missing = useRef((_: unknown) => {})
  useEffect(() => {
    missing.current = (e) => {
      onAt({ category: at.category }, true)
      if (navigator.onLine) failed(e)
      else setProblem(words.notOnDevice)
    }
  })
  useEffect(() => {
    if (!at.kept) return
    let gone = false
    look(at.kept).then(
      async ({ itemId, put }) => {
        if (gone || (itemId && (await asArticle.current(itemId)))) return
        if (!gone) put()
      },
      (e) => gone || missing.current(e),
    )
    return () => {
      gone = true
    }
  }, [at.kept, look])

  const known = told?.subject === asking
  useEffect(() => {
    if (!asking || known) return
    let gone = false
    api.askMemory(asking, false, lang).then(
      (d) => {
        if (gone) return
        setTold({ subject: asking, dossier: d })
        setProblem('')
      },
      (e) => gone || failed(e),
    )
    return () => {
      gone = true
    }
  }, [asking, known, lang, failed])

  const ask = (subject: string) => onAt({ category: at.category, about: subject })
  async function answer(subject: string) {
    setAnswering(true)
    try {
      setTold({ subject, dossier: await api.askMemory(subject, true, lang) })
      setProblem('')
    } catch (e) {
      failed(e)
    } finally {
      setAnswering(false)
    }
  }

  async function order() {
    setOrdering(true)
    try {
      const r = await api.orderMemory()
      setOrdered(r.placed === 0 && r.unplaced > 0 ? words.orderedNone : words.ordered(r.placed))
      await Promise.all([load(), refiled(), open && look(open.id).then(({ put }) => put())])
    } catch (e) {
      failed(e)
    } finally {
      setOrdering(false)
    }
  }
  /** Changes something, then reads the open page, the list and the collections again; says whether it was saved. */
  async function change(work: () => Promise<unknown>, id: number): Promise<boolean> {
    try {
      await work()
      const [k] = await Promise.all([api.kept(id), load(), refiled()])
      setRead(k.kept)
      return true
    } catch (e) {
      failed(e)
      return false
    }
  }

  /** Puts a kept thing dragged onto a collection there. */
  async function move(k: Kept, to: string) {
    try {
      await file(k, to, true)
      const [now] = await Promise.all([open?.id === k.id ? api.kept(k.id) : null, load(), refiled()])
      if (now) setRead(now.kept)
    } catch (e) {
      failed(e)
    }
  }

  async function forget(id: number) {
    try {
      await api.forget(id)
      leave()
      await Promise.all([load(), refiled()])
    } catch (e) {
      failed(e)
    }
  }

  // Deciding on many at once.
  const selection = useSelection(JSON.stringify([category, q, !!at.kept, asking]))
  const choosing = selection.on && !at.kept && !asking
  const [changing, setChanging] = useState(false)
  useEffect(() => {
    onChoosing(choosing)
    return () => onChoosing(false)
  }, [choosing, onChoosing])
  const pick = (id: number, range: boolean) =>
    selection.on
      ? selection.press(
          id,
          list.map((k) => k.id),
          range,
        )
      : selection.start(id)
  /** Chooses everything there is in the list, also what is not on the screen. */
  async function pickAll() {
    setChanging(true)
    try {
      const all = [...list]
      for (let from = next; from && all.length < most;) {
        const r = await api.memory({ q, category, before: from })
        all.push(...r.kept)
        from = r.next
      }
      selection.add(all.map((k) => k.id))
    } catch (e) {
      failed(e)
    } finally {
      setChanging(false)
    }
  }
  async function changeMany(what: { do: 'label' | 'unlabel'; label: string } | { do: 'forget' }): Promise<boolean> {
    setChanging(true)
    try {
      const { changed, undo } = await api.bulk({ kept: [...selection.ids], ...what })
      selection.end()
      await Promise.all([load(), refiled()])
      const w = words.many
      if (undo)
        onUndo({
          text:
            what.do === 'forget'
              ? w.forgot(changed)
              : (what.do === 'label' ? w.filed : w.unfiled)(changed, levels(what.label)),
          stay: 12_000,
          run: () => {
            onUndo(null)
            api.undoBulk(undo).then(() => void Promise.all([load(), refiled()]), failed)
          },
        })
      return true
    } catch (e) {
      failed(e)
      return false
    } finally {
      setChanging(false)
    }
  }

  const name = category === '-' ? words.unplaced : levels(category) || words.memoryAll
  const acts: ListAct[] = [
    ...(category !== '-' && list.some((k) => k.markCount > 0)
      ? [{ icon: 'rotate-cw' as const, label: words.goBackOver, run: () => setSitting(category) }]
      : []),
    ...(unplaced > 0 && !ordering
      ? [{ icon: 'sparkles' as const, label: words.orderMemory, run: () => void order() }]
      : []),
    ...(list.length > 0 && !at.kept
      ? [
          {
            icon: 'square-check' as const,
            label: words.many.select,
            on: selection.on,
            run: () => (selection.on ? selection.end() : selection.start()),
          },
        ]
      : []),
  ]
  const pill = (key: '' | '-', label: string) => (
    <button
      key={key}
      type="button"
      aria-current={category === key ? 'page' : undefined}
      onClick={() => choose(key)}
      className={`min-h-11 shrink-0 cursor-pointer rounded-full px-3.5 text-body ${
        category === key ? 'bg-accent text-on-accent' : 'bg-sunken text-default hover:bg-hover'
      }`}
    >
      {label}
    </button>
  )

  const tools = (
    <>
      <Button
        variant="ghost"
        className="ui-btn--icon shrink-0 max-lg:size-11"
        aria-label={words.keepPage}
        onClick={() => setKeeping(true)}
      >
        <Icon name="plus" />
      </Button>
      <ListMenu words={words} title={name} acts={acts} />
      <MenuButton words={words} onMenu={onMenu} />
    </>
  )
  const rows = list.map((k) => (
    <KeptLine
      key={k.id}
      words={words}
      kept={k}
      lang={lang}
      active={at.kept === k.id}
      marked
      demo={demo}
      tick={choosing ? { on: selection.ids.has(k.id) } : undefined}
      onPick={at.kept ? undefined : pick}
      onOpen={() => void show(k.id, !!at.kept)}
      onChanged={() => void Promise.all([load(), refiled()]).catch(failed)}
      onGrab={(e) => startDrag(e, k.title, { onDrop: (c) => !k.collections.includes(c) && void move(k, c) })}
    />
  ))
  const keepDialog = keeping && (
    <KeepPage
      words={words}
      onClose={() => setKeeping(false)}
      onImported={(r) => {
        setKeeping(false)
        collection(r.from)
        void Promise.all([load(), refiled()])
      }}
      onKept={(k) => {
        setKeeping(false)
        void show(k.id)
        void Promise.all([load(), refiled()])
      }}
    />
  )
  const over = sitting !== undefined && (
    <GoBackOver
      words={words}
      category={sitting}
      onRead={(id) => {
        setSitting(undefined)
        void show(id)
      }}
      onClose={() => setSitting(undefined)}
    />
  )
  return (
    <>
      {/* From 1024 px a category stands in the column of every page, its tree at the end; beside a kept thing they are
          three columns. */}
      <div className={`contents ${at.kept ? '' : 'lg:block lg:min-h-0 lg:min-w-0 lg:flex-1 lg:overflow-y-auto'}`}>
        <div
          className={
            at.kept ? 'contents' : 'page grid-cols-[minmax(0,1fr)_13rem] gap-x-12 pb-16 max-lg:contents lg:grid'
          }
        >
          <nav
            aria-label={words.memory}
            className={`hidden lg:block ${at.kept ? 'w-56 shrink-0 overflow-y-auto border-r border-default px-3 pt-6 lg:min-h-0' : 'order-last'}`}
          >
            {at.kept && (
              <Button variant="ghost" size="sm" className="-ms-1" onClick={toFront}>
                <Icon name="arrow-left" size="sm" /> {words.library.tabs.kept}
              </Button>
            )}
            <h2 className={`px-2 pt-4 pb-1 ${SIDEBAR_HEADING}`}>{words.library.tabs.kept}</h2>
            <Places
              words={words}
              collections={collections}
              unplaced={unplaced > 0}
              at={asking ? undefined : category}
              onAll={choose}
              onCollection={collection}
            />
          </nav>
          {asking ? (
            <DossierView
              key={asking}
              words={words}
              lang={lang}
              subject={asking}
              dossier={dossier}
              answering={answering}
              problem={problem}
              onAsk={ask}
              onAnswer={() => void answer(asking)}
              onBack={leave}
              onMenu={onMenu}
              onOpenKept={(id) => void show(id)}
              onOpenItem={(id) => void openItem(id)}
              onCategory={collection}
            />
          ) : (
            <>
              <section
                aria-label={words.memory}
                className={`w-full min-w-0 flex-col ${at.kept ? 'hidden lg:flex lg:min-h-0 lg:w-[24rem] lg:flex-none lg:overflow-y-auto lg:border-r lg:border-default lg:px-6' : 'flex max-lg:px-5 max-lg:pt-[calc(1.5rem+env(safe-area-inset-top))]'}`}
              >
                {!at.kept && (
                  <div className="flex items-center gap-1">
                    <Button variant="ghost" className="-ms-3 me-auto max-lg:min-h-11" onClick={toFront}>
                      <Icon name="arrow-left" /> {words.library.tabs.kept}
                    </Button>
                    {tools}
                  </div>
                )}
                <header className={`flex flex-col gap-3 ${at.kept ? 'pt-14' : 'pt-2'}`}>
                  <div className="flex min-h-11 items-center gap-1">
                    <h1 className="min-w-0 page-title max-lg:line-clamp-2 max-lg:break-words lg:truncate">{name}</h1>
                    <HelpLink words={words} page="memory" topic={words.memory} className="me-auto" />
                    {at.kept && tools}
                  </div>
                  {(ordering || ordered) && (
                    <p role="status" className="text-meta text-muted">
                      {ordering ? words.orderingMemory : ordered}
                    </p>
                  )}
                  <TextsWaiting words={words} />
                  <label className="search-box">
                    <Icon name="search" size="sm" />
                    <input
                      type="search"
                      value={typed}
                      onChange={(e) => setTyped(e.target.value)}
                      aria-label={words.searchMemory}
                      placeholder={words.search}
                      maxLength={200}
                    />
                  </label>
                  {typed.trim() && (
                    <Button
                      variant="ghost"
                      className="-mt-1 -ms-3 max-w-full self-start max-lg:min-h-11"
                      onClick={() => ask(typed.trim())}
                    >
                      <Icon name="library" /> <span className="truncate">{words.askAbout(typed.trim())}</span>
                    </Button>
                  )}
                  {unplaced > 0 && (
                    <nav
                      aria-label={words.library.tabs.kept}
                      className="-mx-5 mt-1 flex gap-1.5 overflow-x-auto px-5 py-0.5 [scrollbar-width:none] lg:hidden"
                    >
                      {pill('', words.memoryAll)}
                      {pill('-', words.unplaced)}
                    </nav>
                  )}
                </header>
                <Problem>{problem}</Problem>
                <ul className="mt-3 pb-10">{rows}</ul>
                {next && (
                  <div className="pb-10">
                    <Button className="max-lg:min-h-11" onClick={() => void load(next)}>
                      {words.more}
                    </Button>
                  </div>
                )}
                {loaded && list.length === 0 && (
                  <div className="flex flex-col gap-1 px-6 py-10 text-center">
                    <p className="text-body font-semibold text-strong">{q ? words.noKeptFound : words.nothingKept}</p>
                    {!q && (
                      <>
                        <p className="text-meta text-muted">{words.nothingKeptBody}</p>
                        <Button className="mt-4 self-center" onClick={() => setKeeping(true)}>
                          {words.keepPage}
                        </Button>
                      </>
                    )}
                  </div>
                )}
                {choosing && (
                  <KeptBar
                    words={words}
                    ids={selection.ids}
                    shown={list}
                    collections={collections}
                    busy={changing}
                    onAll={() => void pickAll()}
                    onDo={changeMany}
                    onDone={selection.end}
                  />
                )}
              </section>
              <article
                aria-label={open?.title}
                className={`min-w-0 flex-1 bg-surface lg:overflow-y-auto lg:min-h-0 ${at.kept ? '' : 'hidden'}`}
              >
                {open && (
                  <KeptView
                    key={open.id}
                    words={words}
                    kept={open}
                    lang={lang}
                    collections={collections}
                    onBack={leave}
                    onCollect={(c, on) => change(() => file(open, c, on), open.id)}
                    onNote={(n) => void change(() => api.changeKept(open.id, { note: n }), open.id)}
                    onForget={() => void forget(open.id)}
                    onRead={async () => void (await change(() => api.keepPage(open.url, open.title), open.id))}
                    onMark={(quote, at, note) => void change(() => api.mark(open.id, { quote, at, note }), open.id)}
                    onMarkNote={(id, note) => void change(() => api.changeMark(id, { note }), open.id)}
                    onUnmark={(id) => void change(() => api.removeMark(id), open.id)}
                    onAsk={ai ? async (ask) => (await api.passage({ kept: open.id }, ask, lang)).text : undefined}
                    onShare={
                      demo
                        ? undefined
                        : async (how) => {
                            await (how === 'stop' ? api.unsharePage(open.id) : api.sharePage(open.id, how === 'renew'))
                            setRead((await api.kept(open.id)).kept)
                          }
                    }
                    related={links.related}
                    echoes={links.echoes}
                    onOpenKept={(id) => void show(id)}
                    onOpenItem={(id) => void openItem(id)}
                  />
                )}
              </article>
              {keepDialog}
              {over}
            </>
          )}
        </div>
      </div>
    </>
  )
}
