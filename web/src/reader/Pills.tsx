import type { EntityCount } from '../api'
import type { Words } from '../i18n/words'
import { plain, type Place } from './place'

/** What to show, as a row of pills above the list: to read, all, later, then what is talked about. */
export function Pills({
  place,
  talked,
  words,
  onPlace,
}: {
  place: Place
  talked: EntityCount[]
  words: Words
  onPlace: (p: Place) => void
}) {
  // Unread, all and later keep the source or folder chosen in the menu; what is talked about is across everything.
  const keep: Place = { show: place.show, source: place.source, folder: place.folder, label: place.label }
  const pill = (key: string, label: string, on: boolean, to: Place | (() => void)) => (
    <button
      key={key}
      type="button"
      aria-pressed={on}
      onClick={() => (typeof to === 'function' ? to() : onPlace(to))}
      className={`shrink-0 cursor-pointer rounded-full px-3 py-1 text-meta ${
        on ? 'bg-accent text-on-accent' : 'bg-surface text-default hover:bg-hover'
      }`}
    >
      {label}
    </button>
  )
  return (
    // On a computer the sidebar holds the plain places, so there the pills are for one source or one folder.
    <nav
      aria-label={words.show}
      className={`-mx-4 flex gap-1.5 overflow-x-auto px-4 pb-0.5 ${place.source || place.folder ? '' : 'lg:hidden'}`}
    >
      {pill('unread', plain(place) ? words.tabToday : words.unread, !place.entity && place.show === 'unread', {
        ...keep,
        show: 'unread',
      })}
      {pill('all', words.all, !place.entity && place.show === 'all', { ...keep, show: 'all' })}
      {pill('later', words.later, !place.entity && place.show === 'later', { ...keep, show: 'later' })}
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
