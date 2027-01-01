import type { Front, LabelCount, Source, Watcher } from '../api'
import type { Words } from '../i18n/words'
import type { Command } from '../keys/commands'
import { about, groups } from '../settings/sections'
import { lastAsked } from '../time/asked'
import type { Place } from './place'
import type { Page, Tab } from './route'
import type { Home } from './Sidebar'

/** What the command bar can do in the reader: every place, what the person follows, and what opens a dialog. */
export function barCommands({
  words,
  demo,
  sources,
  folders,
  labels,
  watchers,
  fronts = [],
  byDate = false,
  onHome,
  onTab,
  onPage,
  onPlace,
  onSettings,
  onAdd,
  onSave,
  onNewWatcher,
  onFront = () => {},
  onNewFront,
  onNewCollection,
  onKeys,
}: {
  words: Words
  demo: boolean
  sources: Pick<Source, 'id' | 'name' | 'title' | 'url'>[]
  folders: string[]
  labels: Pick<LabelCount, 'label'>[]
  watchers: Watcher[]
  /** The pages like Today that the person made. */
  fronts?: Front[]
  /** Whether the first place is every unread article and not the five of today. */
  byDate?: boolean
  onHome: (to: Home) => void
  /** Opens a part of the library. */
  onTab: (tab: Tab) => void
  onPage: (to: Page) => void
  onPlace: (p: Place) => void
  onSettings: (section?: string) => void
  onAdd: (what: 'site' | 'mail') => void
  onSave: () => void
  onNewWatcher: () => void
  onFront?: (id: string) => void
  onNewFront?: () => void
  onNewCollection: () => void
  onKeys: () => void
}): Command[] {
  const kinds = words.commandBar
  const sections = [...groups(words, demo).flatMap((g) => g.sections), about(words)]
  const go = { group: 'go' } as const
  const act = { group: 'do' } as const
  const follow = { group: 'follow', typed: true } as const
  return [
    {
      ...go,
      id: 'today',
      label: byDate ? words.unread : words.tabToday,
      icon: byDate ? 'inbox' : 'sparkles',
      shortcut: 'goToday',
      run: () => onHome('today'),
    },
    ...fronts.map((f): Command => ({
      ...go,
      id: `front:${f.id}`,
      label: f.name,
      kind: kinds.front,
      icon: 'newspaper',
      run: () => onFront(f.id),
    })),
    {
      ...go,
      id: 'podcasts',
      label: words.podcasts,
      icon: 'headphones',
      shortcut: 'goPodcasts',
      run: () => onHome('podcasts'),
    },
    {
      ...go,
      id: 'library',
      label: words.library.title,
      icon: 'library',
      shortcut: 'goLibrary',
      run: () => onHome('library'),
    },
    {
      ...go,
      id: 'kept',
      label: words.library.tabs.kept,
      icon: 'bookmark',
      shortcut: 'goKept',
      run: () => onTab('kept'),
    },
    { ...go, id: 'toread', label: words.library.tabs.toread, icon: 'clock', run: () => onTab('toread') },
    { ...go, id: 'read', label: words.library.tabs.read, icon: 'check', run: () => onTab('read') },
    {
      ...go,
      id: 'galaxy',
      label: words.galaxy.title,
      icon: 'orbit',
      shortcut: 'goGalaxy',
      run: () => onHome('galaxy'),
    },
    {
      ...go,
      id: 'tables',
      label: words.tables.title,
      icon: 'lamp-desk',
      shortcut: 'goTables',
      run: () => onHome('tables'),
    },
    {
      ...go,
      id: 'explore',
      label: words.explore,
      icon: 'compass',
      shortcut: 'goExplore',
      run: () => onHome('explore'),
    },
    {
      ...go,
      id: 'time',
      label: words.time.title(lastAsked().minutes),
      icon: 'hourglass',
      shortcut: 'goTime',
      run: () => onPage('/time'),
    },
    { ...go, id: 'all', label: words.everything, icon: 'inbox', run: () => onPlace({ show: 'all' }) },
    { ...go, id: 'sources', label: words.sources, icon: 'rss', run: () => onPage('/sources') },
    {
      ...go,
      id: 'collections',
      label: words.labels,
      icon: 'tag',
      shortcut: 'goCollections',
      run: () => onPage('/collections'),
    },
    {
      ...go,
      id: 'atlas',
      label: words.atlas.title,
      icon: 'waypoints',
      shortcut: 'goAtlas',
      run: () => onPage('/atlas'),
    },
    { ...go, id: 'stats', label: words.stats.title, icon: 'chart-column', run: () => onPage('/statistics') },
    { ...go, id: 'settings', label: words.settings, icon: 'settings', shortcut: 'goSettings', run: () => onSettings() },
    ...sections.map((s): Command => ({
      ...go,
      id: `settings:${s.id}`,
      label: s.label,
      kind: words.settings,
      icon: s.icon,
      typed: true,
      run: () => onSettings(s.id),
    })),
    ...watchers.map((w): Command => ({
      ...follow,
      id: `watcher:${w.id}`,
      label: w.name,
      kind: kinds.watcher,
      icon: 'eye',
      run: () => onPlace({ show: 'all', watcher: w }),
    })),
    ...labels.map(({ label }): Command => ({
      ...follow,
      id: `label:${label}`,
      label,
      kind: kinds.collection,
      icon: 'tag',
      run: () => onPlace({ show: 'all', label }),
    })),
    ...folders.map((folder): Command => ({
      ...follow,
      id: `folder:${folder}`,
      label: folder,
      kind: kinds.folder,
      icon: 'folder',
      run: () => onPlace({ show: 'all', folder }),
    })),
    ...sources.map((s): Command => ({
      ...follow,
      id: `source:${s.id}`,
      label: s.name || s.title || s.url,
      kind: kinds.source,
      icon: 'rss',
      run: () => onPlace({ show: 'all', source: s.id }),
    })),
    { ...act, id: 'add', label: words.addSource, icon: 'plus', run: () => onAdd('site') },
    { ...act, id: 'mail', label: kinds.mail, icon: 'mail', run: () => onAdd('mail') },
    ...(demo ? [] : [{ ...act, id: 'save', label: words.savePage, icon: 'clock', run: onSave } as Command]),
    { ...act, id: 'collection', label: words.newLabel, icon: 'tag', run: onNewCollection },
    { ...act, id: 'tidy', label: words.loose.title, icon: 'inbox', run: () => onPage('/tidy') },
    { ...act, id: 'watch', label: words.newWatcher, icon: 'eye', run: onNewWatcher },
    ...(onNewFront
      ? [{ ...act, id: 'front', label: words.fronts.add, icon: 'newspaper', run: onNewFront } as Command]
      : []),
    { ...act, id: 'keys', label: words.allKeys, icon: 'list', shortcut: 'help', run: onKeys },
  ]
}
