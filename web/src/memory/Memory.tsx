import { useCallback, useEffect, useRef, useState } from 'react'
import { api, Refusal, type Category, type Dossier, type Echo, type Kept, type Mark, type Route } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { ContinueRoute } from '../routes/ContinueRoute'
import { Button, Icon, Problem, SIDEBAR_HEADING } from '../ui'
import { startDrag } from '../reader/drag'
import { memoryAddress, stepBack, type MemoryAt } from '../reader/route'
import { CategoryTree, KeptRow } from './MemoryList'
import { DossierView } from './Dossier'
import { isAsked } from './Asked'
import { GoBackOver } from './GoBackOver'
import { KeepPage } from './KeepPage'
import { MemoryFront } from './MemoryFront'
import { KeptView } from './KeptView'

/** The memory as a library (design A, "Biblioteca", chosen by the maintainer): on a computer the categories as a tree
 * beside the list, on a phone the top categories as pills above it. A kept article opens as the article it is, over all
 * of this; what is none (a web page, a book) has a page of its own, beside the list or over it. */
export function Memory({
  words,
  lang,
  ai = false,
  demo = false,
  at,
  away = false,
  onAt,
  onMenu,
  onOut,
  onOpenItem,
  onRoute,
  onRoutes,
  onGalaxy,
  onFront,
}: {
  words: Words
  lang: string
  /** The person set up an AI, which can be asked about the words they select. */
  ai?: boolean
  demo?: boolean
  /** What it shows, which its address says. */
  at: MemoryAt
  /** An article is open over it. */
  away?: boolean
  /** Goes elsewhere in it, a step in the history, or instead of the step the person is on. */
  onAt: (to: MemoryAt, instead?: boolean) => void
  onMenu: () => void
  onOut: () => void
  /** Opens an article over the memory, which goes to `under` first when given; says whether it could. */
  onOpenItem: (id: number, under?: MemoryAt) => Promise<boolean>
  /** Opens a route. */
  onRoute: (id: number) => void
  /** The other ways through the memory. */
  onRoutes: () => void
  onGalaxy: () => void
  /** Says whether its first page is what shows. */
  onFront: (shown: boolean) => void
}) {
  const category = at.category ?? ''
  const asking = at.about
  const atFront = at.category === undefined && !at.kept && !asking
  const [marks, setMarks] = useState<Mark[]>([])
  const [typed, setTyped] = useState('')
  const [q, setQ] = useState('')
  const [list, setList] = useState<Kept[]>([])
  const [next, setNext] = useState<string>()
  const [loaded, setLoaded] = useState(false)
  const [categories, setCategories] = useState<Category[]>([])
  const [unplaced, setUnplaced] = useState(0)
  const [total, setTotal] = useState<number>()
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

  // The routes of the open kept thing, and whether it is being added to one.
  const [its, setIts] = useState<Route[]>([])
  const [continuing, setContinuing] = useState(false)
  // Keeping a web page by its address.
  const [keeping, setKeeping] = useState(false)
  // The texts still to read of what was brought in from another app.
  const [waiting, setWaiting] = useState(0)

  const reason = useCallback(
    (e: unknown): string => {
      if (e instanceof Refusal && e.status === 401) onOut()
      return e instanceof Refusal && e.message ? e.message : words.offline
    },
    [onOut, words.offline],
  )
  const failed = useCallback((e: unknown) => setProblem(reason(e)), [reason])

  const loadCategories = useCallback(async () => {
    try {
      const c = await api.categories()
      setCategories(c.categories)
      setUnplaced(c.unplaced)
      setTotal(c.unplaced + c.categories.filter((x) => !x.path.includes('/')).reduce((n, x) => n + x.n, 0))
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
    void loadCategories()
  }, [loadCategories])
  useEffect(() => {
    // oxlint-disable-next-line react/set-state-in-effect
    void load()
  }, [load])
  useEffect(() => {
    api.importing().then(
      (r) => setWaiting(r.waiting),
      () => {}, // only a count: the memory is there without it
    )
  }, [])
  useEffect(() => {
    if (waiting === 0) return
    const t = setInterval(() => {
      if (!document.hidden)
        void api.importing().then(
          (r) => setWaiting(r.waiting),
          () => {},
        )
    }, 30_000)
    return () => clearInterval(t)
  }, [waiting])
  useEffect(() => {
    const t = setTimeout(() => setQ(typed.trim()), 250)
    return () => clearTimeout(t)
  }, [typed])

  // Back from a list, the first page is as it opens; from something found on it, what was searched is still there.
  const [was, setWas] = useState(at)
  if (was !== at) {
    setWas(at)
    if (atFront && was.category !== undefined) {
      setTyped('')
      setQ('')
    }
  }
  useEffect(() => {
    onFront(atFront)
    // On a phone each of its pages starts at its top.
    window.scrollTo({ top: 0 })
  }, [atFront, onFront])
  // Going back over a few highlights, of a category or of all.
  const [sitting, setSitting] = useState<string>()
  useEffect(() => {
    if (!atFront || sitting !== undefined) return
    api.givenBack(6).then(
      (r) => setMarks((r.marks ?? []).filter((m) => !isAsked(m)).slice(0, 3)),
      () => {}, // the page is whole without them
    )
  }, [atFront, sitting])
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
      !category || (category === '-' ? !k.category : `${k.category}/`.startsWith(`${category}/`))
    api.kept(id).then(
      ({ kept }) => setList((l) => l.flatMap((k) => (k.id !== id ? [k] : held(kept) ? [kept] : []))),
      (e) => e instanceof Refusal && e.status === 404 && setList((l) => l.filter((k) => k.id !== id)),
    )
    void loadCategories()
    // Only on coming back.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [away])
  /** In the list, another category takes the place of the one shown, so that Back is on the first page. */
  const choose = (to: string) => onAt({ category: to }, at.category !== undefined && !at.kept && !asking)

  const look = useCallback(async (id: number) => {
    // Without a network the thing itself is on the device, and what is around it may not be.
    const [k, l, q] = await Promise.all([
      api.kept(id),
      api.related(id).catch(() => ({ related: [], echoes: [] })),
      api.routesFor(id).catch(() => ({ routes: [] })),
    ])
    return {
      itemId: k.kept.itemId,
      put: () => {
        setRead(k.kept)
        setLinks(l)
        setIts(q.routes.filter((r) => r.in))
        setContinuing(false)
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
      await Promise.all([load(), loadCategories(), open && look(open.id).then(({ put }) => put())])
    } catch (e) {
      failed(e)
    } finally {
      setOrdering(false)
    }
  }
  /** Changes something, then reads the open page, the list and the categories again. */
  async function change(work: () => Promise<unknown>, id: number) {
    try {
      await work()
      const [k] = await Promise.all([api.kept(id), load(), loadCategories()])
      setRead(k.kept)
    } catch (e) {
      failed(e)
    }
  }

  /** Puts a kept thing dragged onto a category there. */
  async function move(k: Kept, to: string) {
    try {
      await api.changeKept(k.id, { category: to })
      const [now] = await Promise.all([open?.id === k.id ? api.kept(k.id) : null, load(), loadCategories()])
      if (now) setRead(now.kept)
    } catch (e) {
      failed(e)
    }
  }

  async function forget(id: number) {
    try {
      await api.forget(id)
      leave()
      await Promise.all([load(), loadCategories()])
    } catch (e) {
      failed(e)
    }
  }

  // How many are in what is shown, as beside it in the tree.
  const shown = category === '' ? total : category === '-' ? unplaced : categories.find((c) => c.path === category)?.n
  const tops = categories.filter((c) => !c.path.includes('/'))
  const pill = (key: string, label: string) => (
    <button
      key={key}
      type="button"
      aria-current={category === key ? 'page' : undefined}
      onClick={() => choose(key)}
      className={`shrink-0 cursor-pointer rounded-full px-3 py-1 text-meta ${
        category === key ? 'bg-accent text-on-accent' : 'bg-surface text-default hover:bg-hover'
      }`}
    >
      {label}
    </button>
  )

  const rows = list.map((k) => (
    <KeptRow
      key={k.id}
      words={words}
      kept={k}
      lang={lang}
      active={at.kept === k.id}
      onOpen={() => void show(k.id, !!at.kept)}
      onGrab={(e) => startDrag(e, k.title, { onDrop: (c) => c !== k.category && void move(k, c) })}
    />
  ))
  const found = (
    <>
      <ul className="-mx-3 mt-6 flex flex-col gap-1">{rows}</ul>
      {next && (
        <Button className="mt-4" onClick={() => void load(next)}>
          {words.more}
        </Button>
      )}
      {loaded && list.length === 0 && <p className="mt-2 text-body text-muted">{words.noKeptFound}</p>}
    </>
  )
  const keepDialog = keeping && (
    <KeepPage
      words={words}
      onClose={() => setKeeping(false)}
      onImported={(r) => {
        setKeeping(false)
        setWaiting(r.waiting)
        choose(r.from)
        void Promise.all([load(), loadCategories()])
      }}
      onKept={(k) => {
        setKeeping(false)
        void show(k.id)
        void Promise.all([load(), loadCategories()])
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
  if (atFront)
    return (
      <>
        <MemoryFront
          words={words}
          marks={marks}
          categories={categories}
          unplaced={unplaced > 0}
          total={total}
          typed={typed}
          onTyped={setTyped}
          found={q && typed.trim() ? found : undefined}
          onAsk={ask}
          onShelf={choose}
          onOpenKept={(id) => void show(id)}
          onKeep={() => setKeeping(true)}
          onGoBackOver={() => setSitting('')}
          onRoutes={onRoutes}
          onGalaxy={onGalaxy}
          onMenu={onMenu}
        />
        <Problem>{problem}</Problem>
        {keepDialog}
        {over}
      </>
    )

  return (
    <>
      <nav
        aria-label={words.memory}
        className="hidden w-56 shrink-0 overflow-y-auto border-r border-default px-3 pt-6 lg:block lg:min-h-0"
      >
        <Button variant="ghost" size="sm" className="-ms-1" onClick={toFront}>
          <Icon name="arrow-left" size="sm" /> {words.memory}
        </Button>
        <h2 className={`px-2 pt-4 pb-1 ${SIDEBAR_HEADING}`}>{words.category}</h2>
        <CategoryTree
          words={words}
          categories={categories}
          unplaced={unplaced}
          total={total}
          category={asking ? undefined : category}
          onCategory={choose}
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
          onCategory={choose}
        />
      ) : (
        <>
          <section
            aria-label={words.memory}
            className={`w-full flex-col lg:flex lg:min-h-0 lg:overflow-y-auto ${at.kept ? 'hidden lg:w-[24rem] lg:flex-none lg:border-r lg:border-default' : 'flex lg:*:w-full lg:*:max-w-[56rem]'}`}
          >
            <header className="flex flex-col gap-3 px-4 pt-4 pb-3 max-lg:px-5 max-lg:pt-[env(safe-area-inset-top)] lg:px-6 lg:pt-6">
              {/* On a phone: the bar with the menu, the actions and the help, then the title large (phone-look). */}
              <div className="flex items-center gap-2 max-lg:flex-wrap max-lg:gap-x-1 max-lg:gap-y-0">
                <Button
                  variant="ghost"
                  className="ui-btn--icon -ml-2 size-11 lg:hidden"
                  aria-label={words.back}
                  onClick={toFront}
                >
                  <Icon name="arrow-left" />
                </Button>
                <h1 className="text-h1 text-strong max-lg:order-10 max-lg:mt-1 max-lg:basis-full max-lg:text-display">
                  {category === '-' ? words.unplaced : category.split('/').at(-1) || words.memoryAll}
                </h1>
                {shown !== undefined && shown > 0 && (
                  <span className="mt-1 text-meta text-muted tabular-nums max-lg:hidden">{shown}</span>
                )}
                <HelpLink words={words} page="memory" topic={words.memory} className="max-lg:order-2 max-lg:-me-2" />
                <span className="ml-auto flex items-center gap-1 max-lg:order-1">
                  {total !== undefined && total > 0 && (
                    <Button
                      variant="ghost"
                      size="sm"
                      data-tip={words.orderMemoryHint}
                      disabled={ordering}
                      onClick={() => void order()}
                    >
                      <Icon name="sparkles" size="sm" />
                      <span className="max-lg:sr-only">{words.orderMemory}</span>
                    </Button>
                  )}
                  {category !== '-' && list.some((k) => k.markCount > 0) && (
                    <Button
                      variant="ghost"
                      size="sm"
                      className="ui-btn--icon"
                      aria-label={words.goBackOver}
                      onClick={() => setSitting(category)}
                    >
                      <Icon name="rotate-cw" />
                    </Button>
                  )}
                  <Button
                    variant="ghost"
                    size="sm"
                    className="ui-btn--icon"
                    aria-label={words.keepPage}

                    onClick={() => setKeeping(true)}
                  >
                    <Icon name="plus" />
                  </Button>
                </span>
              </div>
              {ordered && (
                <p role="status" className="text-meta text-muted">
                  {ordered}
                </p>
              )}
              {waiting > 0 && (
                <p role="status" className="text-meta text-muted">
                  {words.textsWaiting(waiting)}
                </p>
              )}
              <label className="flex items-center gap-2 rounded-control bg-sunken px-3 py-2 text-body max-lg:min-h-11 max-lg:rounded-xl max-lg:bg-surface">
                <Icon name="search" size="sm" className="text-muted" />
                <input
                  type="search"
                  value={typed}
                  onChange={(e) => setTyped(e.target.value)}
                  aria-label={words.searchMemory}
                  placeholder={words.searchMemory}
                  maxLength={200}
                  className="min-w-0 flex-1 bg-transparent text-body text-default outline-none placeholder:text-faint"
                />
              </label>
              {typed.trim() && (
                <button
                  type="button"
                  onClick={() => ask(typed.trim())}
                  className="-mt-1 flex min-h-11 cursor-pointer items-center gap-2 rounded-control px-3 text-left text-body text-accent hover:bg-hover"
                >
                  <Icon name="library" size="sm" className="shrink-0" />
                  <span className="min-w-0 truncate">{words.askAbout(typed.trim())}</span>
                </button>
              )}
              {tops.length > 0 && (
                <nav aria-label={words.category} className="-mx-4 flex gap-1.5 overflow-x-auto px-4 pb-0.5 lg:hidden">
                  {pill('', words.memoryAll)}
                  {tops.map((c) => pill(c.path, c.path))}
                  {unplaced > 0 && pill('-', words.unplaced)}
                </nav>
              )}
            </header>
            <Problem>{problem}</Problem>
            <ul className="phone-group flex flex-col max-lg:mb-10 lg:gap-1 lg:px-4 lg:pb-10">{rows}</ul>
            {next && (
              <div className="px-6 pb-10">
                <Button onClick={() => void load(next)}>{words.more}</Button>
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
          </section>
          <article
            aria-label={open?.title}
            className={`min-w-0 flex-1 overflow-y-auto bg-surface lg:min-h-0 ${at.kept ? '' : 'hidden'}`}
          >
            {open && (
              <KeptView
                key={open.id}
                words={words}
                kept={open}
                lang={lang}
                categories={categories}
                onBack={leave}
                onPlace={(c) => void change(() => api.changeKept(open.id, { category: c }), open.id)}
                onNote={(n) => void change(() => api.changeKept(open.id, { note: n }), open.id)}
                onForget={() => void forget(open.id)}
                onRead={() => change(() => api.keepPage(open.url, open.title), open.id)}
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
                routes={its}
                onRoute={onRoute}
                onContinue={() => setContinuing(true)}
                onOpenKept={(id) => void show(id)}
                onOpenItem={(id) => void openItem(id)}
              />
            )}
          </article>
          {keepDialog}
          {over}
          {open && continuing && (
            <ContinueRoute
              key={open.id}
              words={words}
              keptId={open.id}
              onChanged={() => void api.routesFor(open.id).then((q) => setIts(q.routes.filter((r) => r.in)), failed)}
              onClose={() => setContinuing(false)}
            />
          )}
        </>
      )}
    </>
  )
}
