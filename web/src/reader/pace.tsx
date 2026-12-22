import { useState } from 'react'
import type { Words } from '../i18n/words'
import { Button } from '../ui'

/** How many articles are in view at a time in the list to read (the maintainer chose "five at a time"). */
export const pace = 5

const enoughKey = 'otr.enough'

/** The person's own day, as the key that "enough for today" holds. */
function dayKey(): string {
  return new Date().toLocaleDateString('en-CA')
}

/** Whether the person said "enough for today", kept on the device until the day ends. */
export function useEnough(): [boolean, (yes: boolean) => void] {
  const [enough, setEnough] = useState(() => localStorage.getItem(enoughKey) === dayKey())
  function stop(yes: boolean) {
    if (yes) localStorage.setItem(enoughKey, dayKey())
    else localStorage.removeItem(enoughKey)
    setEnough(yes)
  }
  return [enough, stop]
}

/** The end of five: done, or keep going? The rest stays where it is; with no rest there is nothing to keep going with,
 * and it says so. With enough, the person already stopped today. */
export function Pause({
  words,
  rest,
  enough,
  onGo,
  onStop,
}: {
  words: Words
  rest: number
  enough?: boolean
  onGo: () => void
  onStop: () => void
}) {
  if (rest === 0 && !enough)
    return (
      <section aria-label={words.nothingLeft} className="mx-2 my-8 flex flex-col items-center gap-3 px-4 text-center">
        <p className="text-h3 text-strong">{words.nothingLeft}</p>
        <p className="text-meta text-muted">{words.nothingLeftBody}</p>
      </section>
    )
  return (
    <section aria-label={words.doneOrMore} className="mx-2 my-8 flex flex-col items-center gap-3 px-4 text-center">
      <p className="text-h3 text-strong">{enough ? words.enoughToday : words.doneOrMore}</p>
      <p className="text-meta text-muted">{words.restStays(rest)}</p>
      <div className="flex gap-2">
        {!enough && <Button onClick={onStop}>{words.enough}</Button>}
        <Button variant="primary" onClick={onGo}>
          {enough ? words.keepGoing : words.nextFive}
        </Button>
      </div>
    </section>
  )
}
