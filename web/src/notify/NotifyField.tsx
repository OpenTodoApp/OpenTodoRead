import { useId, useState } from 'react'
import type { Words } from '../i18n/words'
import { Problem } from '../ui'
import { asksFrom } from './app'
import { useDevices, whyNot } from './device'

/** Whether a watcher notifies, in its dialog. Ticking it allows this device too, when it can be and is not yet: the
 * browser asks only on a click. */
export function NotifyField({
  words,
  checked,
  onChange,
}: {
  words: Words
  checked: boolean
  onChange: (on: boolean) => void
}) {
  const id = useId()
  const { here, hurdle, allow } = useDevices()
  const [problem, setProblem] = useState('')

  function tick(on: boolean) {
    onChange(on)
    setProblem('')
    if (on && !here && !hurdle) allow().catch((e) => setProblem(whyNot(e, words)))
  }

  return (
    <div className="flex flex-col gap-1.5">
      <label className="flex min-h-6 max-lg:min-h-11 cursor-pointer items-center gap-2.5 text-body text-default">
        <input
          type="checkbox"
          checked={checked}
          onChange={(e) => tick(e.target.checked)}
          aria-describedby={id}
          className="size-4 shrink-0 accent-[var(--ot-accent)]"
        />
        {words.watcherNotify}
      </label>
      <p id={id} className="text-meta text-muted max-lg:-mt-2.5">
        {checked && hurdle ? words.notifyHurdle(hurdle) : words.notifyWay(asksFrom())}
      </p>
      <Problem>{problem}</Problem>
    </div>
  )
}
