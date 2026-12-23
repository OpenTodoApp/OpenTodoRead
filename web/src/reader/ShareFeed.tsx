import { useEffect, useState } from 'react'
import { api, Refusal, type LabelFeed } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { Button, copyText, Icon, Problem, SegmentedControl, Switch } from '../ui'
import { Dialog } from './Dialog'

/** Shares a collection as a feed: one switch and, while it is on, the address, what each article has in it, and a new address
 * that ends the old one. */
export function ShareFeed({
  words,
  label,
  onClose,
  onChanged,
}: {
  words: Words
  label: string
  onClose: () => void
  /** The collection is shared now, or no longer. */
  onChanged: () => void
}) {
  // undefined until the server says; null when the collection is not shared.
  const [feed, setFeed] = useState<LabelFeed | null>()
  const [busy, setBusy] = useState(false)
  const [sure, setSure] = useState(false)
  const [copied, setCopied] = useState<boolean>()
  const [problem, setProblem] = useState('')

  useEffect(() => {
    api.labelFeed(label).then(
      (r) => setFeed(r.feed),
      () => setProblem(words.offline),
    )
  }, [label, words])

  async function run(work: () => Promise<LabelFeed | null>) {
    setBusy(true)
    setProblem('')
    setCopied(undefined)
    setSure(false)
    try {
      setFeed(await work())
      onChanged()
    } catch (err) {
      setProblem(err instanceof Refusal && err.message ? err.message : words.offline)
    } finally {
      setBusy(false)
    }
  }

  return (
    <Dialog
      title={words.shareFeedOf(label)}
      words={words}
      onClose={onClose}
      help={<HelpLink words={words} page="collections" topic={words.shareFeed} />}
    >
      <Switch
        checked={!!feed}
        disabled={busy || feed === undefined}
        label={words.shareFeedOn}
        description={words.shareFeedLine}
        onChange={(on) =>
          void run(async () => (on ? (await api.shareLabel(label)).feed : (await api.unshareLabel(label), null)))
        }
      />
      {feed && (
        <>
          <div className="flex items-center gap-2 max-sm:flex-col max-sm:items-stretch">
            <input
              readOnly
              value={feed.url}
              aria-label={words.feedAddress}
              className="ui-input min-w-0 flex-1 text-ellipsis font-mono text-meta max-sm:flex-none"
              onFocus={(e) => e.target.select()}
            />
            <Button variant="primary" onClick={() => void copyText(feed.url).then(setCopied)}>
              <Icon name={copied ? 'check' : 'copy'} />
              {/* Both labels hold their place, so that nothing moves when one takes the other's. */}
              <span className="grid text-left *:col-start-1 *:row-start-1">
                <span className={copied ? 'invisible' : ''}>{words.copy}</span>
                <span aria-hidden className={copied ? '' : 'invisible'}>
                  {words.copied}
                </span>
              </span>
            </Button>
            <span role="status" className="sr-only">
              {copied && words.copied}
            </span>
          </div>
          <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
            <span className="text-body text-default">{words.feedHas}</span>
            <SegmentedControl
              label={words.feedHas}
              className="max-sm:w-full"
              value={feed.whole ? 'whole' : 'excerpt'}
              options={[
                { id: 'excerpt', label: words.feedExcerpt },
                { id: 'whole', label: words.feedWhole },
              ]}
              onChange={(id) => void run(async () => (await api.shareLabel(label, id === 'whole')).feed)}
            />
            {feed.whole && <p className="w-full text-meta text-muted">{words.feedWholeLine}</p>}
          </div>
          <Button
            variant={sure ? 'danger' : 'ghost'}
            className={sure ? 'self-start' : '-ml-3 self-start'}
            disabled={busy}
            onClick={() => (sure ? void run(async () => (await api.renewLabelFeed(label)).feed) : setSure(true))}
          >
            {sure ? words.feedRenewSure : words.feedRenew}
          </Button>
        </>
      )}
      <Problem>{problem || (copied === false && words.copyFailed)}</Problem>
    </Dialog>
  )
}
