import { useState } from 'react'
import { Refusal, type Kept } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { Dialog } from '../reader/Dialog'
import { AddressField, Button, CopyButton, Problem, Switch } from '../ui'
import { markdownOf } from './out'

/** The ways out of something kept: its highlights and notes as Markdown, and a page with them at an address to give. */
export function SharePage({
  words,
  kept,
  onShare,
  onClose,
}: {
  words: Words
  kept: Kept
  /** Shares its page, gives it another address or ends it; absent on the demo. */
  onShare?: (how: 'share' | 'renew' | 'stop') => Promise<unknown>
  onClose: () => void
}) {
  const [busy, setBusy] = useState(false)
  const [sure, setSure] = useState(false)
  const [problem, setProblem] = useState('')

  async function run(how: 'share' | 'renew' | 'stop') {
    setBusy(true)
    setProblem('')
    setSure(false)
    try {
      await onShare?.(how)
    } catch (err) {
      setProblem(err instanceof Refusal && err.message ? err.message : words.offline)
    } finally {
      setBusy(false)
    }
  }

  return (
    <Dialog
      title={words.outOf}
      words={words}
      onClose={onClose}
      help={<HelpLink words={words} page="memory" topic={words.outOf} />}
    >
      <div className="flex flex-wrap items-center gap-2">
        <CopyButton words={words} label={words.copyHighlights} text={() => markdownOf(kept)} />
      </div>
      {onShare && (
        <Switch
          checked={!!kept.page}
          disabled={busy}
          label={words.sharePageOn}
          description={words.sharePageLine}
          onChange={(on) => void run(on ? 'share' : 'stop')}
        />
      )}
      {onShare && kept.page && (
        <>
          <AddressField words={words} label={words.pageAddress} url={kept.page.url} />
          <Button
            variant={sure ? 'danger' : 'ghost'}
            className={sure ? 'self-start' : '-ml-3 self-start'}
            disabled={busy}
            onClick={() => (sure ? void run('renew') : setSure(true))}
          >
            {sure ? words.feedRenewSure : words.feedRenew}
          </Button>
        </>
      )}
      <Problem>{problem}</Problem>
    </Dialog>
  )
}
