import { useState, type ComponentType } from 'react'
import type { Words } from '../i18n/words'
import { Dialog } from '../reader/Dialog'
import { Button, Icon } from '../ui'
import type HelpPanel from './HelpPanel'
import type { GuidePage } from './pages'

/** The question mark beside a title: opens the page of the guide about it, over the screen. topic is what the title
 * says. The guide is loaded when it is asked for. */
export function HelpLink({
  words,
  page,
  topic,
  className = '',
}: {
  words: Words
  page: GuidePage
  topic: string
  className?: string
}) {
  const [open, setOpen] = useState(false)
  const [Panel, setPanel] = useState<ComponentType<Parameters<typeof HelpPanel>[0]>>()
  const [failed, setFailed] = useState(false)
  const close = () => setOpen(false)
  async function show() {
    setFailed(false)
    setOpen(true)
    try {
      const { default: P } = await import('./HelpPanel')
      setPanel(() => P)
    } catch {
      setFailed(true) // no network, and never opened on this device
    }
  }
  return (
    <>
      <Button
        variant="ghost"
        size="sm"
        className={`ui-btn--icon shrink-0 text-muted max-lg:min-h-11 max-lg:min-w-11 ${className}`}
        aria-label={words.helpOn(topic)}
        title={words.helpOn(topic)}
        aria-haspopup="dialog"
        onClick={() => void show()}
      >
        <Icon name="circle-help" />
      </Button>
      {open && Panel && <Panel words={words} page={page} onClose={close} />}
      {open && failed && (
        <Dialog title={words.helpOn(topic)} words={words} onClose={close}>
          <p className="text-body text-default">{words.offline}</p>
        </Dialog>
      )}
    </>
  )
}
