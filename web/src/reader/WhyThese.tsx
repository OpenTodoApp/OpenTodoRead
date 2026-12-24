import type { ComponentProps } from 'react'
import { HelpLink } from '../help/HelpLink'
import { Day } from './Day'
import { Dialog } from './Dialog'

/** Why these are the ones of today, for who asks. Choosing something there closes it. */
export function WhyThese({ onClose, onOpen, onHow, ...day }: ComponentProps<typeof Day> & { onClose: () => void }) {
  return (
    <Dialog
      title={day.words.whyThese}
      words={day.words}
      onClose={onClose}
      help={<HelpLink words={day.words} page="five" topic={day.words.whyThese} />}
    >
      <Day
        {...day}
        onOpen={(it) => {
          onClose()
          onOpen(it)
        }}
        onHow={() => {
          onClose()
          onHow()
        }}
      />
    </Dialog>
  )
}
