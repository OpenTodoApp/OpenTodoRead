import { useState } from 'react'
import type { EntityCount, LabelCount, Person, Source, Watcher } from '../api'
import type { Words } from '../i18n/words'
import { BrandLine, Button, hueOf, Icon, Logo, SidebarGroup, SidebarItem } from '../ui'
import { plain, type Place } from './place'

/** The app's sidebar, as OpenTodo's (design A, chosen by the maintainer): the logo and name at the top, the
 * destinations, the watchers with their new articles (design A of the watchers), what is talked about, the sources in their folders, the labels, and the account with the brand line at
 * the foot. Always there on a computer; on a phone the logo opens it as a drawer. */
export function Sidebar({
  words,
  me,
  version,
  place,
  sources,
  labels,
  talked,
  watchers,
  memory,
  sourcesPage,
  routesPage,
  statsPage,
  onPlace,
  onMemory,
  onSourcesPage,
  onRoutesPage,
  onStatsPage,
  onNewWatcher,
  onSearch,
  onAdd,
  onSettings,
  onClose,
}: {
  words: Words
  me: Person
  version?: string
  place: Place
  sources: Source[]
  labels: LabelCount[]
  talked: EntityCount[]
  watchers: Watcher[]
  /** Whether the memory is what is shown. */
  memory?: boolean
  /** Whether the sources page is what is shown. */
  sourcesPage?: boolean
  /** Whether the routes are what is shown. */
  routesPage?: boolean
  /** Whether the statistics are what is shown. */
  statsPage?: boolean
  onPlace: (p: Place) => void
  onMemory: () => void
  onSourcesPage: () => void
  onRoutesPage: () => void
  onStatsPage: () => void
  onNewWatcher: () => void
  onSearch: () => void
  onAdd: () => void
  /** Opens a section of the settings, or their list. */
  onSettings: (section?: string) => void
  /** In the drawer, a button to close it takes the search's place. */
  onClose?: () => void
}) {
  const folders = new Map<string, Source[]>()
  for (const s of sources) folders.set(s.folder, [...(folders.get(s.folder) ?? []), s])
  const loose = folders.get('') ?? []
  folders.delete('')
  const [open, setOpen] = useState<Record<string, boolean>>({})
  const unread = sources.reduce((n, s) => n + s.unread, 0)
  const at = (show: Place['show']) =>
    !memory && !sourcesPage && !routesPage && !statsPage && plain(place) && place.show === show
  const source = (s: Source) => (
    <SidebarItem
      key={s.id}
      leading={
        s.error ? (
          <span role="img" aria-label={words.sourceError} className="size-2 rounded-full bg-danger" />
        ) : (
          <span data-hue={hueOf(s.name)} className="size-2 rounded-full bg-hue-solid" />
        )
      }
      label={s.name}
      title={s.error ? `${words.sourceError}: ${s.error}` : undefined}
      count={s.unread}
      active={place.source === s.id}
      onClick={() => onPlace({ show: 'unread', source: s.id })}
    />
  )

  return (
    <div className="flex h-full min-h-0 flex-col">
      <div className="flex items-center gap-1 px-3 pt-3">
        <span className="flex min-w-0 flex-1 items-center gap-2 px-2">
          <Logo size={22} />
          <span className="truncate font-semibold tracking-tight text-strong">{words.name}</span>
        </span>
        {onClose ? (
          <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label={words.close} onClick={onClose}>
            <Icon name="x" />
          </Button>
        ) : (
          <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label={words.search} onClick={onSearch}>
            <Icon name="search" />
          </Button>
        )}
      </div>
      <div className="min-h-0 flex-1 overflow-y-auto px-3 pt-2 pb-2">
        <nav aria-label={words.show} className="space-y-0.5">
          <SidebarItem
            icon="inbox"
            label={words.unread}
            count={unread}
            active={at('unread')}
            onClick={() => onPlace({ show: 'unread' })}
          />
          <SidebarItem
            icon="clock"
            label={words.later}
            active={at('later')}
            onClick={() => onPlace({ show: 'later' })}
          />
          <SidebarItem
            icon="star"
            label={words.saved}
            active={at('saved')}
            onClick={() => onPlace({ show: 'saved' })}
          />
          <SidebarItem
            icon="list"
            label={words.everything}
            active={at('all')}
            onClick={() => onPlace({ show: 'all' })}
          />
          <SidebarItem icon="library" label={words.memory} active={memory} onClick={onMemory} />
          <SidebarItem icon="route" label={words.routes} active={routesPage} onClick={onRoutesPage} />
          <SidebarItem icon="rss" label={words.sources} active={sourcesPage} onClick={onSourcesPage} />
          <SidebarItem icon="chart-column" label={words.stats.title} active={statsPage} onClick={onStatsPage} />
        </nav>
        <SidebarGroup
          title={words.watchers}
          actions={
            <Button
              variant="ghost"
              size="sm"
              className="ui-btn--icon"
              aria-label={words.newWatcher}
              onClick={onNewWatcher}
            >
              <Icon name="plus" size="xs" />
            </Button>
          }
        >
          {watchers.map((w) => (
            <SidebarItem
              key={w.id}
              icon="eye"
              label={w.name}
              count={w.new}
              active={place.watcher?.id === w.id}
              onClick={() => onPlace({ show: 'all', watcher: w })}
            />
          ))}
        </SidebarGroup>
        {talked.length > 0 && (
          <SidebarGroup title={words.talkedAbout}>
            {talked.map((e) => (
              <SidebarItem
                key={e.id}
                icon={e.kind === 'place' ? 'map-pin' : 'hash'}
                label={e.name}
                count={e.count}
                active={place.entity?.id === e.id}
                onClick={() => onPlace({ show: 'all', entity: e })}
              />
            ))}
          </SidebarGroup>
        )}
        <SidebarGroup
          title={words.sources}
          actions={
            <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label={words.addSource} onClick={onAdd}>
              <Icon name="plus" size="xs" />
            </Button>
          }
        >
          {[...folders.entries()].map(([folder, list]) => {
            const shown = open[folder] ?? list.some((s) => s.id === place.source)
            return (
              <div key={folder}>
                <SidebarItem
                  icon="folder"
                  label={folder}
                  aria-expanded={shown}
                  count={list.reduce((n, s) => n + s.unread, 0)}
                  active={place.folder === folder && !place.source}
                  onClick={() => {
                    setOpen((o) => ({ ...o, [folder]: !shown }))
                    onPlace({ show: 'unread', folder })
                  }}
                />
                {shown && <div className="ms-4 space-y-0.5">{list.map(source)}</div>}
              </div>
            )
          })}
          {loose.map(source)}
        </SidebarGroup>
        {labels.length > 0 && (
          <SidebarGroup title={words.labels}>
            {labels.map((l) => (
              <SidebarItem
                key={l.label}
                icon={l.temporary ? undefined : 'tag'}
                leading={<span className="size-3 rounded-chip border border-dashed border-current" />}
                title={l.temporary ? words.temporaryLabel : undefined}
                label={l.label}
                count={l.unread}
                active={place.label === l.label}
                onClick={() => onPlace({ show: 'all', label: l.label })}
              />
            ))}
          </SidebarGroup>
        )}
      </div>
      <div className="shrink-0 px-3 pt-2 pb-3">
        <div className="flex items-center gap-0.5">
          <button
            type="button"
            onClick={() => onSettings('account')}
            className="flex min-h-8 min-w-0 flex-1 cursor-pointer items-center gap-2 rounded-control px-1.5 text-body text-muted hover:bg-hover hover:text-default"
          >
            <span
              aria-hidden="true"
              className="flex size-6 shrink-0 items-center justify-center rounded-full bg-accent-soft text-meta font-semibold text-on-accent-soft"
            >
              {(me.name || me.email).slice(0, 1).toUpperCase()}
            </span>
            <span className="truncate">{me.name || me.email}</span>
          </button>
          <Button
            variant="ghost"
            size="sm"
            className="ui-btn--icon"
            aria-label={words.settings}
            onClick={() => onSettings()}
          >
            <Icon name="settings" />
          </Button>
        </div>
        <BrandLine name={words.name} version={version} onClick={() => onSettings('about')} />
      </div>
    </div>
  )
}
