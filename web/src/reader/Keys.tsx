import type { Words } from '../i18n/words'
import type { ShortcutId } from '../keys/shortcuts'
import { cap } from '../keys/ShortcutKeys'
import { useShortcuts } from '../keys/useKeys'
import { Kbd } from '../ui'

/** The keys to begin with; ? has them all. */
const first: ShortcutId[] = ['next', 'previous', 'open', 'later', 'skip', 'search', 'sidebar', 'columns', 'help']

/** The keys that move and decide, in the article's column while no article is open. */
export function Keys({ words }: { words: Words }) {
  const shortcuts = useShortcuts()
  return (
    <div className="flex h-full items-center justify-center p-10">
      <dl className="grid grid-cols-[auto_1fr] items-center gap-x-4 gap-y-2.5 text-meta text-muted">
        {shortcuts
          .filter((s) => first.includes(s.id) && s.keys.length > 0)
          .sort((a, b) => first.indexOf(a.id) - first.indexOf(b.id))
          .map((s) => (
            <div key={s.id} className="contents">
              <dt className="flex justify-end">
                <Kbd>{cap(s.keys[0], words)}</Kbd>
              </dt>
              <dd>{words.shortcuts[s.id]}</dd>
            </div>
          ))}
      </dl>
    </div>
  )
}
