import type { ReactNode } from 'react'
import type { LabelCount, Source } from '../api'
import type { Words } from '../i18n/words'
import { Icon, Logo } from '../ui'
import type { Place } from './place'

/** Sources, folders and labels, with adding a source and the settings: what the menu button opens. */
export function SourcesMenu({
  words,
  place,
  sources,
  labels,
  onPlace,
  onAdd,
  onSettings,
}: {
  words: Words
  place: Place
  sources: Source[]
  labels: LabelCount[]
  onPlace: (p: Place) => void
  onAdd: () => void
  onSettings: () => void
}) {
  const folders = new Map<string, Source[]>()
  for (const s of sources) folders.set(s.folder, [...(folders.get(s.folder) ?? []), s])
  const total = sources.reduce((n, s) => n + s.unread, 0)
  const everything = !place.source && !place.folder && !place.label && !place.entity
  return (
    <nav aria-label={words.sources} className="flex flex-col gap-5">
      <div className="flex items-center gap-2 px-2">
        <Logo size={24} />
        <span className="font-semibold tracking-tight text-strong">{words.name}</span>
      </div>
      <Group>
        <Row active={everything} count={total} onClick={() => onPlace({ show: 'unread' })}>
          {words.everything}
        </Row>
      </Group>
      {labels.length > 0 && (
        <Group title={words.labels}>
          {labels.map((l) => (
            <Row
              key={l.label}
              active={place.label === l.label}
              count={l.unread}
              onClick={() => onPlace({ show: 'all', label: l.label })}
            >
              {l.label}
            </Row>
          ))}
        </Group>
      )}
      {[...folders.entries()].map(([folder, list]) => (
        <Group
          key={folder}
          title={folder || words.sources}
          onTitle={folder ? () => onPlace({ show: 'unread', folder }) : undefined}
          active={place.folder === folder && !place.source}
        >
          {list.map((s) => (
            <Row
              key={s.id}
              active={place.source === s.id}
              count={s.unread}
              danger={s.error ? words.sourceError : undefined}
              onClick={() => onPlace({ show: 'unread', source: s.id })}
            >
              {s.name}
            </Row>
          ))}
        </Group>
      ))}
      <Group>
        <Row onClick={onAdd} icon="plus">
          {words.addSource}
        </Row>
        <Row onClick={onSettings} icon="settings">
          {words.settings}
        </Row>
      </Group>
    </nav>
  )
}

function Group({
  title,
  onTitle,
  active,
  children,
}: {
  title?: string
  onTitle?: () => void
  active?: boolean
  children: ReactNode
}) {
  return (
    <div className="flex flex-col gap-0.5">
      {title &&
        (onTitle ? (
          <button
            type="button"
            aria-current={active}
            onClick={onTitle}
            className={`cursor-pointer rounded-control px-2 py-1 text-left text-hint font-semibold tracking-wide uppercase hover:bg-hover ${active ? 'text-accent' : 'text-muted'}`}
          >
            {title}
          </button>
        ) : (
          <h2 className="px-2 py-1 text-hint font-semibold tracking-wide text-muted uppercase">{title}</h2>
        ))}
      {children}
    </div>
  )
}

function Row({
  active = false,
  count = 0,
  danger,
  icon,
  onClick,
  children,
}: {
  active?: boolean
  count?: number
  danger?: string
  icon?: 'plus' | 'settings'
  onClick: () => void
  children: ReactNode
}) {
  return (
    <button
      type="button"
      aria-current={active}
      title={danger}
      onClick={onClick}
      className={`flex w-full cursor-pointer items-center gap-2 rounded-control px-2 py-1.5 text-left text-body hover:bg-hover ${
        active ? 'bg-selected font-medium text-strong' : 'text-default'
      }`}
    >
      {icon && <Icon name={icon} className="text-muted" />}
      <span className="min-w-0 flex-1 truncate">{children}</span>
      {danger && <span className="size-1.5 shrink-0 rounded-full bg-danger" aria-label={danger} role="img" />}
      {count > 0 && <span className="text-meta text-muted tabular-nums">{count}</span>}
    </button>
  )
}
