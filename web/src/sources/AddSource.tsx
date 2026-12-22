import { useEffect, useState, type FormEvent } from 'react'
import { api, Refusal, type Mail, type Preview, type Source } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { Dialog } from '../reader/Dialog'
import { shortDay } from '../reader/place'
import { Button, Field, Icon, Problem, SegmentedControl } from '../ui'
import { MailSource } from './Mail'
import { SourceAvatar, siteOf } from './parts'

/** Following a source is a decision, so Read shows it before it is taken: what the source is, how much it writes, its
 * latest articles, where it will land and when it reaches the five, and the sites it cites, to follow next. */
export function AddSource({
  words,
  folders,
  onClose,
  onAdded,
  onMailFollowed,
  address = '',
  demo = false,
  tab: firstTab = 'site',
  mail,
}: {
  /** The mailbox as already known (the workbench). */
  mail?: Mail
  words: Words
  folders: string[]
  demo?: boolean
  /** Which way to add opens first: a site, or the newsletters of the mailbox. */
  tab?: 'site' | 'mail'
  /** Newsletters from the mailbox were followed: how many. */
  onMailFollowed?: (n: number) => void
  /** An address to look at at once: a page shared to Read from the phone. */
  address?: string
  onClose: () => void
  onAdded: (s: Source) => void
}) {
  const [tab, setTab] = useState(firstTab)
  const [url, setUrl] = useState(address)
  const [folder, setFolder] = useState('')
  const [preview, setPreview] = useState<Preview | null>(null)
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')
  const lang = document.documentElement.lang || 'en'

  async function look(address: string) {
    setBusy(true)
    setProblem('')
    setPreview(null)
    try {
      const p = (await api.previewSource(address)).preview
      setPreview(p)
      setFolder(p.folder ?? '')
    } catch (err) {
      setProblem(refused(err, words))
    } finally {
      setBusy(false)
    }
  }
  useEffect(() => {
    // A shared page is looked at as soon as the dialog opens: the external system is the server's preview.
    // oxlint-disable-next-line react/set-state-in-effect
    if (address) void look(address)
    // Once, for the address it opened with.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [address])
  async function follow() {
    if (!preview) return
    setBusy(true)
    setProblem('')
    try {
      onAdded((await api.addSource(preview.url, folder.trim())).source)
    } catch (err) {
      setProblem(refused(err, words))
      setBusy(false)
    }
  }
  function submit(e: FormEvent) {
    e.preventDefault()
    if (preview) void follow()
    else void look(url)
  }

  const p = preview
  const name = p?.title || (p ? siteOf(p.siteUrl || p.url) : '')
  return (
    <Dialog
      title={words.addSource}
      onClose={onClose}
      words={words}
      help={
        tab === 'mail' ? (
          <HelpLink words={words} page="newsletters" topic={words.newsletter} />
        ) : (
          <HelpLink words={words} page="sources" topic={words.sources} />
        )
      }
    >
      {!address && (
        <SegmentedControl
          className="mb-1 w-full"
          label={words.addSource}
          value={tab}
          onChange={setTab}
          options={[
            { id: 'site', label: words.site, icon: 'rss' },
            { id: 'mail', label: words.newsletter, icon: 'mail' },
          ]}
        />
      )}
      {tab === 'mail' ? (
        <MailSource
          words={words}
          demo={demo}
          folders={folders}
          mail={mail}
          onClose={onClose}
          onFollowed={(n) => onMailFollowed?.(n)}
        />
      ) : (
        <form className="flex flex-col gap-5" onSubmit={submit}>
          {!p && <p className="text-muted">{words.addSourceBody}</p>}
          <div className="flex items-end gap-2">
            <Field
              className="min-w-0 flex-1"
              label={words.address}
              value={url}
              onChange={(e) => {
                setUrl(e.target.value)
                if (p) setPreview(null)
              }}
              placeholder="https://go.dev/blog"
              inputMode="url"
              autoFocus
              data-focus
              required
            />
            {!p && (
              <Button type="submit" disabled={busy || !url.trim()}>
                {busy ? words.looking : words.look}
              </Button>
            )}
          </div>
          {p && (
            <>
              <div className="flex items-start gap-3">
                <SourceAvatar name={name} size="lg" />
                <div className="flex min-w-0 flex-col gap-1">
                  <p className="text-h3 font-semibold text-strong">{name}</p>
                  <p className="truncate text-meta text-muted">{siteOf(p.siteUrl || p.url)}</p>
                  {p.description && <p className="line-clamp-2 text-meta text-default">{p.description}</p>}
                  <p className="text-meta font-medium text-strong">{words.previewWrites(p.perDay, p.minutes)}</p>
                </div>
              </div>
              {p.articles.length > 0 && (
                <div className="flex flex-col gap-1">
                  <p className="text-hint font-medium tracking-wide text-muted uppercase">{words.latest}</p>
                  <ul className="flex flex-col divide-y [&>*]:border-default">
                    {p.articles.slice(0, 4).map((a) => (
                      <li key={a.url || a.title} className="flex items-baseline gap-3 py-1.5">
                        <span className="min-w-0 flex-1 truncate text-body text-strong">{a.title}</span>
                        {a.published && (
                          <span className="shrink-0 text-meta text-muted tabular-nums">
                            {shortDay(new Date(a.published), lang)}
                          </span>
                        )}
                      </li>
                    ))}
                  </ul>
                </div>
              )}
              {p.following ? (
                <p className="flex items-center gap-2 rounded-card bg-sunken p-3 text-meta text-default">
                  <Icon name="check" size="sm" className="text-success" />
                  {words.followingAlready}
                </p>
              ) : (
                <>
                  <div className="flex flex-col gap-2 rounded-card bg-sunken p-3 text-meta text-default">
                    <p className="flex items-start gap-2">
                      <Icon name="inbox" size="sm" className="mt-0.5 shrink-0 text-muted" />
                      <span>
                        {folder.trim() ? words.willLandIn(folder.trim()) : words.willLand}
                        {folder.trim() && folder.trim() === p.folder && p.alike.length > 0
                          ? words.alikeThere(p.alike.join(', '))
                          : '.'}
                      </span>
                    </p>
                    <p className="flex items-start gap-2">
                      <Icon name="sparkles" size="sm" className="mt-0.5 shrink-0 text-muted" />
                      {words.inFiveWhen}
                    </p>
                  </div>
                  <Field
                    label={words.folder}
                    hint={words.folderHint}
                    value={folder}
                    onChange={(e) => setFolder(e.target.value)}
                    list="add-folders"
                  />
                  <datalist id="add-folders">
                    {folders.map((f) => (
                      <option key={f} value={f} />
                    ))}
                  </datalist>
                </>
              )}
              {p.cites.length > 0 && (
                <div className="flex flex-col gap-2">
                  <p className="text-hint font-medium tracking-wide text-muted uppercase">{words.citesOften}</p>
                  <div className="flex flex-wrap gap-2">
                    {p.cites.map((c) => (
                      <button
                        key={c.site}
                        type="button"
                        disabled={busy}
                        onClick={() => {
                          setUrl(c.site)
                          void look(c.site)
                        }}
                        className="flex cursor-pointer items-center gap-1.5 rounded-full border border-default px-3 py-1 text-meta text-default hover:bg-hover"
                      >
                        <Icon name="search" size="xs" />
                        {c.site}
                      </button>
                    ))}
                  </div>
                </div>
              )}
            </>
          )}
          <Problem>{problem}</Problem>
          <div className="flex justify-end gap-2">
            <Button onClick={onClose}>{words.cancel}</Button>
            {p && !p.following && (
              <Button variant="primary" type="submit" disabled={busy}>
                {busy ? words.adding : words.followName(name)}
              </Button>
            )}
          </div>
        </form>
      )}
    </Dialog>
  )
}

/** Why an address could not be followed, in the person's language where the app knows the reason. */
function refused(err: unknown, words: Words): string {
  if (!(err instanceof Refusal)) return words.offline
  return words.sourceRefused[err.code] ?? (err.message || words.offline)
}
