import { useState } from 'react'
import type { Atlas, EntityCount, EntityKind } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { Nothing } from '../library/LibraryPage'
import { MenuButton } from '../reader/MenuButton'
import { Button, Icon, Problem } from '../ui'
import { hueOfKind, KindDot, NameMap } from './NameMap'

/** With fewer names a map is mostly empty: the list says it all. */
const MAPPED = 8
/** How many names are listed at first. */
const FIRST = 60
const KINDS = ['all', 'person', 'org', 'place'] as const

/** The first page of the atlas: the names most articles have on a map, each near those it appears with, then all of them
 * in the same order: what most sources write about first. Typing finds a name by how it begins. */
export function AtlasFront({
  words,
  atlas,
  kind,
  onKind,
  typed,
  onTyped,
  found,
  problem,
  onOpen,
  onMenu,
}: {
  words: Words
  /** Nothing yet while it loads. */
  atlas?: Atlas
  kind: EntityKind | 'all'
  onKind: (kind: EntityKind | 'all') => void
  typed: string
  onTyped: (typed: string) => void
  /** The names that begin as what is typed. */
  found?: EntityCount[]
  problem?: string
  onOpen: (e: EntityCount) => void
  onMenu: () => void
}) {
  const a = words.atlas
  const [all, setAll] = useState(false)
  const names = atlas?.names ?? []
  const listed = typed.trim() ? (found ?? []) : all ? names : names.slice(0, FIRST)
  const bare = atlas && names.length === 0 && kind === 'all'
  return (
    <main aria-label={a.title} className="min-w-0 flex-1 bg-surface lg:min-h-0 lg:overflow-y-auto">
      <div className="page pb-16">
        <header className="flex items-center gap-1">
          <h1 className="page-title">{a.title}</h1>
          <HelpLink words={words} page="atlas" topic={a.title} className="me-auto" />
          <MenuButton words={words} onMenu={onMenu} />
        </header>
        {!bare && (
          <div className="mt-5 flex flex-wrap items-center gap-3">
            <label className="search-box w-full lg:w-72">
              <Icon name="search" />
              <input
                type="search"
                value={typed}
                maxLength={100}
                onChange={(e) => onTyped(e.target.value)}
                placeholder={a.find}
                aria-label={a.find}
              />
            </label>
            <div role="group" aria-label={a.kinds} className="-mx-1 flex max-w-full gap-1 overflow-x-auto px-1 py-0.5">
              {KINDS.map((k) => (
                <button
                  key={k}
                  type="button"
                  aria-pressed={kind === k}
                  onClick={() => onKind(k)}
                  className={`flex min-h-8 shrink-0 cursor-pointer items-center gap-1.5 rounded-full text-body lg:gap-2 lg:px-3 pointer-coarse:min-h-11 ${k === 'all' ? 'px-3.5' : 'px-2.5'} ${kind === k ? 'bg-selected text-strong' : 'text-muted hover:bg-hover hover:text-default'}`}
                >
                  {k !== 'all' && (
                    <span aria-hidden="true" data-hue={hueOfKind[k]} className="size-1.5 rounded-full bg-hue-solid" />
                  )}
                  {a.every[k]}
                </button>
              ))}
            </div>
          </div>
        )}
        <Problem>{problem}</Problem>
        {bare && <Nothing title={atlas.reading ? a.reading : a.nothing}>{atlas.reading ? '' : a.nothingBody}</Nothing>}
        {!typed.trim() && names.length >= MAPPED && (
          <div className="mt-4">
            <NameMap names={names} ties={atlas!.ties} label={a.map} onOpen={onOpen} />
          </div>
        )}
        {typed.trim() && found?.length === 0 && <Nothing title={a.notFound}>{''}</Nothing>}
        {atlas && !bare && !typed.trim() && names.length === 0 && <Nothing title={a.noneOfKind}>{''}</Nothing>}
        {listed.length > 0 && (
          <ul
            aria-label={a.names}
            className="mt-8 grid gap-x-10 border-t border-soft pt-6 sm:grid-cols-2 lg:grid-cols-3"
          >
            {listed.map((n) => (
              <li key={n.id}>
                <button
                  type="button"
                  onClick={() => onOpen(n)}
                  className="-mx-2 flex min-h-9 w-[calc(100%+1rem)] cursor-pointer items-center gap-2.5 rounded-control px-2 text-start hover:bg-hover pointer-coarse:min-h-11"
                >
                  {n.kind && <KindDot kind={n.kind} />}
                  <span className="min-w-0 flex-1 truncate font-serif text-[1.0625rem] text-strong">{n.name}</span>
                </button>
              </li>
            ))}
          </ul>
        )}
        {!typed.trim() && !all && names.length > FIRST && (
          <Button variant="ghost" className="-ms-3 mt-4 max-lg:min-h-11" onClick={() => setAll(true)}>
            {words.more}
          </Button>
        )}
      </div>
    </main>
  )
}
