import { useEffect, useState } from 'react'
import { api, type Changes, type ChangedPart, type Item } from '../api'
import type { Words } from '../i18n/words'
import { since } from '../library/when'
import { Icon, Problem, Select } from '../ui'

/** Whether an article was edited after the person was last at it: worth another look. */
export const editedSince = (item: Item) =>
  !!item.edited && !!item.touched && item.state !== 'new' && item.edited > item.touched

/** That an article was edited, in one line under its facts that opens: the paragraphs that changed, what went struck
 * through and what came underlined. It starts from what the person read, or from the text as it came out. */
export function Edits({
  words,
  item,
  lang,
  seen,
  now,
}: {
  words: Words
  item: Item
  lang: string
  /** When the person was last at the article, before now. */
  seen?: string
  now?: number
}) {
  const [open, setOpen] = useState(false)
  const [from, setFrom] = useState<number>()
  const [found, setFound] = useState<Changes>()
  const [failed, setFailed] = useState(false)
  useEffect(() => {
    if (!open) return
    let gone = false
    const read = async () => {
      let v = await api.changes(item.id, from)
      const mine = from === undefined ? readVersion(v, seen) : undefined
      if (mine !== undefined && mine !== v.from) v = await api.changes(item.id, mine)
      return v
    }
    read().then(
      (v) => {
        if (gone) return
        setFound(v)
        setFailed(false)
      },
      () => !gone && setFailed(true),
    )
    return () => {
      gone = true
    }
  }, [open, item.id, item.edited, from, seen])
  if (!item.edited) return null
  const mine = found && readVersion(found, seen)
  return (
    <details
      open={open}
      onToggle={(e) => setOpen(e.currentTarget.open)}
      className="group relative mt-5 rounded-card open:bg-sunken open:p-4"
    >
      <summary className="flex cursor-pointer list-none items-center gap-2 text-meta text-default hover:text-strong max-lg:-my-2 max-lg:min-h-11 [&::-webkit-details-marker]:hidden">
        <Icon name="history" size="xs" />
        {words.editedOn(since(item.edited, words, lang, now))}
        <Icon
          name="chevron-right"
          size="xs"
          className="transition-transform group-open:rotate-90 motion-reduce:transition-none"
        />
      </summary>
      {failed && <Problem>{words.offline}</Problem>}
      {found && (
        <div className="mt-4 flex flex-col gap-4 font-serif text-[calc(1.0625rem*var(--read-scale,1))] leading-[1.6] text-default">
          {found.versions.length > 1 && (
            <Select
              aria-label={words.editedCompare}
              className="ui-input--quiet max-w-full self-start font-sans max-lg:-ms-2 max-lg:-mb-2 max-lg:min-h-11 lg:absolute lg:end-2 lg:top-2 lg:w-auto"
              value={found.from}
              onChange={(e) => setFrom(Number(e.target.value))}
            >
              {found.versions.map((v, i) => (
                <option key={v.id} value={v.id}>
                  {v.id === mine
                    ? words.editedSinceRead
                    : i === 0
                      ? words.editedSinceOut
                      : words.editedSince(moment(v.since, lang))}
                </option>
              ))}
            </Select>
          )}
          {found.title && (
            <p className="text-[1.25em] leading-snug text-strong">
              <Parts words={words} parts={found.title} />
            </p>
          )}
          {found.paragraphs.map((p, i) => (
            <p key={i} className="break-words">
              <Parts words={words} parts={p.parts.map(near)} />
            </p>
          ))}
          {!found.title && found.paragraphs.length === 0 && (
            <p className="font-sans text-meta text-muted">{words.editedNothing}</p>
          )}
        </div>
      )}
    </details>
  )
}

/** The version that was there when the person was last at the article; none when they never were, or it is the one of now. */
function readVersion(v: Changes, seen?: string): number | undefined {
  return seen ? v.versions.find((o) => o.until > seen)?.id : undefined
}

const moment = (iso: string, lang: string) =>
  new Date(iso).toLocaleString(lang, { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' })

/** How much of what did not change is shown beside what did. */
const around = 90

/** A long stretch that did not change keeps only the words next to those that did. */
function near(p: ChangedPart, i: number, all: ChangedPart[]): ChangedPart {
  if (p.change) return p
  const before = i > 0 ? p.text.slice(0, around).replace(/\S*$/, '') : ''
  const after = i < all.length - 1 ? p.text.slice(-around).replace(/^\S*/, '') : ''
  return before.length + after.length + around < p.text.length ? { text: `${before}…${after}` } : p
}

function Parts({ words, parts }: { words: Words; parts: ChangedPart[] }) {
  return parts.map((p, i) =>
    p.change === 'removed' ? (
      <del key={i} className="text-muted decoration-1">
        <span className="sr-only">{words.editRemoved} </span>
        {p.text}
      </del>
    ) : p.change === 'added' ? (
      <ins
        key={i}
        className="rounded-xs bg-accent-soft text-strong decoration-accent decoration-1 underline-offset-4 not-first:ms-1"
      >
        <span className="sr-only">{words.editAdded} </span>
        {p.text}
      </ins>
    ) : (
      p.text
    ),
  )
}
