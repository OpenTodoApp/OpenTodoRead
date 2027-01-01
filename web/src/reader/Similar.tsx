import type { Item } from '../api'
import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'
import { ItemRow, type Decide } from './ItemRow'

/** Other articles close to this one, after its end, for who asks: a band across the page on another ground, in the type of the app
 * and not of the article, so that nobody reads it as part of the text. */
export function Similar({
  words,
  lang,
  items,
  decide,
  onOpen,
  onGalaxy,
  inset = false,
}: {
  words: Words
  lang: string
  items: Item[]
  decide?: (it: Item) => Decide
  onOpen: (it: Item) => void
  /** Goes to the article on the map, among those close to it. */
  onGalaxy?: () => void
  /** In a page of the article, and not across it. */
  inset?: boolean
}) {
  return (
    <aside
      aria-labelledby="similar"
      className={
        inset
          ? 'mt-10 rounded-card bg-sunken p-4'
          : 'mt-auto border-t border-default bg-sunken pt-6 pb-10 max-lg:pb-[calc(8rem+var(--player-room,0px)+env(safe-area-inset-bottom))]'
      }
    >
      <div className={inset ? '' : 'mx-auto max-w-[var(--read-width,38rem)] px-5 lg:px-8'}>
        <details className="group/similar">
          <summary className="flex min-h-11 cursor-pointer list-none items-center gap-1 text-body font-semibold text-strong [&::-webkit-details-marker]:hidden">
            <h2 id="similar">{words.similar}</h2>
            <Icon name="chevron-right" size="sm" className="text-muted group-open/similar:rotate-90" />
          </summary>
          <ul className="-mx-3 mt-1">
            {items.map((it) => (
              <ItemRow key={it.id} item={it} words={words} lang={lang} decide={decide?.(it)} onOpen={onOpen} />
            ))}
          </ul>
          {onGalaxy && (
            <Button className="mt-3 max-lg:min-h-11" onClick={onGalaxy}>
              <Icon name="orbit" />
              {words.galaxy.see}
            </Button>
          )}
        </details>
      </div>
    </aside>
  )
}
