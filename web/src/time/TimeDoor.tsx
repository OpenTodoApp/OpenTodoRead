import type { Words } from '../i18n/words'
import { Icon } from '../ui'
import { lastAsked } from './asked'

/** The way to what fits in the time one has, in the library of a phone; on a computer it is beside the search. */
export function TimeDoor({ words, onOpen }: { words: Words; onOpen: () => void }) {
  return (
    <button
      type="button"
      onClick={onOpen}
      className="relative flex min-h-14 w-full cursor-pointer items-center gap-2.5 overflow-hidden rounded-card bg-sunken px-4 text-start active:bg-hover lg:hidden"
    >
      <Icon name="hourglass" className="text-muted" />
      <span className="flex-1 text-body font-medium text-strong">{words.time.title(lastAsked().minutes)}</span>
      <span aria-hidden="true" data-hue="violet" className="flex h-2 w-28 gap-1 *:rounded-full">
        <span className="grow-4 bg-accent/70" />
        <span className="grow-2 bg-accent/70" />
        <span className="grow-5 bg-hue-solid/70" />
      </span>
    </button>
  )
}
