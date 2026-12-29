import type { Item } from '../api'
import type { Words } from '../i18n/words'
import { Icon } from '../ui'
import { when } from './place'
import { otherSources } from './versions'

/** Beside the source of an article, how many others wrote the same news: pressing it opens them under the title. */
export function MoreSources({
  item,
  words,
  id,
  open,
  onToggle,
}: {
  item: Item
  words: Words
  /** The id of the list it opens. */
  id: string
  open: boolean
  onToggle: () => void
}) {
  const n = otherSources(item)
  return (
    <>
      <span aria-hidden="true">·</span>
      <button
        type="button"
        data-act
        aria-expanded={open}
        aria-controls={open ? id : undefined}
        onClick={onToggle}
        className={`relative z-raised inline-flex shrink-0 cursor-pointer items-center gap-0.5 rounded-control outline-none after:absolute after:-inset-x-2 after:-inset-y-1.5 hover:text-strong focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus pointer-coarse:after:-inset-y-3 ${open ? 'text-strong' : ''}`}
      >
        {words.moreSources(n)}
        <Icon
          name="chevron-right"
          size="xs"
          className={`transition-transform duration-(--duration-ui) motion-reduce:transition-none ${open ? 'rotate-90' : ''}`}
        />
      </button>
    </>
  )
}

/** The other articles on the news of an article, one line each. */
export function VersionList({
  item,
  words,
  lang,
  id,
  now,
  onOpen,
}: {
  item: Item
  words: Words
  lang: string
  id?: string
  now?: number
  onOpen: (id: number) => void
}) {
  return (
    <ul
      id={id}
      data-act
      aria-label={words.coveredBy(otherSources(item))}
      className="@container relative z-raised -me-2 mt-1 border-s border-default ps-1"
    >
      {item.versions?.map((v) => (
        <li key={v.id}>
          {/* Where there is room, one line; else its title is under its source, as in a row. */}
          <button
            type="button"
            onClick={() => onOpen(v.id)}
            className="grid w-full cursor-pointer grid-cols-[minmax(0,1fr)_auto] items-center gap-x-2 rounded-control px-2 py-1.5 text-left text-meta text-muted outline-none hover:bg-hover focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-focus @md:grid-cols-[auto_minmax(0,1fr)_auto] pointer-coarse:min-h-11"
          >
            <span className="flex min-w-0 items-center gap-1.5 @md:max-w-40">
              {v.read && <Icon name="check" size="xs" label={words.alreadyRead} className="shrink-0 text-accent" />}
              <span className="truncate">{v.source}</span>
            </span>
            <span
              className={`order-3 col-span-2 line-clamp-2 @md:order-2 @md:col-span-1 @md:line-clamp-1 ${v.read ? '' : 'text-default'}`}
            >
              {v.title}
            </span>
            <time dateTime={v.published} className="order-2 shrink-0 tabular-nums @md:order-3">
              {when(v.published, lang, now)}
            </time>
          </button>
        </li>
      ))}
    </ul>
  )
}
