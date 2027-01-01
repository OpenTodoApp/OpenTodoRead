import { useEffect, useRef, useState, type ReactNode } from 'react'
import type { Entity, EntityCount, EntityKind, Item, NameOf } from '../api'
import type { Words } from '../i18n/words'
import { KeptLine, LibraryRow } from '../library/LibraryRow'
import type { Decide } from '../reader/ItemRow'
import { ListMenu } from '../reader/ListMenu'
import { MenuButton } from '../reader/MenuButton'
import { Button, Icon, Problem } from '../ui'
import { NameMap } from './NameMap'

/** Where the page of a name leads. */
export type NameWays = {
  lang: string
  now?: number
  demo?: boolean
  decide: (item: Item) => Decide
  onOpen: (item: Pick<Item, 'id'>) => void
  onOpenKept: (id: number) => void
  /** Something kept was moved or taken out. */
  onChanged: () => void
  /** Lists every article that names it. */
  onAll: (e: Entity) => void
  onSource: (id: string) => void
  /** Makes a watcher that finds it. */
  onWatch: (e: Entity) => void
  /** Gathers what the person knows of it. */
  onKnow: (name: string) => void
  onBack: () => void
}

/** Kept things, and highlights, shown before one asks for the others. */
const FIRST = 6
const KINDS: [EntityKind, 'user-round' | 'building-2' | 'map-pin' | 'hash'][] = [
  ['person', 'user-round'],
  ['org', 'building-2'],
  ['place', 'map-pin'],
  ['topic', 'hash'],
]

/** Everything on one name: a sentence of a source that says who or what it is, the names it appears with, what the person
 * highlighted and kept, the newest articles each with the sentence that names it, and who writes about it. Names that
 * may be confused are at the end, for the person to join: Read never does by itself. */
export function NamePage({
  words,
  lang,
  now,
  demo,
  id,
  name: n,
  pressed,
  problem,
  decide,
  onName,
  onFront,
  onOpen,
  onOpenKept,
  onChanged,
  onAll,
  onSource,
  onWatch,
  onKnow,
  onKind,
  onHide,
  onSame,
  onBack,
  onMenu,
}: NameWays & {
  words: Words
  id: number
  /** Nothing yet while it loads, null when it is not there any more. */
  name?: NameOf | null
  /** What is known of it before its page comes. */
  pressed?: EntityCount
  problem?: string
  onName: (e: EntityCount) => void
  onFront: () => void
  onKind: (kind: EntityKind) => void
  onHide: (hidden: boolean) => void
  onSame: (other: number, same: boolean) => void
  /** Opens the sidebar on a phone. */
  onMenu: () => void
}) {
  const a = words.atlas
  /** The parts shown whole, of this name. */
  const [whole, setWhole] = useState<{ id: number; marks?: boolean; memory?: boolean }>({ id })
  const all = whole.id === id ? whole : { id }
  const page = useRef<HTMLElement>(null)
  // Each name begins at the top of its page.
  useEffect(() => {
    page.current?.scrollTo?.({ top: 0 })
    window.scrollTo?.({ top: 0 })
  }, [id])
  const shown = n ?? pressed
  const centre = shown && { id: shown.id, kind: shown.kind, name: shown.name, count: 0 }
  return (
    <main
      ref={page}
      aria-label={shown?.name ?? a.title}
      className="min-w-0 flex-1 bg-surface lg:min-h-0 lg:overflow-y-auto"
    >
      <div className="page pb-16">
        <div className="flex items-center gap-1 lg:-mt-6">
          <Button variant="ghost" className="-ms-3 max-lg:min-h-11" onClick={onBack}>
            <Icon name="arrow-left" /> {words.back}
          </Button>
          <Button variant="ghost" className="min-h-11 lg:hidden" onClick={onFront}>
            <Icon name="waypoints" /> {a.title}
          </Button>
          <span className="me-auto" />
          {n && (
            <ListMenu
              words={words}
              title={n.name}
              label={words.moreActions}
              acts={[
                { icon: 'eye', label: words.newWatcher, run: () => onWatch(n) },
                { icon: 'bookmark', label: a.know, run: () => onKnow(n.name) },
                ...KINDS.map(([kind, icon], i) => ({
                  icon,
                  label: a.isA[kind || 'topic'],
                  on: n.kind === kind,
                  apart: i === 0,
                  run: () => onKind(n.kind === kind ? '' : kind),
                })),
                { icon: 'eye-off', label: a.hide, apart: true, run: () => onHide(true) },
              ]}
            />
          )}
          <MenuButton words={words} onMenu={onMenu} />
        </div>
        <Problem>{problem}</Problem>
        {n === null ? (
          <div className="mt-10">
            <h1 className="page-title">{a.gone}</h1>
            <Button className="mt-5 max-lg:min-h-11" onClick={() => onHide(false)}>
              <Icon name="rotate-ccw" /> {words.undo}
            </Button>
          </div>
        ) : (
          <>
            <header className="mt-4">
              <h1 className="page-title break-words">{shown?.name ?? ' '}</h1>
              <p className="mt-1.5 min-h-5 text-body text-muted">
                {n &&
                  [n.kind && words[n.kind], a.articles(n.articles), n.kept > 0 && a.kept(n.kept)]
                    .filter(Boolean)
                    .join(' · ')}
              </p>
              {n?.intro && (
                <figure className="mt-5 max-w-[44rem]">
                  <blockquote className="font-serif text-[1.1875rem] leading-[1.55] text-default">
                    {n.intro.text}
                  </blockquote>
                  <figcaption className="mt-1.5">
                    <button
                      type="button"
                      onClick={() => onOpen({ id: n.intro!.itemId })}
                      className="cursor-pointer text-meta text-muted hover:text-strong hover:underline"
                    >
                      {n.intro.source}
                    </button>
                  </figcaption>
                </figure>
              )}
            </header>
            {centre && (!n || n.beside.length > 0) && (
              <div className="mt-4">
                <NameMap
                  names={[centre, ...(n?.beside ?? [])]}
                  ties={n?.ties ?? []}
                  centre={centre.id}
                  label={a.beside(centre.name)}
                  onOpen={onName}
                />
              </div>
            )}
            {n && (
              <>
                {n.marks.length > 0 && (
                  <Part title={a.marks}>
                    <ul className="mt-4 grid gap-x-12 gap-y-6 lg:grid-cols-2">
                      {(all.marks ? n.marks : n.marks.slice(0, FIRST)).map((m) => (
                        <li key={m.id}>
                          <button
                            type="button"
                            onClick={() => onOpenKept(m.keptId)}
                            className="group/mark flex w-full cursor-pointer flex-col gap-1.5 border-s-2 border-accent ps-4 text-start"
                          >
                            <span className="line-clamp-5 font-serif text-[1.0625rem] leading-[1.5] text-strong">
                              {m.quote}
                            </span>
                            {m.note && <span className="text-body text-default">{m.note}</span>}
                            <span className="text-meta text-muted group-hover/mark:underline">{m.title}</span>
                          </button>
                        </li>
                      ))}
                    </ul>
                    {!all.marks && n.marks.length > FIRST && (
                      <More words={words} onMore={() => setWhole({ ...all, marks: true })} />
                    )}
                  </Part>
                )}
                {n.items.length > 0 && (
                  <Part title={a.newest}>
                    <ul className="mt-2">
                      {n.items.map((it) => (
                        <LibraryRow
                          key={it.id}
                          item={it}
                          words={words}
                          lang={lang}
                          now={now}
                          searched
                          saying={it.saying}
                          decide={decide(it)}
                          onOpen={onOpen}
                        />
                      ))}
                    </ul>
                    {n.articles > n.items.length && (
                      <Button className="mt-5 max-lg:min-h-11" onClick={() => onAll(n)}>
                        {a.all(n.articles)}
                      </Button>
                    )}
                  </Part>
                )}
                {n.memory.length > 0 && (
                  <Part title={a.memory}>
                    <ul className="mt-2">
                      {(all.memory ? n.memory : n.memory.slice(0, FIRST)).map((k) => (
                        <KeptLine
                          key={k.id}
                          kept={k}
                          words={words}
                          lang={lang}
                          now={now}
                          demo={demo}
                          onOpen={onOpenKept}
                          onChanged={onChanged}
                        />
                      ))}
                    </ul>
                    {!all.memory && n.memory.length > FIRST && (
                      <More words={words} onMore={() => setWhole({ ...all, memory: true })} />
                    )}
                  </Part>
                )}
                {n.sources.length > 1 && (
                  <Part title={a.sources}>
                    <ul className="mt-4 flex flex-wrap gap-2">
                      {n.sources.map((s) => (
                        <li key={s.id}>
                          <Button size="sm" className="rounded-full max-lg:min-h-11" onClick={() => onSource(s.id)}>
                            {s.title}
                            <span className="font-normal text-muted tabular-nums">{s.count}</span>
                          </Button>
                        </li>
                      ))}
                    </ul>
                  </Part>
                )}
                {n.like.length + n.joined.length > 0 && (
                  <Part title={a.like}>
                    <ul className="mt-2 max-w-[36rem]">
                      {n.joined.map((j) => (
                        <Alike key={j.id} name={j.name}>
                          <Button
                            size="sm"
                            variant="ghost"
                            className="max-lg:min-h-11"
                            aria-label={`${a.apart}: ${j.name}`}
                            onClick={() => onSame(j.id, false)}
                          >
                            {a.apart}
                          </Button>
                        </Alike>
                      ))}
                      {n.like.map((l) => (
                        <Alike key={l.id} name={l.name} count={a.articles(l.count)} onOpen={() => onName(l)}>
                          <Button
                            size="sm"
                            className="max-lg:min-h-11"
                            aria-label={`${a.same}: ${l.name}`}
                            onClick={() => onSame(l.id, true)}
                          >
                            {a.same}
                          </Button>
                        </Alike>
                      ))}
                    </ul>
                  </Part>
                )}
              </>
            )}
          </>
        )}
      </div>
    </main>
  )
}

const More = ({ words, onMore }: { words: Words; onMore: () => void }) => (
  <Button variant="ghost" className="-ms-3 mt-4 max-lg:min-h-11" onClick={onMore}>
    {words.more}
  </Button>
)

function Part({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="mt-12">
      <h2 className="part-title">{title}</h2>
      {children}
    </section>
  )
}

/** A name that may be the same one, or that the person says is. */
function Alike({
  name,
  count,
  onOpen,
  children,
}: {
  name: string
  count?: string
  onOpen?: () => void
  children: ReactNode
}) {
  return (
    <li className="flex items-center gap-3 border-b border-soft py-2 last:border-b-0">
      <span className="flex min-w-0 flex-1 items-baseline gap-2">
        {onOpen ? (
          <button
            type="button"
            onClick={onOpen}
            className="min-w-0 cursor-pointer truncate font-serif text-[1.0625rem] text-strong hover:underline"
          >
            {name}
          </button>
        ) : (
          <span className="truncate font-serif text-[1.0625rem] text-strong">{name}</span>
        )}
        {count && <span className="shrink-0 text-meta text-muted">{count}</span>}
      </span>
      {children}
    </li>
  )
}
