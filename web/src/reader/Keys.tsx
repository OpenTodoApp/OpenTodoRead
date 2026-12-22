import type { Words } from '../i18n/words'
import { Kbd } from '../ui'

/** The keys that move and decide, in the article's column while no article is open. */
export function Keys({ words }: { words: Words }) {
  return (
    <div className="flex h-full items-center justify-center p-10">
      <dl className="grid grid-cols-[auto_1fr] items-center gap-x-4 gap-y-2.5 text-meta text-muted">
        {words.keys.map(([keys, what]) => (
          <div key={keys} className="contents">
            <dt className="flex justify-end gap-1">
              {keys.split(' ').map((k) => (
                <Kbd key={k}>{k}</Kbd>
              ))}
            </dt>
            <dd>{what}</dd>
          </div>
        ))}
      </dl>
    </div>
  )
}
