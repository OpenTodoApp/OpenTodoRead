import { useState } from 'react'
import type { Source, SourcesChange } from '../api'
import type { Words } from '../i18n/words'
import { Button, Switch } from '../ui'

/** How many of the newest articles are kept of a source without its whole archive (the server's KeepItems). */
const keep = 500

/** Whether the whole archive of a source is wanted, and how far it is. Turning it off says first what would go. */
export function Archive({
  words,
  source: s,
  busy,
  onChange,
}: {
  words: Words
  source: Source
  busy: boolean
  onChange: (what: SourcesChange, note: string) => void
}) {
  const [sure, setSure] = useState(false)
  const a = s.archive
  const less = () => {
    setSure(false)
    onChange({ archive: false }, words.archiveNoMore(s.name))
  }
  const more = () => onChange({ archive: true }, words.archiveNow(s.name))
  const since = a?.oldest
    ? new Date(a.oldest).toLocaleDateString(document.documentElement.lang || 'en', { month: 'long', year: 'numeric' })
    : ''
  return (
    <div className="flex flex-col gap-1.5 px-3 py-3">
      <div className="flex items-center justify-between gap-3">
        <label htmlFor="card-archive" className="flex-1 cursor-pointer text-meta font-medium text-strong">
          {words.wholeArchive}
        </label>
        <Switch
          id="card-archive"
          checked={!!a}
          disabled={busy}
          onChange={(on) => (on ? more() : a && a.articles > keep ? setSure(true) : less())}
          label={words.wholeArchive}
          hideLabel
        />
      </div>
      <p className="text-hint text-muted">
        {!a
          ? words.archiveOff
          : sure
            ? words.archiveSure
            : `${words.archiveHas(a.articles, since)} ${
                a.state === 'reading'
                  ? words.archiveReading(a.left ?? 0)
                  : a.state === 'stopped'
                    ? words.archiveStopped(a.error ?? '')
                    : words.archiveEnd[a.state]
              }`}
      </p>
      {a && sure && (
        <div className="-ms-2.5 flex flex-wrap gap-2">
          <Button size="sm" variant="danger" disabled={busy} onClick={less}>
            {words.archiveLess}
          </Button>
          <Button size="sm" variant="ghost" onClick={() => setSure(false)}>
            {words.cancel}
          </Button>
        </div>
      )}
      {a?.state === 'stopped' && !sure && (
        <Button size="sm" className="self-start" disabled={busy} onClick={more}>
          {words.archiveAgain}
        </Button>
      )}
    </div>
  )
}
