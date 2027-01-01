import { MenuButton } from '../reader/MenuButton'
import { useCallback, useEffect, useState } from 'react'
import { api, type Care as CareGroup, type CareSummary, type Fetching, type Mail, type Source } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { Button, Icon, Problem } from '../ui'
import { AddSource } from './AddSource'
import { Care } from './Care'

/** The sources, a page of their own beside the reader: the whole, the care groups, the list, the card of one. How
 * often they are fetched and OPML stay in Settings › Sources. */
export function SourcesPage({
  words,
  group,
  demo,
  onMenu,
  onOpenSource,
  onSettings,
  onChanged,
  onSubject,
}: {
  words: Words
  /** The care group to show first. */
  group?: CareGroup
  demo: boolean
  onMenu: () => void
  /** Opens the reader on one source's articles. */
  onOpenSource: (id: string) => void
  onSettings: () => void
  /** Sources were added, moved or unfollowed: the sidebar loads them again. */
  onChanged: () => void
  /** Searches the web for sites about a subject; absent on the demo. */
  onSubject?: (about: string) => void
}) {
  const [sources, setSources] = useState<Source[] | null>(null)
  const [care, setCare] = useState<CareSummary | null>(null)
  const [fetching, setFetching] = useState<Fetching | null>(null)
  const [adding, setAdding] = useState<false | 'site' | 'mail' | { address: string; watching: boolean }>(false)
  const [mail, setMail] = useState<Mail | null>(null)
  const [note, setNote] = useState('')
  const [problem, setProblem] = useState('')
  const fail = useCallback(
    (e: unknown) => setProblem(e instanceof Error && e.message ? e.message : words.offline),
    [words],
  )
  const changed = useCallback((r: { sources: Source[]; care?: CareSummary }) => {
    setSources(r.sources)
    if (r.care) setCare(r.care)
  }, [])
  const load = useCallback(() => {
    api.sources().then(changed, fail)
    api.fetching().then(setFetching, fail)
    // The mailbox is a help here (new newsletters to choose): when it cannot be read, the page says nothing of it.
    api.mail().then(setMail, () => setMail(null))
  }, [changed, fail])
  const fresh = mail?.connected ? mail.senders.filter((s) => !s.following && !s.dismissed).length : 0
  // oxlint-disable-next-line react/set-state-in-effect
  useEffect(load, [load])
  // An archive being read grows by itself: the page follows it.
  const reading = !!sources?.some((s) => s.archive?.state === 'reading')
  useEffect(() => {
    if (!reading) return
    const timer = setInterval(() => document.hidden || void api.sources().then(changed, () => {}), 10_000)
    return () => clearInterval(timer)
  }, [reading, changed])

  return (
    <main aria-label={words.sources} className="min-w-0 flex-1 overflow-y-auto lg:min-h-0">
      <div className="page flex flex-col gap-5 pb-16">
        <header className="flex items-center gap-1">
          <h1 className="page-title">{words.sources}</h1>
          <HelpLink words={words} page="sources" topic={words.sources} className="me-auto" />
          <Button
            variant="ghost"
            className="max-lg:size-11 max-lg:px-0"
            aria-label={words.fetchingAndOpml}
            onClick={onSettings}
          >
            <Icon name="settings" />
            <span className="max-lg:hidden">{words.fetchingAndOpml}</span>
          </Button>
          {!!sources?.length && (
            <Button
              variant="primary"
              className="ms-2 max-lg:ms-0 max-lg:size-11 max-lg:bg-transparent max-lg:px-0 max-lg:text-default max-lg:shadow-none"
              onClick={() => setAdding('site')}
            >
              <Icon name="plus" />
              <span className="max-lg:sr-only">{words.addSource}</span>
            </Button>
          )}
          <MenuButton words={words} onMenu={onMenu} />
        </header>
        <Problem>{problem}</Problem>
        {note && (
          <p role="status" className="rounded-card bg-success-soft px-4 py-2.5 text-meta text-on-success-soft">
            {note}
          </p>
        )}
        {fresh > 0 && (
          <div className="flex flex-wrap items-center gap-3 rounded-card border border-default bg-surface px-4 py-3">
            <Icon name="mail" size="sm" className="text-accent" />
            <span className="min-w-0 flex-1 text-body text-strong">{words.mailNew(fresh)}</span>
            <Button size="sm" onClick={() => setAdding('mail')}>
              {words.mailChoose}
            </Button>
          </div>
        )}
        {sources?.length === 0 && (
          <div className="flex flex-col items-start gap-3 py-6">
            <p className="text-body text-muted">{words.noSourcesBody}</p>
            <div className="flex flex-wrap gap-2">
              <Button variant="primary" onClick={() => setAdding('site')}>
                <Icon name="plus" />
                {words.addSource}
              </Button>
              <Button onClick={onSettings}>{words.importFile}</Button>
            </div>
          </div>
        )}
        {sources && sources.length > 0 && care && (
          <Care
            words={words}
            shows={group}
            demo={demo}
            sources={sources}
            care={care}
            fetching={fetching}
            onChanged={(r) => {
              if (r) changed(r)
              else load()
              onChanged()
            }}
            onNote={setNote}
            onFail={fail}
            onChoosePart={(s) => setAdding({ address: s.url, watching: !!s.watch })}
            onOpenSource={onOpenSource}
          />
        )}
      </div>
      {adding && (
        <AddSource
          words={words}
          demo={demo}
          tab={adding === 'mail' ? 'mail' : 'site'}
          again={typeof adding === 'object'}
          address={typeof adding === 'object' ? adding.address : undefined}
          watching={typeof adding === 'object' && adding.watching}
          folders={[...new Set((sources ?? []).map((s) => s.folder))].filter(Boolean)}
          onSubject={onSubject}
          onClose={() => setAdding(false)}
          onAdded={(s) => {
            setAdding(false)
            setNote(words.nowFollowing(s.name))
            load()
            onChanged()
          }}
          onManyFollowed={(n) => {
            setAdding(false)
            setNote(words.imported(n))
            load()
            onChanged()
          }}
          onMailFollowed={(n) => {
            setAdding(false)
            if (n > 0) setNote(words.mailFollowed(n))
            load()
            onChanged()
          }}
        />
      )}
    </main>
  )
}
