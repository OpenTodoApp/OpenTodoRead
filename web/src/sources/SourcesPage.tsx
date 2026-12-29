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
}) {
  const [sources, setSources] = useState<Source[] | null>(null)
  const [care, setCare] = useState<CareSummary | null>(null)
  const [fetching, setFetching] = useState<Fetching | null>(null)
  const [adding, setAdding] = useState<false | 'site' | 'mail' | { address: string }>(false)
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

  return (
    <main aria-label={words.sources} className="min-w-0 flex-1 overflow-y-auto lg:min-h-0">
      <div className="mx-auto flex max-w-[84rem] flex-col gap-5 px-4 pt-4 pb-16 max-lg:px-5 max-lg:pt-[env(safe-area-inset-top)] lg:px-8 lg:pt-6">
        {/* On a phone: the bar with the menu, the settings and the help, then the title large (phone-look). */}
        <header className="flex items-center gap-2 max-lg:-mb-2 max-lg:flex-wrap max-lg:gap-x-1 max-lg:gap-y-0">
          <Button
            variant="ghost"
            className="ui-btn--icon -ml-2 size-11 lg:hidden"
            aria-label={words.menu}
            onClick={onMenu}
          >
            <Icon name="menu" />
          </Button>
          <h1 className="text-h1 text-strong max-lg:order-10 max-lg:mt-1 max-lg:basis-full max-lg:text-display">
            {words.sources}
          </h1>
          {care && care.all > 0 && (
            <span className="mt-1 text-meta text-muted tabular-nums max-lg:hidden">{care.all}</span>
          )}
          <HelpLink words={words} page="sources" topic={words.sources} className="max-lg:order-2 max-lg:-me-2" />
          <Button
            variant="ghost"
            size="sm"
            className="ml-auto max-lg:order-1 max-lg:size-11 max-lg:px-0"
            aria-label={words.fetchingAndOpml}
            onClick={onSettings}
          >
            <Icon name="settings" size="sm" />
            <span className="hidden sm:inline">{words.fetchingAndOpml}</span>
          </Button>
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
            onAdd={() => setAdding('site')}
            onChoosePart={(s) => setAdding({ address: s.url })}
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
          folders={[...new Set((sources ?? []).map((s) => s.folder))].filter(Boolean)}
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
