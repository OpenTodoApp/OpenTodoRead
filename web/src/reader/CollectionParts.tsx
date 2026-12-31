import { useState } from 'react'
import type { Kept } from '../api'
import type { Words } from '../i18n/words'
import { KeptLine } from '../library/LibraryRow'
import { Button, hueOf, Icon } from '../ui'
import { below, levels } from './collections'

const FEW = 3

const link =
  'flex min-h-9 max-w-full cursor-pointer items-center gap-2 rounded-control text-start text-body text-default hover:text-strong hover:underline pointer-coarse:min-h-11'

/** A collection by its name, in a line of them. */
export function CollectionLink({ name, hue, onOpen }: { name: string; hue: string; onOpen: () => void }) {
  return (
    <li className="min-w-0 max-lg:shrink-0">
      <button type="button" onClick={onOpen} className={link}>
        <span aria-hidden data-hue={hueOf(hue)} className="size-2 shrink-0 rounded-full bg-hue-solid" />
        <span className="truncate">{name}</span>
      </button>
    </li>
  )
}

/** Under the title of a collection: the way up, and the collections in it. */
export function CollectionPlaces({
  words,
  collections,
  at,
  onCollection,
}: {
  words: Words
  collections: string[]
  at: string
  onCollection: (name: string) => void
}) {
  const up = collections.filter((c) => at.startsWith(`${c}/`)).at(-1)
  const inside = below(collections, at)
  if (!up && inside.length === 0) return null
  return (
    <ul
      aria-label={words.labels}
      className="flex flex-wrap gap-x-5 max-lg:flex-nowrap max-lg:overflow-x-auto max-lg:[scrollbar-width:none]"
    >
      {up && (
        <li className="shrink-0">
          <button type="button" aria-label={words.above(levels(up))} onClick={() => onCollection(up)} className={link}>
            <Icon name="arrow-left" size="xs" className="text-muted" />
            {levels(up)}
          </button>
        </li>
      )}
      {inside.map((c) => (
        <CollectionLink key={c} name={levels(c.slice(at.length + 1))} hue={c} onOpen={() => onCollection(c)} />
      ))}
    </ul>
  )
}

/** What a collection holds that is no article of a source, web pages and books, before its articles, of which there can be
 * hundreds: the last few, until the rest is asked for. */
export function PagesIn({
  words,
  lang,
  demo,
  collection,
  pages,
  onOpen,
  onChanged,
  onMore,
}: {
  words: Words
  lang: string
  demo?: boolean
  collection: string
  pages: Kept[]
  onOpen: (id: number) => void
  onChanged: () => void
  onMore?: () => void
}) {
  const [all, setAll] = useState(false)
  if (pages.length === 0) return null
  const few = all ? pages : pages.slice(0, FEW)
  return (
    <>
      <li className="list-day col-span-full">
        <h2>{words.pagesHere}</h2>
      </li>
      {/* As far in as the rows of articles. */}
      <li className="col-span-full px-3">
        <ul>
          {few.map((k) => (
            <KeptLine
              key={`kept-${k.id}`}
              kept={k}
              words={words}
              lang={lang}
              demo={demo}
              within={collection}
              marked
              onOpen={onOpen}
              onChanged={onChanged}
            />
          ))}
        </ul>
      </li>
      {(few.length < pages.length || onMore) && (
        <li className="col-span-full px-2 pt-2">
          <Button variant="ghost" size="sm" onClick={() => (few.length < pages.length ? setAll(true) : onMore?.())}>
            {words.more}
          </Button>
        </li>
      )}
    </>
  )
}
