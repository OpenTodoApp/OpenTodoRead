import type { Item } from '../api'
import type { Words } from '../i18n/words'
import { Chip, hueOf, Icon } from '../ui'
import { when } from './place'

/** One article in the list: a dot while unread, the title, then the source, the time and the start of the text. */
export function ItemRow({
  item,
  words,
  lang,
  active,
  now,
  onOpen,
}: {
  item: Item
  words: Words
  lang: string
  active: boolean
  now?: number
  onOpen: (item: Item) => void
}) {
  const excerpt = item.summary && item.summary !== item.title ? item.summary : ''
  return (
    <li data-id={item.id}>
      <button
        type="button"
        onClick={() => onOpen(item)}
        aria-current={active}
        className={`relative flex w-full cursor-pointer flex-col gap-1 rounded-card px-4 py-3 text-left ${
          active ? 'bg-surface shadow-2' : 'hover:bg-hover'
        }`}
      >
        {!item.read && (
          <span className="absolute top-[1.15rem] left-1.5 size-1.5 rounded-full bg-accent">
            <span className="sr-only">{words.unread}</span>
          </span>
        )}
        <span
          className={`line-clamp-2 text-[0.9375rem] leading-[1.35] font-semibold ${item.read ? 'text-muted' : 'text-strong'}`}
        >
          {item.title}
        </span>
        <span className="line-clamp-2 text-meta text-muted">
          <span className="text-default">{item.source}</span> ·{' '}
          <time dateTime={item.published}>{when(item.published, lang, now)}</time>
          {excerpt && ` — ${excerpt}`}
        </span>
        {(item.saved || item.labels.length > 0) && (
          <span className="flex flex-wrap items-center gap-1">
            {item.saved && <Icon name="star" size="xs" label={words.unsave} className="text-accent" />}
            {item.labels.map((l) => (
              <Chip key={l} hue={hueOf(l)}>
                {l}
              </Chip>
            ))}
          </span>
        )}
      </button>
    </li>
  )
}
