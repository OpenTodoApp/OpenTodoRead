import { useState, type ReactNode } from 'react'
import type { Category, Mark } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'

/** Where the memory opens (proposal A of Proposals/calm): one question, a few highlights given back, and the categories as
 * shelves. The list and its tree are behind a shelf, or behind all of it. */
export function MemoryFront({
  words,
  marks,
  categories,
  unplaced,
  total,
  typed,
  found,
  onTyped,
  onAsk,
  onShelf,
  onOpenKept,
  onKeep,
  onGoBackOver,
  onRoutes,
  onGalaxy,
  onMenu,
}: {
  words: Words
  marks: Mark[]
  categories: Category[]
  /** Whether something kept has no category yet. */
  unplaced: boolean
  /** How much there is; undefined while it loads. */
  total?: number
  typed: string
  /** What the words written find, in place of the highlights and the shelves. */
  found?: ReactNode
  onTyped: (q: string) => void
  /** Gathers what the person knows of a subject. */
  onAsk: (subject: string) => void
  /** Opens the list of a category, '-' for what has none, '' for everything. */
  onShelf: (path: string) => void
  onOpenKept: (id: number) => void
  onKeep: () => void
  /** Goes back over a few highlights, one at a time. */
  onGoBackOver: () => void
  onRoutes: () => void
  onGalaxy: () => void
  onMenu: () => void
}) {
  const tops = categories.filter((c) => !c.path.includes('/'))
  const heading = 'font-serif text-[1.375rem] leading-tight text-strong'
  return (
    <main aria-label={words.memory} className="min-w-0 flex-1 bg-surface lg:min-h-0 lg:overflow-y-auto">
      <div className="mx-auto w-full max-w-[62rem] px-5 pt-[calc(1.5rem+env(safe-area-inset-top))] pb-16 lg:px-12 lg:pt-14">
        <header className="flex items-center gap-1">
          <Button
            variant="ghost"
            className="ui-btn--icon -ms-3 size-11 lg:hidden"
            aria-label={words.menu}
            aria-haspopup="dialog"
            onClick={onMenu}
          >
            <Icon name="menu" />
          </Button>
          <h1 className="font-serif text-[2rem] leading-[1.12] tracking-[-0.015em] text-strong">{words.memory}</h1>
          <HelpLink words={words} page="memory" topic={words.memory} />
          <Button variant="ghost" className="ms-auto -me-3 max-lg:min-h-11" onClick={onKeep}>
            <Icon name="plus" /> <span className="max-lg:sr-only">{words.keepPage}</span>
          </Button>
        </header>
        {total === 0 && (
          <div className="mt-10 max-w-[44ch]">
            <p className={heading}>{words.nothingKept}</p>
            <p className="mt-3 text-body text-muted">{words.nothingKeptBody}</p>
          </div>
        )}
        {!!total && (
          <>
            <label className="mt-8 flex min-h-14 items-center gap-3 rounded-surface border border-strong bg-surface px-4 focus-within:outline-2 focus-within:outline-focus">
              <Icon name="search" className="shrink-0 text-muted" />
              <input
                type="search"
                value={typed}
                onChange={(e) => onTyped(e.target.value)}
                aria-label={words.searchMemory}
                placeholder={words.findKept}
                enterKeyHint="search"
                maxLength={200}
                className="min-w-0 flex-1 bg-transparent font-serif text-[1.125rem] text-strong outline-none placeholder:text-muted"
              />
            </label>
            {typed.trim() && (
              <Button variant="ghost" className="mt-2 max-w-full max-lg:min-h-11" onClick={() => onAsk(typed.trim())}>
                <Icon name="library" /> <span className="truncate">{words.askAbout(typed.trim())}</span>
              </Button>
            )}
            {found ?? (
              <>
                {marks.length > 0 && (
                  <section aria-label={words.fromYourMemory} className="mt-12">
                    <div className="grid gap-10 lg:grid-cols-3 lg:gap-8">
                      {marks.map((m, i) => (
                        <figure
                          key={m.id}
                          className={`relative flex min-w-0 flex-col gap-3 border-s-2 border-accent ps-4 ${i > 0 ? 'max-lg:hidden' : ''}`}
                        >
                          <blockquote className="line-clamp-6 font-serif text-[1.25rem] leading-[1.4] text-strong">
                            {m.quote}
                          </blockquote>
                          <figcaption className="text-meta text-muted">
                            <button
                              type="button"
                              onClick={() => onOpenKept(m.keptId)}
                              className="block max-w-full cursor-pointer truncate text-left outline-none after:absolute after:inset-0 after:rounded-chip hover:text-strong focus-visible:after:outline-2 focus-visible:after:outline-offset-4 focus-visible:after:outline-focus"
                            >
                              {m.title}
                            </button>
                          </figcaption>
                        </figure>
                      ))}
                    </div>
                    <Button variant="ghost" className="mt-6 -ms-3 max-lg:min-h-11" onClick={onGoBackOver}>
                      {words.goBackOver} <Icon name="chevron-right" />
                    </Button>
                  </section>
                )}
                {tops.length > 0 && (
                  <section className="mt-14">
                    <div className="flex items-center justify-between gap-4">
                      <h2 className={heading}>{words.shelves}</h2>
                      <Button variant="ghost" className="-me-3 max-lg:min-h-11" onClick={() => onShelf('')}>
                        {words.memoryAll} <Icon name="chevron-right" size="sm" />
                      </Button>
                    </div>
                    <ul className="mt-6 grid gap-8 lg:grid-cols-3">
                      {tops.map((c) => (
                        <Shelf key={c.path} category={c} onOpen={() => onShelf(c.path)} />
                      ))}
                    </ul>
                  </section>
                )}
                <nav aria-label={words.exploreWays} className="mt-14 flex flex-wrap gap-2 border-t border-soft pt-8">
                  {tops.length === 0 && (
                    <Button className="max-lg:min-h-11" onClick={() => onShelf('')}>
                      <Icon name="library" /> {words.memoryAll}
                    </Button>
                  )}
                  {unplaced && tops.length > 0 && (
                    <Button className="max-lg:min-h-11" onClick={() => onShelf('-')}>
                      <Icon name="inbox" /> {words.unplaced}
                    </Button>
                  )}
                  <Button className="max-lg:min-h-11" onClick={onRoutes}>
                    <Icon name="route" /> {words.routes}
                  </Button>
                  <Button className="max-lg:min-h-11" onClick={onGalaxy}>
                    <Icon name="orbit" /> {words.galaxy.title}
                  </Button>
                </nav>
              </>
            )}
          </>
        )}
      </div>
    </main>
  )
}

/** A category: its name and what came there last, with its picture. */
function Shelf({ category, onOpen }: { category: Category; onOpen: () => void }) {
  const [missing, setMissing] = useState(false)
  return (
    <li className="relative flex items-start gap-4">
      <div className="min-w-0 flex-1">
        <h3 className="font-serif text-[1.25rem] leading-[1.25] text-strong">
          <button
            type="button"
            onClick={onOpen}
            className="cursor-pointer text-left outline-none after:absolute after:-inset-3 after:rounded-card focus-visible:after:outline-2 focus-visible:after:outline-focus"
          >
            {category.path}
          </button>
        </h3>
        {category.last && <p className="mt-1 line-clamp-2 text-body text-muted">{category.last}</p>}
      </div>
      {category.picture && !missing && (
        <img
          src={category.picture}
          alt=""
          loading="lazy"
          decoding="async"
          onError={() => setMissing(true)}
          className="size-20 shrink-0 rounded-card bg-sunken object-cover"
        />
      )}
    </li>
  )
}
