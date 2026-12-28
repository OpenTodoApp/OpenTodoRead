import { useState } from 'react'
import type { Pin, Source } from '../api'
import type { Words } from '../i18n/words'
import { Icon, SidebarGroup, SidebarItem } from '../ui'
import type { Place } from './place'

const key = 'otr.folders'

/** The folders the person opened or closed on this device. */
function read(): Record<string, boolean> {
  try {
    return (JSON.parse(localStorage.getItem(key) ?? '{}') as Record<string, boolean> | null) ?? {}
  } catch {
    return {}
  }
}

/** Every folder and source in the sidebar with how many articles are unread, for who wants them (Settings › Appearance).
 * The arrow opens a folder and its name lists it: two buttons, as choosing a place closes the drawer on a phone. */
export function SidebarFolders({
  words,
  sources,
  at,
  onPlace,
}: {
  words: Words
  sources: Source[]
  /** The place shown, unless it is marked among the pins. */
  at?: Pick<Pin, 'kind' | 'ref'>
  onPlace: (p: Place) => void
}) {
  const [turned, setTurned] = useState(read)
  const folders = new Map<string, Source[]>()
  for (const s of sources) folders.set(s.folder, [...(folders.get(s.folder) ?? []), s])
  const loose = folders.get('') ?? []
  folders.delete('')
  const current = at?.kind === 'source' ? at.ref : undefined

  function turn(folder: string, open: boolean) {
    const next = { ...turned, [folder]: open }
    setTurned(next)
    try {
      localStorage.setItem(key, JSON.stringify(next))
    } catch {
      /* no room, or not allowed: it holds until the app is closed */
    }
  }

  const source = (s: Source) => (
    <SidebarItem
      key={s.id}
      icon={s.podcast ? 'headphones' : 'rss'}
      label={
        <span className="flex items-center gap-2">
          <span className="min-w-0 truncate">{s.name}</span>
          {s.error && (
            <span role="img" aria-label={words.sourceError} className="size-1.5 shrink-0 rounded-full bg-danger" />
          )}
        </span>
      }
      data-tip={s.error ? `${words.sourceError}: ${s.error}` : undefined}
      count={s.unread}
      tone={s.unread ? 'own' : 'quiet'}
      active={current === s.id}
      onClick={() => onPlace({ show: 'unread', source: s.id })}
    />
  )

  return (
    <SidebarGroup title={words.sources}>
      {[...folders].map(([folder, list]) => {
        const holds = list.some((s) => s.id === current)
        const open = turned[folder] ?? holds
        const unread = list.reduce((n, s) => n + s.unread - (s.episodes ?? 0), 0)
        return (
          <div key={folder}>
            <div className="relative">
              {/* Over the room the name leaves for an icon; for a finger, out to the edge as well. */}
              <button
                type="button"
                aria-label={open ? words.closeFolder(folder) : words.openFolder(folder)}
                aria-expanded={open}
                onClick={() => turn(folder, !open)}
                className="absolute inset-y-0 start-0 z-raised flex w-9 cursor-pointer items-center justify-center rounded-control text-quiet max-lg:-start-2 max-lg:w-11 max-lg:ps-2 hover:text-strong"
              >
                <Icon name="chevron-right" size="xs" className={`transition-transform ${open ? 'rotate-90' : ''}`} />
              </button>
              <SidebarItem
                leading={<span />}
                label={folder}
                count={unread}
                tone={unread ? 'own' : 'quiet'}
                active={(at?.kind === 'folder' && at.ref === folder) || (holds && !open)}
                onClick={() => onPlace({ show: 'unread', folder })}
              />
            </div>
            {open && <div className="ms-4 mt-0.5 space-y-0.5">{list.map(source)}</div>}
          </div>
        )
      })}
      {loose.map(source)}
    </SidebarGroup>
  )
}
