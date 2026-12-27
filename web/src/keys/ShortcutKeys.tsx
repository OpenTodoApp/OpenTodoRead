import { Fragment } from 'react'
import type { Words } from '../i18n/words'
import { Kbd } from '../ui'
import { MOD } from './shortcuts'

/** The keys of a shortcut as keycaps: "j or ↓", "g then t". */
export function ShortcutKeys({ keys, words }: { keys: readonly string[]; words: Words }) {
  return (
    <span className="inline-flex shrink-0 items-center gap-1.5 text-hint text-muted">
      {keys.map((way, i) => (
        <Fragment key={way}>
          {i > 0 && <span>{words.keyOr}</span>}
          {way.split(' ').map((k, j) => (
            <Fragment key={k}>
              {j > 0 && <span>{words.keyThen}</span>}
              <Kbd>{k === 'Enter' ? words.keyEnter : k.replace('Mod+', MOD.label === '⌘' ? '⌘' : `${MOD.label}+`)}</Kbd>
            </Fragment>
          ))}
        </Fragment>
      ))}
    </span>
  )
}
