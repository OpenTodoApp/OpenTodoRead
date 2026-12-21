import { useCallback, useEffect, useState } from 'react'
import {
  api,
  Refusal,
  type Category,
  type Dossier,
  type Echo,
  type Kept,
  type Question,
  type QuestionFor,
} from '../api'
import type { Words } from '../i18n/words'
import { Button, hueOf, Icon, Problem, SIDEBAR_HEADING, SidebarGroup, SidebarItem } from '../ui'
import { ContinueQuestion } from './ContinueQuestion'
import { CategoryTree, KeptRow } from './MemoryList'
import { DossierView } from './Dossier'
import { KeptView } from './KeptView'
import { QuestionPane } from './QuestionPane'

/** The memory as a library (design A, "Biblioteca", chosen by the maintainer): on a computer the categories as a tree
 * beside the list and the kept page on the right; on a phone the top categories as pills above the list, and the page
 * over it. It takes the place of the list and the article. */
export function Memory({
  words,
  lang,
  open: opened,
  onMenu,
  onOut,
  onOpenItem,
  about,
}: {
  words: Words
  lang: string
  /** A subject to ask about at once: what the person knows of a page shared to Read. */
  about?: string
  /** A kept thing to open first. */
  open?: number
  onMenu: () => void
  onOut: () => void
  /** Opens an article in the reader. */
  onOpenItem?: (id: number) => void
}) {
  const [category, setCategory] = useState('')
  const [typed, setTyped] = useState('')
  const [q, setQ] = useState('')
  const [list, setList] = useState<Kept[]>([])
  const [next, setNext] = useState<string>()
  const [loaded, setLoaded] = useState(false)
  const [categories, setCategories] = useState<Category[]>([])
  const [unplaced, setUnplaced] = useState(0)
  const [total, setTotal] = useState<number>()
  const [open, setOpen] = useState<Kept | null>(null)
  const [links, setLinks] = useState<{ related: Kept[]; echoes: Echo[] }>({ related: [], echoes: [] })
  const [problem, setProblem] = useState('')
  const [ordering, setOrdering] = useState(false)
  const [ordered, setOrdered] = useState('')
  // Asking what the person knows of a subject: the dossier takes the place of the list and the page.
  const [asking, setAsking] = useState<string | null>(null)
  const [dossier, setDossier] = useState<Dossier>()
  const [answering, setAnswering] = useState(false)

  // The questions the person carries. The page of one (or of a new one) takes the place of the list and the page too.
  const [questions, setQuestions] = useState<Question[]>([])
  const [question, setQuestion] = useState<number | 'new' | null>(null)
  // The questions of the open kept thing, and whether it is being added to one.
  const [its, setIts] = useState<QuestionFor[]>([])
  const [continuing, setContinuing] = useState(false)

  const reason = useCallback(
    (e: unknown): string => {
      if (e instanceof Refusal && e.status === 401) onOut()
      return e instanceof Refusal && e.message ? e.message : words.offline
    },
    [onOut, words.offline],
  )
  const failed = useCallback((e: unknown) => setProblem(reason(e)), [reason])

  const loadQuestions = useCallback(async () => {
    try {
      setQuestions((await api.questions()).questions)
    } catch (e) {
      failed(e)
    }
  }, [failed])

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
    // oxlint-disable-next-line react/set-state-in-effect
    void loadQuestions()
  }, [loadCategories, loadQuestions])
  useEffect(() => {
    // oxlint-disable-next-line react/set-state-in-effect
    void load()
  }, [load])
  useEffect(() => {
    const t = setTimeout(() => setQ(typed.trim()), 250)
    return () => clearTimeout(t)
  }, [typed])

  async function show(id: number) {
    try {
      const [k, l, q] = await Promise.all([api.kept(id), api.related(id), api.questionsFor(id)])
      setOpen(k.kept)
      setLinks(l)
      setIts(q.questions)
      setContinuing(false)
    } catch (e) {
      failed(e)
    }
  }

  useEffect(() => {
    // oxlint-disable-next-line react/set-state-in-effect
    if (about) void ask(about)
    // Once, for the address it opened with.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [about])

  async function ask(subject: string, answer = false) {
    setAsking(subject)
    if (answer) setAnswering(true)
    else setDossier(undefined)
    try {
      setDossier(await api.askMemory(subject, answer, lang))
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
      setOrdered(words.ordered(r.placed))
      await Promise.all([load(), loadCategories(), open ? show(open.id) : null])
    } catch (e) {
      failed(e)
    } finally {
      setOrdering(false)
    }
  }
  useEffect(() => {
    // oxlint-disable-next-line react/set-state-in-effect
    if (opened) void show(opened)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [opened])

  /** Changes something, then reads the open page, the list and the categories again. */
  async function change(work: () => Promise<unknown>, id: number) {
    try {
      await work()
      const [k] = await Promise.all([api.kept(id), load(), loadCategories()])
      setOpen(k.kept)
    } catch (e) {
      failed(e)
    }
  }

  async function forget(id: number) {
    try {
      await api.forget(id)
      setOpen(null)
      await Promise.all([load(), loadCategories(), loadQuestions()])
    } catch (e) {
      failed(e)
    }
  }

  function goQuestion(to: number | 'new') {
    setAsking(null)
    setOpen(null)
    setQuestion(to)
    window.scrollTo({ top: 0 }) // on a phone the question replaces the list
  }

  const tops = categories.filter((c) => !c.path.includes('/'))
  const pill = (key: string, label: string) => (
    <button
      key={key}
      type="button"
      aria-current={category === key ? 'page' : undefined}
      onClick={() => setCategory(key)}
      className={`shrink-0 cursor-pointer rounded-full px-3 py-1 text-meta ${
        category === key ? 'bg-accent text-on-accent' : 'bg-surface text-default hover:bg-hover'
      }`}
    >
      {label}
    </button>
  )

  return (
    <>
      <nav
        aria-label={words.memory}
        className="hidden w-56 shrink-0 overflow-y-auto border-r border-default px-3 pt-6 lg:block lg:min-h-0"
      >
        <SidebarGroup
          title={words.questions}
          actions={
            <Button
              variant="ghost"
              size="sm"
              className="ui-btn--icon"
              aria-label={words.newQuestion}
              title={words.newQuestion}
              onClick={() => goQuestion('new')}
            >
              <Icon name="plus" size="sm" />
            </Button>
          }
        >
          {questions.map((q) => (
            <SidebarItem
              key={q.id}
              label={q.title}
              title={q.title}
              leading={
                <span aria-hidden="true" data-hue={hueOf(q.title)} className="size-2 rounded-full bg-hue-solid" />
              }
              count={q.articles}
              active={question === q.id}
              onClick={() => goQuestion(q.id)}
            />
          ))}
        </SidebarGroup>
        <h2 className={`px-2 pt-4 pb-1 ${SIDEBAR_HEADING}`}>{words.category}</h2>
        <CategoryTree
          words={words}
          categories={categories}
          unplaced={unplaced}
          total={total}
          category={question === null && asking === null ? category : undefined}
          onCategory={(c) => {
            setAsking(null)
            setQuestion(null)
            setCategory(c)
            setOpen(null)
          }}
        />
      </nav>
      {question !== null ? (
        <section aria-label={words.questions} className="min-w-0 flex-1 bg-surface lg:min-h-0 lg:overflow-y-auto">
          <QuestionPane
            key={question}
            words={words}
            lang={lang}
            id={question === 'new' ? undefined : question}
            reason={reason}
            onOpened={goQuestion}
            onChanged={() => void loadQuestions()}
            onBack={() => setQuestion(null)}
            onOpenKept={(id) => {
              setQuestion(null)
              void show(id)
            }}
          />
        </section>
      ) : asking !== null ? (
        <DossierView
          key={asking}
          words={words}
          lang={lang}
          subject={asking}
          dossier={dossier}
          answering={answering}
          problem={problem}
          onAsk={(subject) => void ask(subject)}
          onAnswer={() => void ask(asking, true)}
          onBack={() => setAsking(null)}
          onMenu={onMenu}
          onOpenKept={(id) => {
            setAsking(null)
            void show(id)
          }}
          onOpenItem={onOpenItem}
          onCategory={(c) => {
            setAsking(null)
            setCategory(c)
            setOpen(null)
          }}
        />
      ) : (
        <>
          <section
            aria-label={words.memory}
            className={`w-full flex-col lg:flex lg:min-h-0 lg:w-[24rem] lg:flex-none lg:overflow-y-auto lg:border-r lg:border-default ${open ? 'hidden' : 'flex'}`}
          >
            <header className="flex flex-col gap-3 px-4 pt-4 pb-3 lg:px-6 lg:pt-6">
              <div className="flex items-center gap-2">
                <Button
                  variant="ghost"
                  size="sm"
                  className="ui-btn--icon -ml-2 lg:hidden"
                  aria-label={words.menu}
                  onClick={onMenu}
                >
                  <Icon name="menu" />
                </Button>
                <h1 className="text-h1 text-strong">{words.memory}</h1>
                {total !== undefined && total > 0 && (
                  <span className="mt-1 text-meta text-muted tabular-nums">{total}</span>
                )}
                {total !== undefined && total > 0 && (
                  <span className="ml-auto flex items-center gap-2">
                    {ordered && (
                      <span role="status" className="text-meta text-muted">
                        {ordered}
                      </span>
                    )}
                    <Button
                      variant="ghost"
                      size="sm"
                      title={words.orderMemoryHint}
                      disabled={ordering}
                      onClick={() => void order()}
                    >
                      <Icon name="sparkles" size="sm" />
                      {words.orderMemory}
                    </Button>
                  </span>
                )}
              </div>
              <label className="flex items-center gap-2 rounded-control bg-sunken px-3 py-2 text-body">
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
                  onClick={() => void ask(typed.trim())}
                  className="-mt-1 flex min-h-11 cursor-pointer items-center gap-2 rounded-control px-3 text-left text-body text-accent hover:bg-hover"
                >
                  <Icon name="library" size="sm" className="shrink-0" />
                  <span className="min-w-0 truncate">{words.askAbout(typed.trim())}</span>
                </button>
              )}
              <nav aria-label={words.questions} className="-mx-4 flex gap-1.5 overflow-x-auto px-4 lg:hidden">
                {questions.map((q) => (
                  <button
                    key={q.id}
                    type="button"
                    onClick={() => goQuestion(q.id)}
                    className="flex min-h-11 max-w-64 shrink-0 cursor-pointer items-center gap-2 rounded-control border border-default bg-surface px-3 text-body text-default"
                  >
                    <span
                      aria-hidden="true"
                      data-hue={hueOf(q.title)}
                      className="size-2 shrink-0 rounded-full bg-hue-solid"
                    />
                    <span className="truncate">{q.title}</span>
                  </button>
                ))}
                <Button variant="ghost" className="min-h-11 shrink-0" onClick={() => goQuestion('new')}>
                  <Icon name="plus" size="sm" />
                  {words.newQuestion}
                </Button>
              </nav>
              {tops.length > 0 && (
                <nav aria-label={words.category} className="-mx-4 flex gap-1.5 overflow-x-auto px-4 pb-0.5 lg:hidden">
                  {pill('', words.memoryAll)}
                  {tops.map((c) => pill(c.path, c.path))}
                  {unplaced > 0 && pill('-', words.unplaced)}
                </nav>
              )}
            </header>
            <Problem>{problem}</Problem>
            <ul className="flex flex-col gap-1 px-2 pb-10 lg:px-4">
              {list.map((k) => (
                <KeptRow
                  key={k.id}
                  words={words}
                  kept={k}
                  lang={lang}
                  active={open?.id === k.id}
                  onOpen={() => void show(k.id)}
                />
              ))}
            </ul>
            {next && (
              <div className="px-6 pb-10">
                <Button onClick={() => void load(next)}>{words.more}</Button>
              </div>
            )}
            {loaded && list.length === 0 && (
              <div className="flex flex-col gap-1 px-6 py-10 text-center">
                <p className="text-body font-semibold text-strong">{q ? words.noKeptFound : words.nothingKept}</p>
                {!q && <p className="text-meta text-muted">{words.nothingKeptBody}</p>}
              </div>
            )}
          </section>
          <article
            aria-label={open?.title}
            className={`min-w-0 flex-1 overflow-y-auto bg-surface lg:block lg:min-h-0 lg:min-w-0 lg:flex-1 ${open ? 'block' : 'hidden'}`}
          >
            {open ? (
              <KeptView
                key={open.id}
                words={words}
                kept={open}
                lang={lang}
                categories={categories}
                onBack={() => setOpen(null)}
                onPlace={(c) => void change(() => api.changeKept(open.id, { category: c }), open.id)}
                onNote={(n) => void change(() => api.changeKept(open.id, { note: n }), open.id)}
                onForget={() => void forget(open.id)}
                onMark={(quote, at, note) => void change(() => api.mark(open.id, { quote, at, note }), open.id)}
                onMarkNote={(id, note) => void change(() => api.changeMark(id, note), open.id)}
                onUnmark={(id) => void change(() => api.removeMark(id), open.id)}
                related={links.related}
                echoes={links.echoes}
                questions={its.filter((q) => q.in)}
                onQuestion={goQuestion}
                onContinue={() => setContinuing(true)}
                onOpenKept={(id) => void show(id)}
                onOpenItem={onOpenItem}
              />
            ) : (
              <p className="flex h-full items-center justify-center p-10 text-center text-meta text-faint">
                {words.keepHint}
              </p>
            )}
          </article>
          {open && continuing && (
            <ContinueQuestion
              key={open.id}
              words={words}
              keptId={open.id}
              onAdded={() => {
                void loadQuestions()
                void show(open.id)
              }}
              onClose={() => setContinuing(false)}
            />
          )}
        </>
      )}
    </>
  )
}
