import { useId } from 'react'
import type { Words } from '../i18n/words'
import { Problem } from '../ui'
import { problemOf } from './WebEngine'

/** Whether a watcher looks on the whole web too, in its dialog. */
export function WebField({
  words,
  checked,
  problem,
  onChange,
}: {
  words: Words
  checked: boolean
  /** The code of why it could not look there last time. */
  problem?: string
  onChange: (on: boolean) => void
}) {
  const id = useId()
  return (
    <div className="flex flex-col gap-1.5">
      <label className="flex min-h-6 max-lg:min-h-11 cursor-pointer items-center gap-2.5 text-body text-default">
        <input
          type="checkbox"
          checked={checked}
          onChange={(e) => onChange(e.target.checked)}
          aria-describedby={id}
          className="size-4 shrink-0 accent-[var(--ot-accent)]"
        />
        {words.watcherWeb}
      </label>
      <p id={id} className="text-meta text-muted max-lg:-mt-2.5">
        {words.watcherWebHint}
      </p>
      {checked && problem && <Problem>{problemOf(words, problem)}</Problem>}
    </div>
  )
}
