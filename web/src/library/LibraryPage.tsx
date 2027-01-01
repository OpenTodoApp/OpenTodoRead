import { MenuButton } from '../reader/MenuButton'
import { useMemo, useState, type ReactNode, type RefObject } from 'react'
import type { Item, Source } from '../api'
import { FoundNames } from '../atlas/FoundNames'
import { GalaxyDoor } from '../galaxy/GalaxyDoor'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { Dialog } from '../reader/Dialog'
import { AnswerPanel } from '../reader/AnswerPanel'
import { isEpisode } from '../reader/episodes'
import { tabs, type Tab } from '../reader/route'
import { SelectButton } from '../reader/ListHeader'
import { CompactRow } from '../reader/CompactRow'
import { ListMenu } from '../reader/ListMenu'
import { CollectionFilter, MonthFilter, SourceFilter, type Narrow } from '../reader/Narrow'
import { useLook } from '../reader/useLook'
import { SearchField } from '../reader/SearchField'
import { useAsk } from '../reader/useAsk'
import { TimeDoor } from '../time/TimeDoor'
import { useWide } from '../settings/route'
import { Button, Icon, Problem } from '../ui'
import { KeptLine, LibraryRow } from './LibraryRow'
import type { Decide } from '../reader/ItemRow'
import type { Library } from './useLibrary'
import { dayName } from './when'

/** The parts always in view. */
const first: Tab[] = ['recent', 'toread', 'kept']

/** Every article in one place ("Libreria", proposal A, chosen by the maintainer): what the person touched last, what
 * waits to be read, what was read, what is kept and what was never opened, by the day, with one search over all of it.
 * Each row says where the article is, and has what can be decided about it. Nothing is counted. */
export function LibraryPage({
  words,
  lang,
  library: lib,
  tab,
  sources,
  collections,
  onNarrow,
  onQueue,
  now,
  peek,
  canAsk,
  fieldRef,
  kept,
  onTab,
  onOpen,
  onOpenKept,
  onAskMemory,
  onAdd,
  onWatch,
  onMute,
  onGalaxy,
  onName,
  onTime,
  onMenu,
  onSelect,
  choosing,
  decide,
}: {
  words: Words
  lang: string
  library: Library
  tab: Tab
  /** What it can be narrowed to. */
  sources: Source[]
  collections: string[]
  onNarrow: (to: Narrow) => void
  /** Lines up what a search found to be heard; absent where nothing can be. */
  onQueue?: () => void
  now?: number
  /** What can be decided about an article. */
  decide: (item: Item) => Decide
  /** The row the keys are on. */
  peek?: number | null
  canAsk: boolean
  fieldRef?: RefObject<HTMLInputElement | null>
  /** What is kept, when that is the part shown. */
  kept: ReactNode
  onTab: (tab: Tab) => void
  onOpen: (item: Item | { id: number }) => void
  onOpenKept: (id: number) => void
  /** Gathers what the person knows of a subject. */
  onAskMemory: (subject: string) => void
  /** Adds a page to read; absent on the demo. */
  onAdd?: () => void
  onWatch: (words: string) => void
  onMute: (words: string) => void
  onGalaxy: () => void
  /** Opens the page of a name; absent, a search finds none. */
  onName?: (id: number) => void
  /** Opens what fits in the time one has. */
  onTime: () => void
  /** Opens the sidebar on a phone. */
  onMenu: () => void
  /** Choosing many articles; absent where none are shown. */
  onSelect?: { on: boolean; run: () => void }
  /** What is under the list meanwhile. */
  choosing?: ReactNode
}) {
  const w = words.library
  const [problem, setProblem] = useState('')
  // On a phone three parts fit; the others are behind one button.
  const roomy = useWide()
  const [others, setOthers] = useState(false)
  const asker = useAsk(words, lang, setProblem)
  const typed = lib.typed.trim()
  const [look, turnLook] = useLook('library')
  const compact = look === 'compact'
  const { narrow } = lib
  const narrowed = Object.values(narrow).some(Boolean)
  const row = (it: Item) =>
    compact ? (
      <CompactRow
        key={it.id}
        item={it}
        words={words}
        lang={lang}
        now={now}
        sourced={!narrow.source}
        dated={!!typed}
        onOpen={onOpen}
        decide={{ ...decide(it), selected: peek === it.id }}
      />
    ) : (
      <LibraryRow
        key={it.id}
        item={it}
        words={words}
        lang={lang}
        now={now}
        selected={peek === it.id}
        dated={!!typed || tab === 'new'}
        searched={!!typed}
        onOpen={onOpen}
        decide={decide(it)}
      />
    )
  const days = useMemo(() => {
    const by = (i: Item) => (tab === 'new' ? i.published : (i.touched ?? i.published))
    const groups: { name: string; items: Item[] }[] = []
    for (const it of lib.items) {
      const name = dayName(by(it), lang, now)
      if (groups.at(-1)?.name === name) groups.at(-1)!.items.push(it)
      else groups.push({ name, items: [it] })
    }
    return groups
  }, [lib.items, tab, lang, now])

  // On one line each, a row has room of its own around what stands in it.
  const rows = compact ? '-mx-3' : ''
  const unfiltered = <Nothing title={words.narrow.nothing}>{words.narrow.nothingBody}</Nothing>
  const articles = lib.items.filter((i) => !isEpisode(i))
  const episodes = lib.items.filter(isEpisode)
  const older = lib.hasMore && (
    <Button className="mt-6 max-lg:min-h-11" onClick={() => void lib.more()}>
      {w.older}
    </Button>
  )
  return (
    <main aria-label={w.title} className="min-w-0 flex-1 bg-surface lg:min-h-0 lg:overflow-y-auto">
      <div className={`page ${choosing ? 'lg:flex lg:min-h-full lg:flex-col lg:pb-0' : 'pb-16'}`}>
        <header className="flex items-center gap-1">
          <h1 className="page-title">{w.title}</h1>
          <HelpLink words={words} page="library" topic={w.title} className="me-auto" />
          {onSelect && <SelectButton words={words} {...onSelect} className="max-lg:size-11" />}
          {onAdd && (
            <Button
              variant="ghost"
              className="ui-btn--icon max-lg:size-11 lg:-me-2"
              aria-label={tab === 'kept' ? words.keepPage : words.savePage}
              onClick={onAdd}
            >
              <Icon name="plus" />
            </Button>
          )}
          <ListMenu
            words={words}
            title={w.title}
            acts={[
              {
                icon: 'align-justify',
                label: words.compactView,
                on: compact,
                wide: true,
                run: () => turnLook('compact'),
              },
              ...(typed && onQueue ? [{ icon: 'list-end' as const, label: words.allToQueue, run: onQueue }] : []),
            ]}
          />
          <MenuButton words={words} onMenu={onMenu} />
        </header>
        <div className="mt-5 flex flex-col gap-3">
          <SearchField
            words={words}
            name={w.find}
            fieldRef={fieldRef}
            typed={lib.typed}
            canAsk={canAsk}
            asking={asker.asking}
            onTyped={lib.setTyped}
            onAsk={() => void asker.ask(typed)}
            onWatch={() => onWatch(typed)}
            onMute={() => onMute(typed)}
            onAskMemory={() => onAskMemory(typed)}
          />
          {!typed && (
            <div className="grid grid-cols-2 gap-2 lg:hidden">
              <GalaxyDoor words={words} onOpen={onGalaxy} />
              <TimeDoor words={words} onOpen={onTime} />
            </div>
          )}
        </div>
        {typed && lib.q && onName && <FoundNames q={lib.q} words={words} onOpen={(e) => onName(e.id)} />}
        <div className="mt-4 flex flex-col gap-2 lg:flex-row lg:flex-wrap lg:items-center lg:justify-between">
          {/* A search looks everywhere: the parts are back once it is over. */}
          {!typed && (
            <div
              role="group"
              aria-label={w.which}
              className="-mx-5 flex gap-1.5 scroll-px-5 overflow-x-auto px-5 py-0.5 [scrollbar-width:none] lg:mx-0 lg:px-0"
            >
              {tabs
                .filter((t) => first.includes(t) || roomy)
                .map((t) => (
                  <button
                    key={t}
                    ref={tab === t ? inView : undefined}
                    type="button"
                    aria-pressed={tab === t}
                    onClick={() => onTab(t)}
                    className={`flex min-h-9 shrink-0 cursor-pointer items-center rounded-full px-3.5 text-body pointer-coarse:min-h-11 ${tab === t ? 'bg-accent text-on-accent' : 'bg-sunken text-default hover:bg-hover'}`}
                  >
                    {w.tabs[t]}
                  </button>
                ))}
              {!roomy && (
                <button
                  ref={first.includes(tab) ? undefined : inView}
                  type="button"
                  aria-haspopup="dialog"
                  aria-label={first.includes(tab) ? words.more : `${w.tabs[tab]}. ${words.more}`}
                  onClick={() => setOthers(true)}
                  className={`flex min-h-11 min-w-11 shrink-0 cursor-pointer items-center justify-center gap-1 rounded-full px-3 text-body ${first.includes(tab) ? 'bg-sunken text-muted' : 'bg-accent text-on-accent'}`}
                >
                  {!first.includes(tab) && w.tabs[tab]}
                  <Icon
                    name={first.includes(tab) ? 'ellipsis' : 'chevron-right'}
                    size="sm"
                    className={first.includes(tab) ? '' : 'rotate-90'}
                  />
                </button>
              )}
            </div>
          )}
          {(typed || tab !== 'kept') && (
            <div className="flex min-w-0 items-center gap-1 max-lg:-mx-5 max-lg:overflow-x-auto max-lg:px-5 max-lg:[scrollbar-width:none] max-lg:*:shrink-0 lg:ms-auto lg:flex-wrap">
              <SourceFilter
                words={words}
                sources={sources}
                at={narrow}
                onPick={(to) => onNarrow({ ...narrow, ...to })}
              />
              <CollectionFilter
                words={words}
                collections={collections}
                at={narrow.label}
                onPick={(label) => onNarrow({ ...narrow, label })}
              />
              <MonthFilter
                words={words}
                lang={lang}
                of={lib.of}
                at={narrow.month}
                onPick={(month) => onNarrow({ ...narrow, month })}
              />
            </div>
          )}
        </div>
        <Problem>{problem || lib.problem}</Problem>
        {(asker.asking || asker.answer) && (
          <div className="mt-6 -mx-2">
            <AnswerPanel
              words={words}
              asking={asker.asking}
              answer={asker.answer}
              onOpen={(c) => onOpen(c)}
              onClose={asker.close}
            />
          </div>
        )}
        {typed ? (
          <>
            {lib.q && lib.loaded && (
              <>
                {articles.length > 0 && <ul className={`mt-3 ${rows}`}>{articles.map(row)}</ul>}
                {episodes.length > 0 && (
                  <section className="mt-8">
                    <h2 className="text-meta font-semibold text-muted">{words.podcasts}</h2>
                    <ul className={`mt-1 ${rows}`}>{episodes.map(row)}</ul>
                  </section>
                )}
                {older}
                {lib.kept.length > 0 && (
                  <section className="mt-8">
                    <h2 className="text-meta font-semibold text-muted">{w.alsoKept}</h2>
                    <ul className="mt-1">
                      {lib.kept.map((k) => (
                        <KeptLine
                          key={k.id}
                          kept={k}
                          words={words}
                          lang={lang}
                          now={now}
                          onOpen={onOpenKept}
                          onChanged={() => void lib.reload()}
                        />
                      ))}
                    </ul>
                  </section>
                )}
                {lib.items.length + lib.kept.length === 0 &&
                  (narrowed ? unfiltered : <Nothing title={w.notFound}>{w.notFoundBody}</Nothing>)}
              </>
            )}
          </>
        ) : tab === 'kept' ? (
          kept
        ) : (
          <>
            {days.map((d) => (
              <section key={d.name} className={compact ? 'mt-6' : 'mt-8 first-of-type:mt-6'}>
                <h2 className="text-meta font-semibold text-muted">{d.name}</h2>
                <ul className={`mt-1 ${rows}`}>{d.items.map(row)}</ul>
              </section>
            ))}
            {older}
            {lib.loaded &&
              lib.items.length === 0 &&
              (narrowed ? unfiltered : <Nothing title={w.nothing[tab][0]}>{w.nothing[tab][1]}</Nothing>)}
          </>
        )}
        {choosing}
      </div>
      {others && (
        <Dialog title={w.which} words={words} onClose={() => setOthers(false)} sheet>
          <ul className="-mx-2">
            {tabs
              .filter((t) => !first.includes(t))
              .map((t) => (
                <li key={t}>
                  <button
                    type="button"
                    aria-pressed={tab === t}
                    onClick={() => {
                      setOthers(false)
                      onTab(t)
                    }}
                    className="flex min-h-12 w-full cursor-pointer items-center gap-3 rounded-control px-2.5 text-start text-body text-default hover:bg-hover"
                  >
                    <Icon name={t === 'read' ? 'check' : 'circle'} size="sm" className="text-muted" />
                    {w.tabs[t]}
                  </button>
                </li>
              ))}
          </ul>
        </Dialog>
      )}
    </main>
  )
}

/** On a phone the parts are wider than the screen: the one shown is whole. */
const inView = (el: HTMLElement | null) => el?.scrollIntoView?.({ block: 'nearest', inline: 'nearest' })

/** An empty part, and what arrives in it. */
export function Nothing({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="mt-14 max-w-[44ch]">
      <p className="font-serif text-[1.375rem] leading-tight text-strong">{title}</p>
      <p className="mt-2 text-body text-muted">{children}</p>
    </div>
  )
}
