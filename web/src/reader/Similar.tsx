import type { Item } from '../api'
import type { Words } from '../i18n/words'
import { ItemRow } from './ItemRow'

/** Other articles close to this one, after its end: a band across the page on another ground, in the type of the app
 * and not of the article, so that nobody reads it as part of the text. */
export function Similar({
  words,
  lang,
  items,
  onOpen,
}: {
  words: Words
  lang: string
  items: Item[]
  onOpen: (it: Item) => void
}) {
  return (
    <aside
      aria-labelledby="similar"
      className="mt-auto border-t border-default bg-sunken pt-6 pb-10 max-lg:pb-[calc(8rem+var(--player-room,0px)+env(safe-area-inset-bottom))]"
    >
      <div className="mx-auto max-w-[var(--read-width,38rem)] px-5 lg:px-8">
        <h2 id="similar" className="text-body font-semibold text-strong">
          {words.similar}
        </h2>
        <ul className="-mx-3 mt-1">
          {items.map((it) => (
            <ItemRow key={it.id} item={it} words={words} lang={lang} onOpen={onOpen} />
          ))}
        </ul>
      </div>
    </aside>
  )
}
