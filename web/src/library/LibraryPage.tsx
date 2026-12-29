import { MenuButton } from '../reader/MenuButton'
import { useMemo, useState, type ReactNode, type RefObject } from 'react'
import type { Item } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { Dialog } from '../reader/Dialog'
import { AnswerPanel } from '../reader/AnswerPanel'
import { isEpisode } from '../reader/episodes'
import { tabs, type Tab } from '../reader/route'
import { SelectButton } from '../reader/ListHeader'
import { SearchField } from '../reader/SearchField'
import { useAsk } from '../reader/useAsk'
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
  onMenu,
  onSelect,
  choosing,
  decide,
}: {
  words: Words
  lang: string
  library: Library
  tab: Tab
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
  const row = (it: Item) => (
    <LibraryRow
      key={it.id}
      item={it}
      words={words}
      lang={lang}
      now={now}
      selected={peek === it.id}
      dated={!!typed || tab === 'new'}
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

  const articles = lib.items.filter((i) => !isEpisode(i))
  const episodes = lib.items.filter(isEpisode)
  const older = lib.hasMore && (
    <Button className="mt-6 max-lg:min-h-11" onClick={() => void lib.more()}>
      {w.older}
    </Button>
  )
  return (
    <main aria-label={w.title} className="min-w-0 flex-1 bg-surface lg:min-h-0 lg:overflow-y-auto">
      <div className={`page page--list ${choosing ? 'lg:flex lg:min-h-full lg:flex-col lg:pb-0' : 'pb-16'}`}>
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
          <MenuButton words={words} onMenu={onMenu} />
        </header>
        <div className="mt-5 flex flex-col gap-3">
          <SearchField
            words={words}
            name={w.find}
            hint={w.find}
            fieldRef={fieldRef}
            typed={lib.typed}
            canAsk={canAsk}
            asking={asker.asking}
            onTyped={lib.setTyped}
            onAsk={() => void asker.ask(typed)}
            onWatch={() => onWatch(typed)}
            onMute={() => onMute(typed)}
          />
        </div>
        {/* A search looks everywhere: the parts are back once it is over. */}
        {!typed && (
          <div
            role="group"
            aria-label={w.which}
            className="-mx-5 mt-4 flex gap-1.5 scroll-px-5 overflow-x-auto px-5 py-0.5 [scrollbar-width:none]"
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
            <Button
              variant="ghost"
              className="mt-2 -ms-3 max-w-full max-lg:min-h-11"
              onClick={() => onAskMemory(typed)}
            >
              <Icon name="library" /> <span className="truncate">{words.askAbout(typed)}</span>
            </Button>
            {lib.q && lib.loaded && (
              <>
                {articles.length > 0 && <ul className="mt-3">{articles.map(row)}</ul>}
                {episodes.length > 0 && (
                  <section className="mt-8">
                    <h2 className="text-meta font-semibold text-muted">{words.podcasts}</h2>
                    <ul className="mt-1">{episodes.map(row)}</ul>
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
                {lib.items.length + lib.kept.length === 0 && <Nothing title={w.notFound}>{w.notFoundBody}</Nothing>}
              </>
            )}
          </>
        ) : tab === 'kept' ? (
          kept
        ) : (
          <>
            {days.map((d) => (
              <section key={d.name} className="mt-8 first-of-type:mt-6">
                <h2 className="text-meta font-semibold text-muted">{d.name}</h2>
                <ul className="mt-1">{d.items.map(row)}</ul>
              </section>
            ))}
            {older}
            {lib.loaded && lib.items.length === 0 && <Nothing title={w.nothing[tab][0]}>{w.nothing[tab][1]}</Nothing>}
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
