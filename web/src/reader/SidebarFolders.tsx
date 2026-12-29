import { useState, type HTMLAttributes, type ReactNode } from 'react'
import type { Arranged, Pin, Source } from '../api'
import type { Words } from '../i18n/words'
import { Button, Icon, SidebarGroup, SidebarItem } from '../ui'
import { arrangedOf, dropped, stepped, type Moved } from './arrange'
import { startDrag } from './drag'
import type { Place } from './place'

const key = 'otr.folders'
/** Under what the pointer holds. */
const UNDER = 'data-drop-over:bg-accent-soft data-drop-over:ring-1 data-drop-over:ring-accent data-drop-over:ring-inset'

/** The folders the person opened or closed on this device. */
function read(): Record<string, boolean> {
  try {
    return (JSON.parse(localStorage.getItem(key) ?? '{}') as Record<string, boolean> | null) ?? {}
  } catch {
    return {}
  }
}

/** Something as the `data-drop` of what it is let go on, and back. */
const said = (m: Moved) => ('folder' in m ? `folder:${m.folder}` : `source:${m.source}`)
const meant = (s: string): Moved =>
  s.startsWith('folder:') ? { folder: s.slice('folder:'.length) } : { source: s.slice('source:'.length) }

/** Every folder and source in the sidebar with how many articles are unread, for who wants them (Settings › Appearance).
 * The arrow opens a folder and its name lists it: two buttons, as choosing a place closes the drawer on a phone.
 * They stay in the person's own order: dragged with a mouse, moved with Alt and an arrow, or, with a finger too, with
 * the arrows that the button of the title shows. */
export function SidebarFolders({
  words,
  sources,
  at,
  onPlace,
  onArrange,
}: {
  words: Words
  sources: Source[]
  /** The place shown, unless it is marked among the pins. */
  at?: Pick<Pin, 'kind' | 'ref'>
  onPlace: (p: Place) => void
  /** Puts them in an order; none is by name again. */
  onArrange: (to: Arranged[]) => void
}) {
  const [turned, setTurned] = useState(read)
  const [arranging, setArranging] = useState(false)
  /** What the pointer holds. */
  const [held, setHeld] = useState<Moved>()
  const all = arrangedOf(sources)
  const byId = new Map(sources.map((s) => [s.id, s]))
  const loose = all.at(-1)!.sources
  const current = at?.kind === 'source' ? at.ref : undefined
  const inFolder = held && 'source' in held && !loose.includes(held.source)

  function turn(folder: string, open: boolean) {
    const next = { ...turned, [folder]: open }
    setTurned(next)
    try {
      localStorage.setItem(key, JSON.stringify(next))
    } catch {
      /* no room, or not allowed: it holds until the app is closed */
    }
  }

  /** What lets a row be moved, and let another go on it. */
  function movable(what: Moved, name: string): HTMLAttributes<HTMLElement> & Record<`data-${string}`, string> {
    return {
      'data-drop': said(what),
      className: UNDER,
      onPointerDown: (e) =>
        startDrag(e, name, {
          onLift: () => setHeld(what),
          onDrop: (on) => {
            const to = dropped(all, what, meant(on))
            if (to) onArrange(to)
          },
          onEnd: () => setHeld(undefined),
        }),
      onKeyDown: (e) => {
        const by = e.key === 'ArrowUp' ? -1 : e.key === 'ArrowDown' ? 1 : 0
        if (!by || !e.altKey || e.ctrlKey || e.metaKey || e.shiftKey) return
        e.preventDefault()
        const to = stepped(all, what, by)
        if (to) onArrange(to)
      },
    }
  }

  const row = (what: Moved, name: string, item: ReactNode) => {
    if (!arranging) return item
    const move = (by: 1 | -1, label: string, icon: 'arrow-up' | 'arrow-down') => {
      const to = stepped(all, what, by)
      return (
        <Button
          variant="ghost"
          size="sm"
          className="ui-btn--icon max-lg:size-11"
          aria-label={label}
          aria-disabled={!to}
          onClick={() => to && onArrange(to)}
        >
          <Icon name={icon} size="xs" className={to ? '' : 'opacity-40'} />
        </Button>
      )
    }
    return (
      <div className="flex items-center">
        <div className="min-w-0 flex-1">{item}</div>
        {move(-1, words.moveUp(name), 'arrow-up')}
        {move(1, words.moveDown(name), 'arrow-down')}
      </div>
    )
  }

  const source = (id: string) => {
    const s = byId.get(id)!
    return (
      <div key={s.id}>
        {row(
          { source: s.id },
          s.name,
          <SidebarItem
            {...movable({ source: s.id }, s.name)}
            icon={s.podcast ? 'headphones' : 'rss'}
            label={
              <span className="flex items-center gap-2">
                <span className="min-w-0 truncate">{s.name}</span>
                {s.error && (
                  <span
                    role="img"
                    aria-label={words.sourceError}
                    className="size-1.5 shrink-0 rounded-full bg-danger"
                  />
                )}
              </span>
            }
            data-tip={s.error ? `${words.sourceError}: ${s.error}` : undefined}
            count={s.unread}
            tone={s.unread ? 'own' : 'quiet'}
            active={current === s.id}
            onClick={() => onPlace({ show: 'unread', source: s.id })}
          />,
        )}
      </div>
    )
  }

  return (
    <SidebarGroup
      title={words.sources}
      actions={
        <>
          {arranging && (
            <Button variant="ghost" size="sm" onClick={() => onArrange([])}>
              {words.byName}
            </Button>
          )}
          <Button
            variant="ghost"
            size="sm"
            className={`ui-btn--icon max-lg:size-11 ${arranging ? 'text-accent' : ''}`}
            aria-label={words.arrange}
            aria-pressed={arranging}
            onClick={() => setArranging(!arranging)}
          >
            <Icon name="arrow-up-down" size="xs" />
          </Button>
        </>
      }
    >
      {all.slice(0, -1).map(({ folder, sources: ids }) => {
        const holds = !!current && ids.includes(current)
        const open = turned[folder] ?? holds
        const unread = ids.reduce((n, id) => n + byId.get(id)!.unread - (byId.get(id)!.episodes ?? 0), 0)
        return (
          <div key={folder}>
            {row(
              { folder },
              folder,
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
                  {...movable({ folder }, folder)}
                  leading={<span />}
                  label={folder}
                  count={unread}
                  tone={unread ? 'own' : 'quiet'}
                  active={(at?.kind === 'folder' && at.ref === folder) || (holds && !open)}
                  onClick={() => onPlace({ show: 'unread', folder })}
                />
              </div>,
            )}
            {open && <div className="ms-4 mt-0.5 space-y-0.5">{ids.map(source)}</div>}
          </div>
        )
      })}
      {loose.map(source)}
      {/* The way out of a folder, while a source of one is held. */}
      {inFolder && (
        <div
          data-drop="folder:"
          className={`rounded-control border border-dashed border-default px-2 py-1.5 text-meta text-muted ${UNDER}`}
        >
          {words.noFolderHere}
        </div>
      )}
    </SidebarGroup>
  )
}
