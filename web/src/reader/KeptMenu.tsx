import { useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react'
import { flushSync } from 'react-dom'
import { api, Refusal, type Category, type Kept } from '../api'
import type { Words } from '../i18n/words'
import { SharePage } from '../memory/SharePage'
import { Button, Icon, Problem } from '../ui'
import { Popover } from './DecideMenus'
import { Dialog } from './Dialog'

/** What the memory holds of the open article, without leaving it: a menu under the bar on a computer, a sheet on a
 * phone. */
export function KeptMenu({
  words,
  keptId,
  wide,
  demo = false,
  atEnd = false,
  onForgotten,
  onPlaced,
  onMark,
  onProblem,
  onClose,
}: {
  words: Words
  keptId: number
  /** Room for a menu under the bar; else a sheet. */
  wide: boolean
  demo?: boolean
  /** At the end of a line, once it is wide: the menu hangs from there. */
  atEnd?: boolean
  /** It was taken out of the memory. */
  onForgotten: () => void
  onPlaced?: (category: string) => void
  /** Goes to a highlight, where its text is not on the page. */
  onMark?: () => void
  /** What was changed was not saved, and the menu is gone: the page says it. */
  onProblem: (problem: string) => void
  onClose: () => void
}) {
  const [kept, setKept] = useState<Kept>()
  const [categories, setCategories] = useState<Category[]>([])
  const [sharing, setSharing] = useState(false)
  const [problem, setProblem] = useState('')
  const gone = useRef(false)
  useEffect(() => {
    gone.current = false
    return () => {
      gone.current = true
    }
  }, [])
  useEffect(() => {
    let on = true
    api.kept(keptId).then(
      (r) => on && setKept(r.kept),
      () => on && setProblem(words.offline),
    )
    api.categories().then(
      (r) => on && setCategories(r.categories),
      () => {}, // one can be written without them
    )
    return () => {
      on = false
    }
  }, [keptId, words.offline])

  async function work(run: () => Promise<unknown>): Promise<boolean> {
    try {
      await run()
      setProblem('')
      return true
    } catch (e) {
      const why = e instanceof Refusal && e.message ? e.message : words.offline
      if (gone.current) onProblem(why)
      else setProblem(why)
      return false
    }
  }
  async function change(c: { category?: string; note?: string }) {
    await work(async () => {
      await api.changeKept(keptId, c)
      setKept((await api.kept(keptId)).kept)
      if (c.category !== undefined) onPlaced?.(c.category)
    })
  }

  if (sharing && kept)
    return (
      <SharePage
        words={words}
        kept={kept}
        onShare={
          demo
            ? undefined
            : async (how) => {
                await (how === 'stop' ? api.unsharePage(keptId) : api.sharePage(keptId, how === 'renew'))
                setKept((await api.kept(keptId)).kept)
              }
        }
        onClose={onClose}
      />
    )
  const panel = (
    <>
      {kept && (
        <KeptPanel
          words={words}
          kept={kept}
          categories={categories}
          onPlace={(category) => void change({ category })}
          onNote={(note) => void change({ note })}
          onMark={(id) => {
            // Nothing behind an open sheet can be scrolled to.
            flushSync(onClose)
            if (onMark) return onMark()
            document.querySelector(`mark[data-mark="${id}"]`)?.scrollIntoView({ block: 'center' })
          }}
          onShare={() => setSharing(true)}
          onForget={() => void work(() => api.forget(keptId)).then((done) => done && onForgotten())}
        />
      )}
      <Problem>{problem}</Problem>
    </>
  )
  return wide ? (
    <Popover
      className={`w-80 ${atEnd ? 'start-0 end-auto @2xl:start-auto @2xl:end-0' : 'start-0 end-auto!'}`}
      onClose={onClose}
    >
      {panel}
    </Popover>
  ) : (
    <Dialog title={words.kept} words={words} onClose={onClose} sheet>
      <div className="-mx-2 -mt-2">{panel}</div>
    </Dialog>
  )
}

/** Its note, its category, its highlights, and what can be done with it. */
export function KeptPanel({
  words,
  kept: k,
  categories,
  onPlace,
  onNote,
  onMark,
  onShare,
  onForget,
}: {
  words: Words
  kept: Kept
  categories: Category[]
  onPlace: (category: string) => void
  onNote: (note: string) => void
  /** Goes to a highlight in the text. */
  onMark: (id: number) => void
  onShare: () => void
  onForget: () => void
}) {
  const [placing, setPlacing] = useState(false)
  const [path, setPath] = useState(k.category)
  const [note, setNote] = useState(k.note ?? '')
  const [sure, setSure] = useState(false)
  // A click outside, or Escape, takes the menu away before the field says it was left.
  const latest = useRef({ note, saved: k.note ?? '', onNote })
  useEffect(() => {
    latest.current = { note, saved: k.note ?? '', onNote }
  })
  useEffect(
    () => () => {
      const { note, saved, onNote } = latest.current
      if (note.trim() !== saved) onNote(note.trim())
    },
    [],
  )

  function place(e: FormEvent) {
    e.preventDefault()
    setPlacing(false)
    if (path !== k.category) onPlace(path)
  }
  return (
    <div role="group" aria-label={words.kept} className="flex flex-col">
      <textarea
        value={note}
        onChange={(e) => setNote(e.target.value)}
        onBlur={() => note.trim() !== (k.note ?? '') && onNote(note.trim())}
        aria-label={words.keptNote}
        placeholder={words.keptNote}
        maxLength={4000}
        rows={note ? 3 : 1}
        className="m-1 resize-none rounded-control bg-sunken px-2.5 py-2 text-body text-default outline-none placeholder:text-muted focus:ring-2 focus:ring-focus/30 max-lg:mx-2 max-lg:py-3"
      />
      {placing ? (
        <form className="flex items-center gap-2 p-1 max-lg:px-2" onSubmit={place}>
          <input
            autoFocus
            value={path}
            onChange={(e) => setPath(e.target.value)}
            aria-label={words.category}
            placeholder={words.categoryHint}
            list="kept-categories"
            maxLength={120}
            className="ui-input min-w-0 flex-1 max-lg:min-h-11"
          />
          <datalist id="kept-categories">
            {categories.map((c) => (
              <option key={c.path} value={c.path} />
            ))}
          </datalist>
          <Button variant="primary" size="sm" type="submit" className="max-lg:min-h-11">
            {words.save}
          </Button>
        </form>
      ) : (
        <Row icon="folder" label={words.category} onClick={() => setPlacing(true)}>
          {k.category ? k.category.split('/').join(' › ') : words.unplaced}
        </Row>
      )}
      <Row icon="share-2" onClick={onShare}>
        {k.page ? words.outShared : words.outOf}
      </Row>
      <Row
        icon="trash-2"
        danger={sure}
        onBlur={() => setSure(false)}
        onClick={() => (sure ? onForget() : setSure(true))}
      >
        {sure ? words.forgetSure : words.forget}
      </Row>
      {k.marks.length > 0 && (
        <section aria-labelledby="kept-marks" className="mt-1 border-t border-soft pt-1">
          <h3 id="kept-marks" className="px-2.5 py-1.5 text-meta text-muted max-lg:px-2">
            {words.marks}
          </h3>
          <ul className="max-h-60 overflow-y-auto">
            {k.marks.map((m) => (
              <li key={m.id}>
                <button
                  type="button"
                  onClick={() => onMark(m.id)}
                  className="w-full cursor-pointer rounded-control px-2.5 py-1.5 text-left hover:bg-hover focus-visible:-outline-offset-2 max-lg:min-h-11 max-lg:px-2"
                >
                  <span className="block border-l-2 border-accent pl-3 text-meta">
                    <span className="line-clamp-2 text-default">{m.quote}</span>
                    {m.note && <span className="line-clamp-2 text-muted">{m.note}</span>}
                  </span>
                </button>
              </li>
            ))}
          </ul>
        </section>
      )}
    </div>
  )
}

function Row({
  icon,
  label,
  danger,
  onClick,
  onBlur,
  children,
}: {
  icon: 'folder' | 'share-2' | 'trash-2'
  /** What the words are, when they do not say it. */
  label?: string
  danger?: boolean
  onClick: () => void
  onBlur?: () => void
  children: ReactNode
}) {
  return (
    <button
      type="button"
      data-tip={label}
      onClick={onClick}
      onBlur={onBlur}
      className={`flex min-h-9 w-full cursor-pointer items-center gap-3 rounded-control px-2.5 text-left text-body hover:bg-hover max-lg:min-h-12 max-lg:px-2 ${danger ? 'text-danger' : 'text-default'}`}
    >
      <Icon name={icon} size="sm" className={`shrink-0 ${danger ? '' : 'text-muted'}`} />
      {label && <span className="sr-only">{label}: </span>}
      <span className="min-w-0 flex-1 truncate">{children}</span>
    </button>
  )
}
