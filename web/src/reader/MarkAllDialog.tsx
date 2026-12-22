import type { Words } from '../i18n/words'
import { Button } from '../ui'
import { Dialog } from './Dialog'

/** Asks before "mark all read", which reaches far beyond the articles in view: how many, and where. */
export function MarkAllDialog({
  words,
  title,
  count,
  onYes,
  onClose,
}: {
  words: Words
  /** The place it marks, as the list calls it. */
  title: string
  count: number
  onYes: () => void
  onClose: () => void
}) {
  return (
    <Dialog title={words.markAllAsk(count)} words={words} onClose={onClose}>
      <p className="text-body text-default">{words.markAllBody(title)}</p>
      <div className="flex flex-wrap justify-end gap-2">
        <Button onClick={onClose}>{words.cancel}</Button>
        <Button variant="danger" onClick={onYes}>
          {words.markAllSure(count)}
        </Button>
      </div>
    </Dialog>
  )
}
