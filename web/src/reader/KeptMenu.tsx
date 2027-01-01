import { useEffect, useRef, useState, type ReactNode } from 'react'
import { flushSync } from 'react-dom'
import { api, Refusal, type Kept } from '../api'
import type { Words } from '../i18n/words'
import { SharePage } from '../memory/SharePage'
import { Icon, Problem } from '../ui'
import { levels } from './collections'
import { CollectMenu, Popover } from './DecideMenus'
import { Dialog } from './Dialog'
import { bringMark } from './places'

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
  /** The collections it is in now. */
  onPlaced?: (collections: string[]) => void
  /** Goes to a highlight, where its text is not on the page. */
  onMark?: () => void
  /** What was changed was not saved, and the menu is gone: the page says it. */
  onProblem: (problem: string) => void
  onClose: () => void
}) {
  const [kept, setKept] = useState<Kept>()
  const [collections, setCollections] = useState<string[]>([])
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
    api.labels().then(
      (r) => on && setCollections(r.labels.map((l) => l.label)),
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
  const note = (note: string) =>
    work(async () => {
      await api.changeKept(keptId, { note })
      setKept((await api.kept(keptId)).kept)
    })
  const collect = (c: string, on: boolean) =>
    work(async () => {
      await file(kept!, c, on)
      const now = (await api.kept(keptId)).kept
      setKept(now)
      onPlaced?.(now.collections)
    })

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
          collections={collections}
          onCollect={collect}
          onNote={(text) => void note(text)}
          onMark={(id) => {
            // Nothing behind an open sheet can be scrolled to.
            flushSync(onClose)
            if (onMark) return onMark()
            bringMark(id)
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

/** Puts something kept in a collection, or takes it out: an article can be in many, a page or a book in one. */
export const file = (k: Kept, collection: string, on: boolean) =>
  k.itemId ? api.label(k.itemId, collection, on) : api.changeKept(k.id, { category: on ? collection : '' })

/** Its note, its collections, its highlights, and what can be done with it. */
export function KeptPanel({
  words,
  kept: k,
  collections,
  onCollect,
  onNote,
  onMark,
  onShare,
  onForget,
}: {
  words: Words
  kept: Kept
  /** Every collection there is. */
  collections: string[]
  /** Puts it in one or takes it out, and says whether that was saved. */
  onCollect: (collection: string, on: boolean) => Promise<boolean>
  onNote: (note: string) => void
  /** Goes to a highlight in the text. */
  onMark: (id: number) => void
  onShare: () => void
  onForget: () => void
}) {
  const [placing, setPlacing] = useState(false)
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
      <Row icon="layers" label={words.narrow.collection} expanded={placing} onClick={() => setPlacing(!placing)}>
        {k.collections.length > 0 ? k.collections.map(levels).join(', ') : words.inNone}
      </Row>
      {placing && (
        <div className="mb-1 border-b border-soft pb-1">
          <CollectMenu
            words={words}
            collections={collections}
            chosen={k.collections}
            about={k.itemId ? { ids: [k.itemId] } : { kept: [k.id] }}
            onChoose={onCollect}
            onClose={() => setPlacing(false)}
          />
        </div>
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
  expanded,
  onClick,
  onBlur,
  children,
}: {
  icon: 'layers' | 'share-2' | 'trash-2'
  /** What the words are, when they do not say it. */
  label?: string
  danger?: boolean
  /** For one that opens something under it. */
  expanded?: boolean
  onClick: () => void
  onBlur?: () => void
  children: ReactNode
}) {
  return (
    <button
      type="button"
      data-tip={label}
      aria-expanded={expanded}
      onClick={onClick}
      onBlur={onBlur}
      className={`flex min-h-9 w-full cursor-pointer items-center gap-3 rounded-control px-2.5 text-left text-body hover:bg-hover max-lg:min-h-12 max-lg:px-2 ${danger ? 'text-danger' : 'text-default'}`}
    >
      <Icon name={icon} size="sm" className={`shrink-0 ${danger ? '' : 'text-muted'}`} />
      {label && <span className="sr-only">{label}: </span>}
      <span className="min-w-0 flex-1 truncate">{children}</span>
      {expanded !== undefined && (
        <Icon
          name="chevron-right"
          size="xs"
          className={`shrink-0 text-muted ${expanded ? '-rotate-90' : 'rotate-90'}`}
        />
      )}
    </button>
  )
}
