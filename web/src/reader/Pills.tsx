import type { EntityCount } from '../api'
import type { Words } from '../i18n/words'
import { plain, type Place } from './place'

/** What to show, as a row of pills above the list: the edition, to read, all, saved, then what is talked about. */
export function Pills({
  place,
  talked,
  words,
  edition,
  onPlace,
  onEdition,
}: {
  place: Place
  talked: EntityCount[]
  words: Words
  /** Whether the edition is what is shown, on a phone. */
  edition?: boolean
  onPlace: (p: Place) => void
  onEdition?: () => void
}) {
  // Unread, all and saved keep the source or folder chosen in the menu; what is talked about is across everything.
  const keep: Place = { show: place.show, source: place.source, folder: place.folder, label: place.label }
  const pill = (key: string, label: string, on: boolean, to: Place | (() => void), only = '') => (
    <button
      key={key}
      type="button"
      aria-pressed={on}
      onClick={() => (typeof to === 'function' ? to() : onPlace(to))}
      className={`shrink-0 cursor-pointer rounded-full px-3 py-1 text-meta ${only} ${
        on ? 'bg-accent text-on-accent' : 'bg-surface text-default hover:bg-hover'
      }`}
    >
      {label}
    </button>
  )
  return (
    <nav aria-label={words.show} className="-mx-4 flex gap-1.5 overflow-x-auto px-4 pb-0.5">
      {/* On a wide screen the edition is the page whenever no article is open, so the pill is for phones. */}
      {onEdition && pill('edition', words.edition, !!edition, onEdition, 'lg:hidden')}
      {pill('unread', words.unread, !place.entity && place.show === 'unread', { ...keep, show: 'unread' })}
      {pill('all', words.all, !place.entity && place.show === 'all', { ...keep, show: 'all' })}
      {pill('saved', words.saved, !place.entity && place.show === 'saved', { ...keep, show: 'saved' })}
      {(plain(place) || place.entity) &&
        talked.map((e) =>
          pill(`e${e.id}`, e.kind === 'topic' ? `#${e.name}` : e.name, place.entity?.id === e.id, {
            show: 'all',
            entity: e,
          }),
        )}
    </nav>
  )
}
