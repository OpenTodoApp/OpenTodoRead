import { useState } from 'react'
import type { EntityCount, LabelCount, Person, Source, Watcher } from '../api'
import type { Words } from '../i18n/words'
import { BrandLine, Button, Face, hueOf, Icon, Logo, SidebarGroup, SidebarItem } from '../ui'
import { plain, type Place } from './place'

/** The app's sidebar, as OpenTodo's (design A, chosen by the maintainer): the logo and name at the top, the
 * destinations, the watchers with their new articles (design A of the watchers), what is talked about, the sources in their folders, the labels, and the account with the brand line at
 * the foot. Always there on a computer; on a phone the logo opens it as a drawer. */
export function Sidebar({
  words,
  me,
  version,
  place,
  five = 0,
  later = 0,
  sources,
  labels,
  talked,
  watchers,
  memory,
  sourcesPage,
  routesPage,
  statsPage,
  galaxyPage,
  settings = false,
  onPlace,
  onMemory,
  onSourcesPage,
  onRoutesPage,
  onStatsPage,
  onGalaxyPage,
  onNewWatcher,
  onSearch,
  onAdd,
  onSettings,
  onClose,
  strip = false,
}: {
  words: Words
  me: Person
  version?: string
  place: Place
  /** How many of the five of today are still to decide. */
  five?: number
  /** How many articles are put off. */
  later?: number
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
  /** Whether the galaxy is what is shown. */
  galaxyPage?: boolean
  /** Whether the settings are what is shown. */
  settings?: boolean
  onPlace: (p: Place) => void
  onMemory: () => void
  onSourcesPage: () => void
  onRoutesPage: () => void
  onStatsPage: () => void
  onGalaxyPage: () => void
  onNewWatcher: () => void
  onSearch: () => void
  onAdd: () => void
  /** Opens a section of the settings, or their list. */
  onSettings: (section?: string) => void
  /** In the drawer, a button to close it takes the search's place. */
  onClose?: () => void
  /** Only icons: the logo, the search, the destinations and the settings. */
  strip?: boolean
}) {
  const folders = new Map<string, Source[]>()
  for (const s of sources) folders.set(s.folder, [...(folders.get(s.folder) ?? []), s])
  const loose = folders.get('') ?? []
  folders.delete('')
  const [open, setOpen] = useState<Record<string, boolean>>({})
  const unread = sources.reduce((n, s) => n + s.unread, 0)
  // Whether the list of a place is what is shown.
  const onList = !memory && !sourcesPage && !routesPage && !statsPage && !galaxyPage && !settings
  const at = (show: Place['show']) => onList && plain(place) && place.show === show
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
      data-tip={s.error ? `${words.sourceError}: ${s.error}` : undefined}
      count={s.unread}
      tone={s.unread ? 'own' : 'quiet'}
      active={onList && place.source === s.id}
      onClick={() => onPlace({ show: 'unread', source: s.id })}
    />
  )

  // Three groups: what there is to read, what stays, and where it comes from.
  const destinations = (
    <nav aria-label={words.show} className="space-y-4">
      <div className="space-y-0.5">
        <SidebarItem
          iconOnly={strip}
          icon="sparkles"
          label={words.tabToday}
          count={five}
          active={at('unread')}
          onClick={() => onPlace({ show: 'unread' })}
        />
        <SidebarItem
          iconOnly={strip}
          icon="clock"
          label={words.later}
          count={later}
          active={at('later')}
          onClick={() => onPlace({ show: 'later' })}
        />
        <SidebarItem
          iconOnly={strip}
          icon="newspaper"
          label={words.everything}
          count={unread}
          active={at('all')}
          onClick={() => onPlace({ show: 'all' })}
        />
      </div>
      <div className="space-y-0.5">
        <SidebarItem iconOnly={strip} icon="library" label={words.memory} active={memory} onClick={onMemory} />
        <SidebarItem iconOnly={strip} icon="route" label={words.routes} active={routesPage} onClick={onRoutesPage} />
        <SidebarItem
          iconOnly={strip}
          icon="orbit"
          label={words.galaxy.title}
          active={galaxyPage}
          onClick={onGalaxyPage}
        />
      </div>
      <div className="space-y-0.5">
        <SidebarItem iconOnly={strip} icon="rss" label={words.sources} active={sourcesPage} onClick={onSourcesPage} />
        <SidebarItem
          iconOnly={strip}
          icon="chart-column"
          label={words.stats.title}
          active={statsPage}
          onClick={onStatsPage}
        />
      </div>
    </nav>
  )

  if (strip)
    return (
      <div className="flex h-full min-h-0 flex-col items-center px-2 pt-5 pb-3">
        <span className="flex h-8 items-center">
          <Logo size={22} />
          <span className="sr-only">{words.name}</span>
        </span>
        <div className="mt-2 min-h-0 w-full flex-1 overflow-y-auto [scrollbar-width:none]">
          <SidebarItem iconOnly icon="search" label={words.search} onClick={onSearch} />
          <div className="mt-2">{destinations}</div>
        </div>
        <SidebarItem iconOnly icon="settings" label={words.settings} active={settings} onClick={() => onSettings()} />
      </div>
    )

  return (
    <div className="flex h-full min-h-0 flex-col">
      <div className="flex items-center gap-1 px-3 pt-3 lg:pt-5">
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
      <div className="min-h-0 flex-1 overflow-y-auto px-3 pt-2 pb-2 [scrollbar-gutter:stable]">
        {destinations}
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
              tone={w.new ? 'own' : 'quiet'}
              active={onList && place.watcher?.id === w.id}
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
                tone="own"
                count={e.count}
                active={onList && place.entity?.id === e.id}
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
                  tone={list.some((s) => s.unread) ? 'own' : 'quiet'}
                  active={onList && place.folder === folder && !place.source}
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
                icon={l.temporary ? undefined : l.shared ? 'share-2' : 'tag'}
                leading={<span className="size-3 rounded-chip border border-dashed border-current" />}
                data-tip={l.temporary ? words.temporaryLabel : l.shared ? words.sharedFeed : undefined}
                label={l.label}
                count={l.unread}
                tone={l.unread ? 'own' : 'quiet'}
                active={onList && place.label === l.label}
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
            className="flex min-h-8 min-w-0 flex-1 cursor-pointer items-center gap-2 rounded-control px-1.5 text-body text-default hover:bg-hover max-lg:min-h-11"
          >
            <Face of={me} />
            <span className="truncate">{me.name || me.email}</span>
          </button>
          <Button
            variant="ghost"
            size="sm"
            className={`ui-btn--icon ${settings ? 'bg-selected text-strong' : ''}`}
            aria-label={words.settings}
            aria-current={settings ? 'page' : undefined}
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

/** The button on the sidebar's edge that folds it to icons and back, as OpenTodo's (its app/SidebarEdgeToggle.tsx): with
 * a mouse it shows while the pointer is over the sidebar (`group/sidebar`), and always beside the strip or on touch. */
export function SidebarEdge({ words, strip, onToggle }: { words: Words; strip: boolean; onToggle: () => void }) {
  const label = strip ? words.showSidebar : words.hideSidebar
  return (
    <button
      type="button"
      aria-label={label}
      aria-expanded={!strip}
      aria-keyshortcuts="["
      onClick={onToggle}
      className={`absolute top-6 -right-3 z-sticky flex size-6 cursor-pointer items-center justify-center rounded-full border border-default bg-surface text-muted outline-none before:absolute before:-inset-y-2.5 before:-inset-x-1 hover:text-strong focus-visible:opacity-100 focus-visible:ring-2 focus-visible:ring-focus ${strip ? '' : 'group-hover/sidebar:opacity-100 pointer-fine:opacity-0'}`}
    >
      <Icon name="chevron-right" size="xs" className={strip ? '' : 'rotate-180'} />
    </button>
  )
}
