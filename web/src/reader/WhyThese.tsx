import type { ComponentProps } from 'react'
import { HelpLink } from '../help/HelpLink'
import { Day } from './Day'
import { Dialog } from './Dialog'

/** Why these are the ones of today, for who asks: from how many they come and what counted, who is next, and where the
 * others are. Choosing something there closes it. */
export function WhyThese({ onClose, ...day }: ComponentProps<typeof Day> & { onClose: () => void }) {
  const after =
    <A extends unknown[]>(run: (...a: A) => void) =>
    (...a: A) => {
      onClose()
      run(...a)
    }
  return (
    <Dialog
      title={day.words.whyThese}
      words={day.words}
      onClose={onClose}
      help={<HelpLink words={day.words} page="five" topic={day.words.whyThese} />}
    >
      <Day {...day} onOpen={after(day.onOpen)} onHow={after(day.onHow)} onPlace={after(day.onPlace)} />
    </Dialog>
  )
}
