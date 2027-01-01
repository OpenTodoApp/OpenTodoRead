import { useRef, useState, type KeyboardEvent, type PointerEvent as Press, type Ref } from 'react'
import { api, tableTextAt, type Table, type TableBlock, type TableCard } from '../api'
import type { Words } from '../i18n/words'
import { Button, copyText, Icon, Markdown, type IconName } from '../ui'
import { Growing } from './CardFace'
import { cited, onTable, type Caret } from './cards'

/** The words of a piece that is only a heading, as Markdown writes one; undefined of any other. */
const headingOf = (words: string) => /^#{1,3} ([^\n]*)$/.exec(words)?.[1]

/** The text beside the table: words of the person, with the highlights and the articles they take from it between them.
 * The sources gather at its end by themselves. */
export function Writing({
  ref,
  table,
  words,
  lang,
  dropAt,
  onPage,
  onCaret,
  onCard,
  onGrab,
  onProblem,
}: {
  ref?: Ref<HTMLElement>
  table: Table
  words: Words
  lang: string
  /** Where what is dragged would go, as the block it comes before. */
  dropAt?: number
  onPage: (page: TableBlock[], of?: string) => void
  /** Where the person is writing: what is put in the text goes there. */
  onCaret: (at: Caret | undefined) => void
  onCard: (id: string) => void
  onGrab: (card: TableCard, e: Press) => void
  onProblem: (e: unknown) => void
}) {
  const w = words.tables
  const [reading, setReading] = useState(false)
  const [copied, setCopied] = useState(false)
  /** The card pressed last, whose ways to be moved are in sight also under a finger. */
  const [active, setActive] = useState<string>()
  const read = useRef<HTMLDivElement>(null)
  const fields = useRef<HTMLDivElement>(null)
  const { page } = table
  const { numbers, sources } = cited(table)
  const at = (id?: string) => table.cards.find((c) => c.id === id)
  const name = table.name || w.untitled
  const bare = !page.some((b) => b.card || b.words?.trim())
  // There is always a place to write at the end.
  const blocks: TableBlock[] = page.at(-1)?.words === undefined ? [...page, { words: '' }] : page

  const say = (i: number, text: string) => onPage(blocks.with(i, { words: text }), `text:${i}`)
  function keys(e: KeyboardEvent<HTMLTextAreaElement>, i: number) {
    const words = blocks[i].words ?? ''
    const title = headingOf(words) !== undefined
    if (e.key === 'Enter' && title) {
      e.preventDefault()
      return openAt(i + 1)
    }
    const field = e.currentTarget
    if (e.key !== 'Backspace' || field.selectionStart || field.selectionEnd) return
    if (title) {
      e.preventDefault()
      return say(i, headingOf(words)!)
    }
    const before = page[i - 1]?.words
    if (i >= page.length || (words.trim() && (before === undefined || headingOf(before) !== undefined))) return
    e.preventDefault()
    if (!words.trim()) onPage(page.toSpliced(i, 1))
    else onPage(page.toSpliced(i - 1, 2, { words: `${before}\n\n${words}` }))
    focus(i - 1)
  }
  function focus(i: number) {
    requestAnimationFrame(() => {
      const field = fields.current?.querySelector<HTMLTextAreaElement>(`[data-block="${i}"] textarea`)
      field?.focus()
    })
  }
  function openAt(i: number) {
    onPage(blocks.toSpliced(i, 0, { words: '' }), `text:${i}`)
    focus(i)
  }
  function take(i: number) {
    const before = page[i - 1]
    const after = page[i + 1]
    // The words on its two sides meet again.
    if (before?.words !== undefined && after?.words !== undefined)
      return onPage(page.toSpliced(i - 1, 3, { words: `${before.words.trimEnd()}\n\n${after.words.trimStart()}` }))
    onPage(page.toSpliced(i, 1))
  }
  function step(i: number, by: number) {
    const moved = page.toSpliced(i, 1).toSpliced(i + by, 0, page[i])
    onPage(moved)
  }
  async function copy() {
    try {
      const text = await api.tableText(table.id, lang)
      const html = read.current?.innerHTML
      if (html && typeof ClipboardItem !== 'undefined' && navigator.clipboard?.write) {
        const kind = (type: string, of: string) => new Blob([of], { type })
        await navigator.clipboard.write([
          new ClipboardItem({ 'text/plain': kind('text/plain', text), 'text/html': kind('text/html', html) }),
        ])
        setCopied(true)
      } else setCopied(await copyText(text))
      setTimeout(() => setCopied(false), 2000)
    } catch (e) {
      onProblem(e)
    }
  }

  const list = sources.length > 0 && (
    <section className="mt-8 border-t border-soft pt-4">
      <h3 className="mb-2 text-meta font-semibold text-muted">{w.sources}</h3>
      <ol className="space-y-1.5 text-meta text-default">
        {sources.map((c, i) => (
          <li key={c.id} className="flex gap-2">
            <span className="w-5 shrink-0 text-end text-muted tabular-nums">{i + 1}</span>
            <span className="min-w-0 break-words">
              {[...new Set([c.author, c.source].filter(Boolean))].join(', ')}
              {(c.author || c.source) && c.title ? '. ' : ''}
              {c.url ? (
                <a
                  href={c.url}
                  target="_blank"
                  rel="noreferrer"
                  className="text-accent underline-offset-2 hover:underline"
                >
                  {c.title || c.url}
                </a>
              ) : (
                c.title
              )}
              {c.published && `, ${new Date(c.published).toLocaleDateString(lang, { dateStyle: 'long' })}`}
            </span>
          </li>
        ))}
      </ol>
    </section>
  )

  return (
    <section ref={ref} aria-label={w.text} data-writing className="flex min-h-0 min-w-0 flex-1 flex-col bg-surface">
      <div className="flex shrink-0 items-center gap-0.5 px-3 pt-2 lg:pt-3">
        <span className="flex-1" />
        {!bare && (
          <>
            <Act name="eye" label={w.reading} on={reading} onClick={() => setReading(!reading)} />
            <Act name={copied ? 'check' : 'copy'} label={copied ? words.copied : w.copy} onClick={() => void copy()} />
            <a
              href={tableTextAt(table.id, lang)}
              download={`${name.replace(/[\\/:*?"<>|]+/g, ' ').trim()}.md`}
              aria-label={w.download}
              className="ui-btn ui-btn--ghost ui-btn--sm ui-btn--icon max-lg:size-11"
            >
              <Icon name="download" />
            </a>
          </>
        )}
      </div>
      <div className="min-h-0 flex-1 overflow-y-auto px-6 pb-16 max-lg:px-5 max-lg:pb-40">
        {reading && <h2 className="part-title mb-5">{name}</h2>}
        {!reading && (
          <div ref={fields} className="font-serif text-[1.0625rem] leading-[1.7rem] text-default">
            {blocks.map((b, i) => {
              const c = at(b.card)
              return (
                <div key={c ? c.id : `words ${i}`} data-block={i} className="relative">
                  <Line on={dropAt === i} />
                  {b.card ? (
                    <>
                      {page[i - 1]?.card && (
                        <button
                          type="button"
                          aria-label={w.writeHere}
                          onClick={() => openAt(i)}
                          className="group/gap -my-1.5 flex h-5 w-full cursor-text items-center outline-none"
                        >
                          <span className="h-0.5 w-full rounded-full bg-accent opacity-0 group-hover/gap:opacity-40 group-focus-visible/gap:opacity-100" />
                        </button>
                      )}
                      {c && (
                        <Cited
                          card={c}
                          number={numbers.get(c.id)}
                          words={words}
                          active={active === c.id}
                          onPress={() => {
                            setActive(c.id)
                            onCard(c.id)
                          }}
                          onGrab={(e) => onGrab(c, e)}
                          onUp={i > 0 ? () => step(i, -1) : undefined}
                          onDown={i < page.length - 1 ? () => step(i, 1) : undefined}
                          onOut={() => take(i)}
                        />
                      )}
                    </>
                  ) : (
                    <Growing
                      value={headingOf(b.words ?? '') ?? b.words ?? ''}
                      label={headingOf(b.words ?? '') === undefined ? w.text : w.heading}
                      auto={false}
                      placeholder={bare || i === blocks.length - 1 ? w.write : undefined}
                      className={headingOf(b.words ?? '') === undefined ? 'py-1.5' : 'part-title pt-5 pb-1'}
                      onChange={(text) => say(i, headingOf(b.words ?? '') === undefined ? text : `## ${text}`)}
                      onSelect={(caret) => onCaret({ block: i, caret })}
                      onKeyDown={(e) => keys(e, i)}
                    />
                  )}
                </div>
              )
            })}
            <div className="relative">
              <Line on={dropAt !== undefined && dropAt >= blocks.length} />
            </div>
            {bare && onTable(table).length > 0 && (
              <Button
                className="mt-4 font-sans"
                onClick={() => void api.draftTable(table.id).then((r) => onPage(r.page), onProblem)}
              >
                {w.start}
              </Button>
            )}
          </div>
        )}
        {/* Also while it is written, for what is copied. */}
        <div ref={read} hidden={!reading} className="font-serif text-[1.0625rem] leading-[1.7rem] text-default">
          {page.map((b, i) => {
            const c = at(b.card)
            if (!c)
              return b.words ? (
                <div key={i} className="my-4 first:mt-0 [&_[role=heading]]:text-[1.25rem]">
                  <Markdown source={b.words} />
                </div>
              ) : null
            const n = numbers.get(c.id)
            return c.kind === 'quote' ? (
              <blockquote key={i} className="my-4 border-s-2 border-strong ps-4">
                {c.words}
                {'\u00a0'}
                <sup className="text-muted">{n}</sup>
              </blockquote>
            ) : (
              <p key={i} className="my-4">
                {c.title || c.words}
                {n && '\u00a0'}
                {n && <sup className="text-muted">{n}</sup>}
              </p>
            )
          })}
        </div>
        {list}
      </div>
    </section>
  )
}

const Line = ({ on }: { on: boolean }) =>
  on ? <span aria-hidden="true" className="absolute inset-x-0 -top-0.5 z-raised h-0.5 rounded-full bg-accent" /> : null

function Act({ name, label, on, onClick }: { name: IconName; label: string; on?: boolean; onClick: () => void }) {
  return (
    <Button
      variant="ghost"
      size="sm"
      className="ui-btn--icon max-lg:size-11"
      aria-label={label}
      aria-pressed={on}
      onClick={onClick}
    >
      <Icon name={name} />
    </Button>
  )
}

/** Something of the table in the text, with its number. */
function Cited({
  card: c,
  number,
  words,
  active,
  onPress,
  onGrab,
  onUp,
  onDown,
  onOut,
}: {
  card: TableCard
  number?: number
  words: Words
  active: boolean
  onPress: () => void
  onGrab: (e: Press) => void
  onUp?: () => void
  onDown?: () => void
  onOut: () => void
}) {
  const w = words.tables
  return (
    <div className="group/cited relative my-2">
      <button
        type="button"
        onClick={onPress}
        onPointerDown={(e) => e.pointerType === 'mouse' && e.button === 0 && onGrab(e)}
        className="block w-full cursor-pointer border-s-2 border-strong py-0.5 ps-4 pe-2 text-start hover:bg-hover"
      >
        <span className={c.kind === 'quote' ? 'marker-line' : 'text-strong'}>
          {c.kind === 'article' ? c.title : c.words}
        </span>
        {number && '\u00a0'}
        {number && <sup className="text-muted">{number}</sup>}
      </button>
      <span
        className={`${active ? 'flex' : 'hidden'} absolute end-1 -top-4 z-raised rounded-control border border-default bg-pop font-sans shadow-2 group-focus-within/cited:flex group-hover/cited:flex`}
      >
        {onUp && <Small name="arrow-up" label={w.up} onClick={onUp} />}
        {onDown && <Small name="arrow-down" label={w.down} onClick={onDown} />}
        <Small name="x" label={w.out} onClick={onOut} />
      </span>
    </div>
  )
}

const Small = ({ name, label, onClick }: { name: IconName; label: string; onClick: () => void }) => (
  <button
    type="button"
    aria-label={label}
    onClick={onClick}
    className="flex size-7 cursor-pointer items-center justify-center rounded-control text-muted hover:bg-hover hover:text-strong pointer-coarse:size-11"
  >
    <Icon name={name} size="xs" />
  </button>
)
