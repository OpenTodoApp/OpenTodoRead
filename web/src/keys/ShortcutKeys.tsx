import { Fragment } from 'react'
import type { Words } from '../i18n/words'
import { Kbd } from '../ui'
import { MOD } from './shortcuts'

/** A key as its cap says it. */
export const cap = (key: string, words: Words) =>
  key
    .replace('Mod+', MOD.label === '⌘' ? '⌘' : `${MOD.label}+`)
    .replace(/Enter$/, words.keyEnter)
    .replace(/Space$/, words.keySpace)

/** The keys of a shortcut as keycaps: "j or ↓", "g then t". */
export function ShortcutKeys({ keys, words }: { keys: readonly string[]; words: Words }) {
  return (
    <span className="inline-flex shrink-0 items-center gap-1.5 text-hint text-muted">
      {keys.length === 0 && <span>{words.keyNone}</span>}
      {keys.map((way, i) => (
        <Fragment key={way}>
          {i > 0 && <span>{words.keyOr}</span>}
          {way.split(' ').map((k, j) => (
            <Fragment key={k}>
              {j > 0 && <span>{words.keyThen}</span>}
              <Kbd>{cap(k, words)}</Kbd>
            </Fragment>
          ))}
        </Fragment>
      ))}
    </span>
  )
}
