import type { EntityCount } from '../api'
import type { Words } from '../i18n/words'
import { plain, type Place } from './place'

/** What to show, as a row of pills above the list: to read, all, then what is talked about. */
export function Pills({
  place,
  talked,
  words,
  byDate = false,
  onPlace,
}: {
  place: Place
  talked: EntityCount[]
  words: Words
  /** Whether the plain list to read is every unread article and not the five of today. */
  byDate?: boolean
  onPlace: (p: Place) => void
}) {
  // Unread and all keep the source or folder chosen in the menu; what is talked about is across everything.
  const keep: Place = { show: place.show, source: place.source, folder: place.folder, label: place.label }
  const pill = (key: string, label: string, on: boolean, to: Place | (() => void)) => (
    <button
      key={key}
      type="button"
      aria-pressed={on}
      onClick={() => (typeof to === 'function' ? to() : onPlace(to))}
      className={`flex min-h-9 shrink-0 cursor-pointer items-center rounded-full px-3.5 text-body pointer-coarse:min-h-11 ${
        on ? 'bg-accent text-on-accent' : 'bg-sunken text-default hover:bg-hover'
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
      {pill(
        'unread',
        plain(place) && !byDate ? words.tabToday : words.unread,
        !place.entity && place.show === 'unread',
        {
          ...keep,
          show: 'unread',
        },
      )}
      {pill('all', words.all, !place.entity && place.show === 'all', { ...keep, show: 'all' })}
      {(place.source || place.folder) && pill('read', words.readOnes, place.show === 'read', { ...keep, show: 'read' })}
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
