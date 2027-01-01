import type { Words } from '../i18n/words'
import { Icon } from '../ui'
import { lastAsked } from './asked'

/** The way to what fits in the time one has, in the library of a phone; on a computer it is beside the search. */
export function TimeDoor({ words, onOpen }: { words: Words; onOpen: () => void }) {
  return (
    <button
      type="button"
      onClick={onOpen}
      className="flex min-h-12 w-full cursor-pointer items-center gap-2.5 rounded-card bg-sunken px-4 text-start active:bg-hover"
    >
      <Icon name="hourglass" className="text-muted" />
      <span className="text-body font-medium text-strong">{words.time.title(lastAsked().minutes)}</span>
    </button>
  )
}
