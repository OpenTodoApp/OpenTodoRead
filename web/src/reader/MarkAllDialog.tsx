import { useState } from 'react'
import type { Words } from '../i18n/words'
import { Button, Select } from '../ui'
import { Dialog } from './Dialog'

/** Something whose unread can be marked: its name, and how many they are. Without a source and a folder it is everything. */
export type Marked = { title: string; count: number; source?: string; folder?: string }

/** Asks before "mark all read", or heard, which reaches far beyond what is in view: how many, and where. */
export function MarkAllDialog({
  words,
  heard = false,
  of,
  onYes,
  onClose,
}: {
  words: Words
  /** Marks episodes heard, in place of articles read. */
  heard?: boolean
  /** What it can mark: the first, unless another is chosen. */
  of: Marked[]
  onYes: (it: Marked) => void
  onClose: () => void
}) {
  const [at, setAt] = useState(0)
  const it = of[at] ?? of[0]
  const [ask, body, sure] = heard
    ? [
        words.markAllHeardAsk(it.count),
        it.source || it.folder ? words.markAllHeardBody(it.title) : words.markEveryHeardBody,
        words.markAllHeardSure(it.count),
      ]
    : [words.markAllAsk(it.count), words.markAllBody(it.title), words.markAllSure(it.count)]
  return (
    <Dialog title={ask} words={words} onClose={onClose}>
      {of.length > 1 && (
        <Select aria-label={words.markWhich} value={at} onChange={(e) => setAt(Number(e.target.value))}>
          {of.map((o, i) => (
            <option key={o.folder ?? ''} value={i}>
              {o.title} ({o.count})
            </option>
          ))}
        </Select>
      )}
      <p className="text-body text-default">{body}</p>
      <div className="flex flex-wrap justify-end gap-2">
        <Button onClick={onClose}>{words.cancel}</Button>
        <Button variant="danger" onClick={() => onYes(it)}>
          {sure}
        </Button>
      </div>
    </Dialog>
  )
}
