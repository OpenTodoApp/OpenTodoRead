import type { ReactNode } from 'react'
import type { Category, Item, LabelCount } from '../api'
import type { Words } from '../i18n/words'
import { hueOf, Icon, SIDEBAR_HEADING, type IconName } from '../ui'
import { laterChoices, putOff } from './place'

/** Where an article dragged from a list can go, over the sidebar while it is held: when to read it, the collections
 * and the memory with its categories. What it already has is ticked; a ticked collection takes it out. Each does what a
 * menu of the card or of the article does, so it is only for the pointer. */
export function DropPanel({
  words,
  lang,
  item,
  labels,
  categories,
  keptIn,
  now,
}: {
  words: Words
  lang: string
  item: Item
  labels: LabelCount[]
  categories: Category[]
  /** The category it is kept under, once known. */
  keptIn?: string
  now?: Date
}) {
  return (
    <div
      aria-hidden="true"
      data-drop-scroll
      className="absolute inset-y-0 start-0 z-panel w-full min-w-60 overflow-y-auto border-e border-default bg-sidebar px-3 pb-4 shadow-3"
    >
      <Group title={words.dropWhen}>
        {laterChoices(words, lang, now, putOff(item)).map((c) => (
          <Target
            key={c.label}
            to={`later:${c.until}`}
            icon={c.until ? 'clock' : 'sparkles'}
            on={!!c.until && item.later === c.until}
          >
            {c.label}
          </Target>
        ))}
      </Group>
      <Group title={words.labels}>
        {labels.map((l) => (
          <Target
            key={l.label}
            to={`label:${l.label}`}
            leading={<span data-hue={hueOf(l.label)} className="size-2 rounded-full bg-hue-solid" />}
            on={item.labels.includes(l.label)}
          >
            {l.label}
          </Target>
        ))}
        <Target to="new-label" icon="plus">
          {words.newLabel}
        </Target>
      </Group>
      <Group title={words.library.tabs.kept}>
        <Target to="memory:" icon="bookmark" on={!!item.kept}>
          {item.kept ? words.kept : words.keep}
        </Target>
        {categories.map((c) => {
          const parts = c.path.split('/')
          return (
            <Target
              key={c.path}
              to={`memory:${c.path}`}
              icon="folder"
              depth={parts.length - 1}
              on={!!item.kept && keptIn === c.path}
            >
              {parts[parts.length - 1]}
            </Target>
          )
        })}
      </Group>
      {/* Apart: next to the times, a slip would do the opposite of saving it. */}
      <div className="mt-4 border-t border-soft pt-2">
        <Target to="read" icon={item.read ? 'circle' : 'x'}>
          {item.read ? words.markUnread : words.skip}
        </Target>
      </div>
    </div>
  )
}

function Group({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section>
      <h2 className={`px-2 pt-4 pb-1 ${SIDEBAR_HEADING}`}>{title}</h2>
      <div className="flex flex-col gap-0.5">{children}</div>
    </section>
  )
}

function Target({
  to,
  icon,
  leading,
  on = false,
  depth = 0,
  children,
}: {
  to: string
  icon?: IconName
  leading?: ReactNode
  /** It is there already. */
  on?: boolean
  depth?: number
  children: ReactNode
}) {
  return (
    <div
      data-drop={to}
      style={depth ? { marginInlineStart: `${depth}rem` } : undefined}
      className="flex min-h-9 items-center gap-2 rounded-control px-2 text-body text-default data-drop-over:bg-accent-soft data-drop-over:font-medium data-drop-over:text-on-accent-soft data-drop-over:ring-1 data-drop-over:ring-accent data-drop-over:ring-inset"
    >
      <span className="flex w-5 shrink-0 items-center justify-center">{icon ? <Icon name={icon} /> : leading}</span>
      <span className="min-w-0 flex-1 truncate">{children}</span>
      {on && <Icon name="check" size="sm" className="shrink-0 text-accent" />}
    </div>
  )
}
