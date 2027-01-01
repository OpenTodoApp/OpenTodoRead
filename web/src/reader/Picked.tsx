import type { ReactNode } from 'react'
import type { Item } from '../api'
import type { Words } from '../i18n/words'
import { LibraryRow } from '../library/LibraryRow'
import type { Decide } from './ItemRow'

/** A few chosen articles as a page that ends, under its title: one large, the others small, then the end with what comes
 * next. What was read goes under the end. Today and every front page are made of it. */
export function Picked({
  words,
  lang,
  now,
  large,
  others,
  othersLabel,
  done,
  over,
  piece,
  decide,
  onOpen,
  next,
  why,
  children,
}: {
  words: Words
  lang: string
  now?: number
  large?: Item
  others: Item[]
  othersLabel: string
  done: Item[]
  /** Nothing waits: what comes next is at the top. */
  over: boolean
  piece: (item: Item, large?: boolean) => ReactNode
  decide: (item: Item) => Decide
  onOpen: (item: Item) => void
  /** What can be done from here. */
  next: ReactNode
  /** The way to why these were chosen, beside those read. */
  why?: ReactNode
  /** What goes on after the articles, before the end. */
  children?: ReactNode
}) {
  return (
    <>
      {large && <ul className="mt-8 lg:mt-10">{piece(large, true)}</ul>}
      {over && <div className="mt-6">{next}</div>}
      {others.length > 0 && (
        <ul aria-label={othersLabel} className="mt-12 grid gap-x-12 gap-y-8 border-t border-soft pt-10 lg:grid-cols-2">
          {others.map((it) => piece(it))}
        </ul>
      )}
      {children}
      {!over && (
        <footer className="mt-16 flex flex-col items-start gap-5 border-t border-soft pt-14 pb-6">
          <h2 className="font-serif text-[1.75rem] leading-tight text-strong lg:text-[2rem]">{words.thatsAll}</h2>
          {next}
        </footer>
      )}
      {/* What was read is under the end, in the library's rows, with the way to why it was chosen. */}
      {done.length > 0 && (
        <section className="mt-14">
          <div className="-me-3 flex min-h-9 items-center justify-between gap-3">
            <h2 className="text-meta font-semibold text-muted">{words.readToday}</h2>
            {why}
          </div>
          <ul aria-label={words.readToday} className="mt-1">
            {done.map((it) => (
              <LibraryRow
                key={it.id}
                item={it}
                words={words}
                lang={lang}
                now={now}
                dated={false}
                selected={decide(it).selected}
                decide={decide(it)}
                onOpen={onOpen}
              />
            ))}
          </ul>
        </section>
      )}
    </>
  )
}
