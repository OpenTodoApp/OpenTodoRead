import type { Item } from '../api'
import type { Words } from '../i18n/words'

/** Other articles close to this one, after its end: a band across the page on another ground, in the type of the app
 * and not of the article, so that nobody reads it as part of the text. */
export function Similar({ words, items, onOpen }: { words: Words; items: Item[]; onOpen: (it: Item) => void }) {
  return (
    <aside
      aria-labelledby="similar"
      className="mt-auto border-t border-default bg-sunken pt-6 pb-10 max-lg:pb-[calc(8rem+env(safe-area-inset-bottom))]"
    >
      <div className="mx-auto max-w-[38rem] px-5 lg:px-8">
        <h2 id="similar" className="text-body font-semibold text-strong">
          {words.similar}
        </h2>
        <ul className="mt-3 overflow-hidden rounded-card border border-default bg-surface">
          {items.map((it) => (
            <li key={it.id} className="border-t border-soft first:border-t-0">
              <button
                type="button"
                onClick={() => onOpen(it)}
                className="flex w-full cursor-pointer flex-col gap-0.5 px-4 py-3 text-left hover:bg-hover"
              >
                <span className={`text-body font-medium ${it.read ? 'text-muted' : 'text-strong'}`}>{it.title}</span>
                <span className="text-meta text-muted">{it.source}</span>
              </button>
            </li>
          ))}
        </ul>
      </div>
    </aside>
  )
}
