import { useLayoutEffect, useRef, useState } from 'react'
import type { Words } from '../i18n/words'
import { Dialog } from '../reader/Dialog'
import { Button, Icon } from '../ui'
import { drawQuote, type From } from './out'

const name = 'quote.png'

function fileOf(picture: string): File {
  const bytes = Uint8Array.from(atob(picture.slice(picture.indexOf(',') + 1)), (c) => c.charCodeAt(0))
  return new File([bytes], name, { type: 'image/png' })
}

/** A highlight as a picture, to save or, where the device can, to share. */
export function QuotePicture({
  words,
  quote,
  from,
  onClose,
}: {
  words: Words
  quote: string
  from: From
  onClose: () => void
}) {
  const box = useRef<HTMLDivElement>(null)
  const [picture, setPicture] = useState('')
  // oxlint-disable-next-line react/set-state-in-effect -- the colours are those of the dialog, once it is there
  useLayoutEffect(() => setPicture(box.current ? drawQuote(quote, from, box.current) : ''), [quote, from])
  const shares =
    typeof navigator.canShare === 'function' &&
    navigator.canShare({ files: [new File([], name, { type: 'image/png' })] })
  return (
    <Dialog title={words.quotePicture} words={words} onClose={onClose}>
      <div ref={box}>
        {picture && (
          <img
            src={picture}
            alt={quote}
            className="mx-auto max-h-[60dvh] max-w-full rounded-card border border-default"
          />
        )}
      </div>
      <div className="flex justify-end gap-2">
        {shares && (
          <Button onClick={() => navigator.share({ files: [fileOf(picture)] }).catch(() => {})}>
            <Icon name="share-2" /> {words.outOf}
          </Button>
        )}
        <a href={picture} download={name} className="ui-btn ui-btn--primary ui-btn--md">
          <Icon name="download" /> {words.savePicture}
        </a>
      </div>
    </Dialog>
  )
}
