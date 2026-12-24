import { useState } from 'react'
import type { Words } from '../i18n/words'
import { Button } from './Button'
import { copyText } from './copy'
import { Icon } from './Icon'
import { Problem } from './Problem'

/** A button that copies something and says so in its own place: both labels are there, so that nothing moves. */
export function CopyButton({
  words,
  label,
  text,
  primary = false,
}: {
  words: Words
  label: string
  text: () => string
  primary?: boolean
}) {
  const [copied, setCopied] = useState<boolean>()
  return (
    <>
      <Button variant={primary ? 'primary' : undefined} onClick={() => void copyText(text()).then(setCopied)}>
        <Icon name={copied ? 'check' : 'copy'} />
        <span className="grid text-left *:col-start-1 *:row-start-1">
          <span className={copied ? 'invisible' : ''}>{label}</span>
          <span aria-hidden className={copied ? '' : 'invisible'}>
            {words.copied}
          </span>
        </span>
      </Button>
      <span role="status" className="sr-only">
        {copied && words.copied}
      </span>
      <Problem>{copied === false && words.copyFailed}</Problem>
    </>
  )
}

/** An address to give to someone, with the button that copies it. */
export function AddressField({ words, label, url }: { words: Words; label: string; url: string }) {
  return (
    <div className="flex flex-wrap items-center gap-2 max-sm:flex-col max-sm:items-stretch">
      <input
        readOnly
        value={url}
        aria-label={label}
        className="ui-input min-w-0 flex-1 text-ellipsis font-mono text-meta max-sm:flex-none"
        onFocus={(e) => e.target.select()}
      />
      <CopyButton key={url} words={words} label={words.copy} text={() => url} primary />
    </div>
  )
}
