import type { Source } from '../api'
import type { Words } from '../i18n/words'
import { Button } from '../ui'
import { Dialog } from './Dialog'

/** Asks before "mark all read", which reaches far beyond the articles in view: how many, and where. */
export function MarkAllDialog({
  words,
  title,
  count,
  podcast,
  onYes,
  onClose,
}: {
  words: Words
  /** The place it marks, as the list calls it. */
  title: string
  count: number
  /** Marks the episodes of a podcast heard, in place of the articles. */
  podcast?: Source
  onYes: () => void
  onClose: () => void
}) {
  const [ask, body, sure] = podcast
    ? [
        words.markAllHeardAsk(podcast.unread),
        words.markAllHeardBody(podcast.name),
        words.markAllHeardSure(podcast.unread),
      ]
    : [words.markAllAsk(count), words.markAllBody(title), words.markAllSure(count)]
  return (
    <Dialog title={ask} words={words} onClose={onClose}>
      <p className="text-body text-default">{body}</p>
      <div className="flex flex-wrap justify-end gap-2">
        <Button onClick={onClose}>{words.cancel}</Button>
        <Button variant="danger" onClick={onYes}>
          {sure}
        </Button>
      </div>
    </Dialog>
  )
}
