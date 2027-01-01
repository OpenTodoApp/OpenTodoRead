import type { Arranged, FamilyApp, Front, Person, Pin, Source, Watcher } from '../api'
import type { Words } from '../i18n/words'
import { useKeyOf } from '../keys/useKeys'
import { Button, Face, Icon, Logo, SidebarGroup, SidebarItem, type IconName } from '../ui'
import { articlesIn, episodesIn } from './episodes'
import { pinOf, samePin } from './pins'
import { plain, type Place } from './place'
import { AddMenu } from './AddMenu'
import type { Brought } from './SavePage'
import { SidebarFolders } from './SidebarFolders'
import { lastAsked } from '../time/asked'
import { YourApps } from './YourApps'

/** The places always in the sidebar and, but the collections, the tables and the galaxy, in the phone's bar ("La soglia", Proposals/calm), with how
 * many are unread only for who wants the counts: Read is not a list to empty. */
export type Home = 'today' | 'podcasts' | 'library' | 'collections' | 'tables' | 'galaxy' | 'explore'

/** The app's sidebar, as OpenTodo's (design A, chosen by the maintainer): the logo and name at the top, the places, the
 * front pages the person made, what they pinned, the folders for who wants them, then the person's other apps and the account at the foot. Every source, collection
 * and watcher is in Explore.
 * The logo is the way home: it opens Today, from anywhere. Always there on a computer; on a phone the person's picture opens it as a drawer. */
export function Sidebar({
  words,
  me,
  place,
  home,
  fronts = [],
  front,
  pins,
  apps = [],
  sources,
  watchers,
  folders = false,
  settings = false,
  byDate = false,
  onPlace,
  onArrange,
  onHome,
  onFront = () => {},
  onNewFront,
  onSearch,
  onAdd,
  onTime,
  timed = false,
  onSettings,
  onClose,
  strip = false,
}: {
  words: Words
  me: Person
  /** What the list shows, while it is what is shown. */
  place?: Place
  /** Which of the places what is shown belongs to; none in the settings. */
  home?: Home
  /** The pages like Today that the person made, and the one shown. */
  fronts?: Front[]
  front?: string
  pins: Pin[]
  /** The person's other apps of the family, as the linked OpenTodo lists them. */
  apps?: FamilyApp[]
  sources: Source[]
  watchers: Watcher[]
  /** Whether every folder and source is there too, with how many are unread, also beside the places and the pins: the
   * person's choice. */
  folders?: boolean
  /** Whether the settings are what is shown. */
  settings?: boolean
  /** Whether the first place is every unread article and not the five of today: the person's choice. */
  byDate?: boolean
  onPlace: (p: Place) => void
  /** Puts the folders and the sources in an order; none is by name again. */
  onArrange: (to: Arranged[]) => void
  onHome: (to: Home) => void
  onFront?: (id: string) => void
  /** Makes a page like Today for a theme; absent where there is nothing to make it of. */
  onNewFront?: () => void
  onSearch: () => void
  /** What the plus adds; absent where nothing can be added. */
  onAdd?: { follow: () => void; save: (brought: Brought) => void }
  /** Opens what fits in the time one has, and whether that is what is shown. */
  onTime: () => void
  timed?: boolean
  /** Opens a section of the settings, or their list. */
  onSettings: (section?: string) => void
  /** In the drawer, a button to close it takes the search's place. */
  onClose?: () => void
  /** Only icons: the logo, the search, the places and the settings. */
  strip?: boolean
}) {
  const at = place && !plain(place) ? pinOf(place) : undefined
  const pinned = pins.some((p) => samePin(p, at))
  const inFolders = folders && (at?.kind === 'folder' || at?.kind === 'source')
  const homes: { id: Home; icon: IconName; label: string; count?: number }[] = [
    {
      id: 'today',
      icon: byDate ? 'inbox' : 'sparkles',
      label: byDate ? words.unread : words.tabToday,
      count: byDate ? articlesIn(sources) : undefined,
    },
    { id: 'podcasts', icon: 'headphones', label: words.podcasts, count: episodesIn(sources) },
    { id: 'library', icon: 'library', label: words.library.title },
    { id: 'collections', icon: 'tag', label: words.labels },
    { id: 'galaxy', icon: 'orbit', label: words.galaxy.title },
    { id: 'tables', icon: 'lamp-desk', label: words.tables.title },
    { id: 'explore', icon: 'compass', label: words.explore },
  ]
  const time = words.time.title(lastAsked().minutes)
  const destinations = (
    <nav aria-label={words.show} className="space-y-0.5">
      {homes.map((h) => (
        <div key={h.id} className="relative">
          <SidebarItem
            iconOnly={strip}
            icon={h.icon}
            label={h.label}
            count={folders ? h.count : undefined}
            active={home === h.id && !pinned && !inFolders}
            className={h.id === 'today' && !strip ? 'pe-9 max-lg:pe-12' : ''}
            onClick={() => onHome(h.id)}
          />
          {/* Reading now, for the time there is: beside what there is today, and not one more place. */}
          {h.id === 'today' && !strip && (
            <Button
              variant="ghost"
              size="sm"
              className={`ui-btn--icon absolute inset-y-0 end-0 my-auto max-lg:size-11 ${timed ? 'bg-sidebar-current text-accent' : 'text-quiet'}`}
              aria-label={time}
              data-tip={time}
              aria-current={timed ? 'page' : undefined}
              onClick={onTime}
            >
              <Icon name="hourglass" />
            </Button>
          )}
        </div>
      ))}
    </nav>
  )
  /** What is unread of what is pinned: a folder's articles, or its episodes when it has podcasts alone. */
  function unreadOf(p: Pin) {
    if (p.kind === 'source') return sources.find((s) => s.id === p.ref)?.unread
    if (p.kind !== 'folder') return undefined
    const its = sources.filter((s) => s.folder === p.ref)
    return its.every((s) => s.podcast) ? episodesIn(its) : articlesIn(its)
  }
  const plus = onAdd && <AddMenu words={words} onFollow={onAdd.follow} onSave={onAdd.save} />
  function pin(p: Pin) {
    const watcher = p.kind === 'watcher' ? watchers.find((w) => w.id === p.ref) : undefined
    const broken = p.kind === 'source' && sources.find((s) => s.id === p.ref)?.error
    const to: Place | undefined =
      p.kind === 'watcher'
        ? watcher && { show: 'all', watcher }
        : p.kind === 'label'
          ? { show: 'all', label: p.ref }
          : { show: 'all', [p.kind]: p.ref }
    if (!to) return
    return (
      <SidebarItem
        key={`${p.kind} ${p.ref}`}
        icon={pinIcon[p.kind]}
        label={
          <span className="flex items-center gap-2">
            <span className="min-w-0 truncate">{p.name}</span>
            {/* A dot, not a number: a watcher found something, or a source cannot be read. */}
            {!!watcher?.new && (
              <span role="img" aria-label={words.newHere} className="size-1.5 shrink-0 rounded-full bg-accent" />
            )}
            {broken && (
              <span role="img" aria-label={words.sourceError} className="size-1.5 shrink-0 rounded-full bg-danger" />
            )}
          </span>
        }
        data-tip={broken ? `${words.sourceError}: ${broken}` : undefined}
        tone="own"
        count={folders ? unreadOf(p) : undefined}
        active={samePin(p, at)}
        onClick={() => onPlace(to)}
      />
    )
  }

  if (strip)
    return (
      <div className="flex h-full min-h-0 flex-col items-center px-2 pt-5 pb-3">
        <button
          type="button"
          aria-label={words.name}
          onClick={() => onHome('today')}
          className="flex size-8 cursor-pointer items-center justify-center rounded-control hover:bg-hover"
        >
          <Logo size={22} />
        </button>
        <div className="mt-2 min-h-0 w-full flex-1 overflow-y-auto [scrollbar-width:none]">
          <SidebarItem iconOnly icon="search" label={words.search} onClick={onSearch} />
          {plus && <div className="mt-0.5 flex justify-center">{plus}</div>}
          <SidebarItem iconOnly icon="hourglass" label={time} active={timed} onClick={onTime} />
          <div className="mt-2">{destinations}</div>
        </div>
        <YourApps apps={apps} words={words} strip />
        <SidebarItem iconOnly icon="settings" label={words.settings} active={settings} onClick={() => onSettings()} />
      </div>
    )

  return (
    <div className="flex h-full min-h-0 flex-col">
      <div className="flex items-center pt-3 pr-2 pl-3 lg:pt-5">
        <span className="flex min-w-0 flex-1">
          <button
            type="button"
            onClick={() => onHome('today')}
            className="flex min-h-8 min-w-0 cursor-pointer items-center gap-1.5 rounded-control ps-2 hover:bg-hover max-lg:min-h-11"
          >
            <Logo size={22} />
            <span className="truncate font-semibold tracking-tight text-strong">{words.name}</span>
          </button>
        </span>
        {plus}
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
        {fronts.length > 0 ? (
          <SidebarGroup
            title={words.fronts.title}
            actions={
              onNewFront && (
                <Button
                  variant="ghost"
                  size="sm"
                  className="ui-btn--icon max-lg:size-11"
                  aria-label={words.fronts.add}
                  onClick={onNewFront}
                >
                  <Icon name="plus" size="sm" />
                </Button>
              )
            }
          >
            {fronts.map((f) => (
              <SidebarItem
                key={f.id}
                icon="newspaper"
                label={f.name}
                tone="own"
                active={front === f.id}
                onClick={() => onFront(f.id)}
              />
            ))}
          </SidebarGroup>
        ) : (
          onNewFront && (
            <SidebarItem className="mt-0.5" icon="plus" label={words.fronts.add} tone="quiet" onClick={onNewFront} />
          )
        )}
        {pins.length > 0 && <SidebarGroup title={words.pinned}>{pins.map(pin)}</SidebarGroup>}
        {folders && sources.length > 0 && (
          <SidebarFolders
            words={words}
            sources={sources}
            at={pinned ? undefined : at}
            onPlace={onPlace}
            onArrange={onArrange}
          />
        )}
      </div>
      <div className="shrink-0 px-3 pt-2 pb-3">
        <YourApps apps={apps} words={words} />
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
      </div>
    </div>
  )
}

const pinIcon: Record<Pin['kind'], IconName> = { watcher: 'eye', folder: 'folder', source: 'rss', label: 'tag' }

/** The button on the sidebar's edge that folds it to icons and back, as OpenTodo's (its app/SidebarEdgeToggle.tsx): with
 * a mouse it shows while the pointer is over the sidebar (`group/sidebar`), and always beside the strip or on touch. */
export function SidebarEdge({ words, strip, onToggle }: { words: Words; strip: boolean; onToggle: () => void }) {
  const label = strip ? words.showSidebar : words.hideSidebar
  const shortcut = useKeyOf('sidebar')
  return (
    <button
      type="button"
      aria-label={label}
      aria-expanded={!strip}
      aria-keyshortcuts={shortcut}
      onClick={onToggle}
      className={`absolute top-6 -right-3 z-sticky flex size-6 cursor-pointer items-center justify-center rounded-full border border-default bg-surface text-muted outline-none before:absolute before:-inset-y-2.5 before:-inset-x-1 hover:text-strong focus-visible:opacity-100 focus-visible:ring-2 focus-visible:ring-focus ${strip ? '' : 'group-hover/sidebar:opacity-100 pointer-fine:opacity-0'}`}
    >
      <Icon name="chevron-right" size="xs" className={strip ? '' : 'rotate-180'} />
    </button>
  )
}
