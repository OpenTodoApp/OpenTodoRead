import { useEffect, useState, type FormEvent } from 'react'
import { api, Refusal, type Login, type Mail, type Preview, type Source, type Starter } from '../api'
import { isSubject } from '../discover/useDiscover'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { Dialog } from '../reader/Dialog'
import { shortDay } from '../reader/place'
import { Button, Field, Icon, Problem, SegmentedControl, Select } from '../ui'
import { LoginFields, loginLine } from './Login'
import { Dropped, FileButton } from './FromFile'
import { Follows } from './Follows'
import { inHand, nameIn } from './inHand'
import { MailSource } from './Mail'
import { ManySources, type Seen } from './ManySources'
import { SourceAvatar, siteOf } from './parts'
import { Starters } from './Starters'
import { WatchPage } from './WatchPage'

/** Following a source is a decision, so Read shows it before it is taken: what the source is, how much it writes, its
 * latest articles, where it will land and when it reaches the five, and the sites it cites, to follow next. */
export function AddSource({
  words,
  folders,
  onClose,
  onAdded,
  onMailFollowed,
  onManyFollowed,
  onSubject,
  address = '',
  demo = false,
  tab: firstTab = 'site',
  mail,
  seen,
  subject: startsFrom,
  subjects,
  many: seenMany,
  again = false,
  asks = false,
  watching: watches = false,
}: {
  /** The page is followed for what changes in it, or about to be. */
  watching?: boolean
  /** The address is known to ask for a name and a password (the workbench). */
  asks?: boolean
  /** The address is of a page followed already: only which of its links are its articles is chosen again. */
  again?: boolean
  /** What the address would bring, as already known (the workbench). */
  seen?: Preview
  /** What a list would bring, as already known (the workbench). */
  many?: Seen
  /** The selections to start from, as already known (the workbench). */
  subjects?: Starter[]
  /** The selection to open with. */
  subject?: Starter
  /** The mailbox as already known (the workbench). */
  mail?: Mail
  words: Words
  folders: string[]
  demo?: boolean
  /** Which way to add opens first: a site, or the newsletters of the mailbox. */
  tab?: 'site' | 'mail'
  /** A subject was written in place of an address: the web is searched for sites about it. Absent on the demo. */
  onSubject?: (about: string) => void
  /** Newsletters from the mailbox were followed: how many. */
  onMailFollowed?: (n: number) => void
  /** Several were followed at once: how many, and their folder when it is one. */
  onManyFollowed?: (n: number, folder?: string) => void
  /** An address to look at at once, such as a page shared to Read from the phone, or a text with several. */
  address?: string
  onClose: () => void
  onAdded: (s: Source) => void
}) {
  const [tab, setTab] = useState(firstTab)
  const given = inHand(address)
  const [url, setUrl] = useState(given.many ? '' : (given.one ?? address))
  // Several sources at once: those of a text or a file, or a selection on a subject.
  const [several, setSeveral] = useState<{ text?: string; subject?: Starter } | null>(
    startsFrom ? { subject: startsFrom } : given.many || seenMany ? { text: given.many } : null,
  )
  const [folder, setFolder] = useState(seen?.folder ?? '')
  const [preview, setPreview] = useState<Preview | null>(seen ?? null)
  const [list, setList] = useState(seen?.list)
  const [picking, setPicking] = useState(false)
  // Set once the site asks for a name and a password, and kept for as long as the address stays the same.
  const [login, setLogin] = useState<Login | undefined>(asks ? { name: '', password: '' } : undefined)
  const [others, setOthers] = useState(false)
  // A page to be told about when it changes: asked for, or all that can be done with one that has no feed.
  const [watching, setWatching] = useState<false | { noFeed?: Preview }>(watches ? {} : false)
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')
  // The name on a closed network, which its person may also use on a site of their own.
  const [elsewhere, setElsewhere] = useState('')
  const lang = document.documentElement.lang || 'en'

  async function look(address: string, login?: Login) {
    setBusy(true)
    setProblem('')
    setElsewhere('')
    setPreview(null)
    try {
      const p = (await api.previewSource(address, login)).preview
      setPreview(p)
      setList(p.list)
      setFolder(p.folder ?? '')
    } catch (err) {
      if (err instanceof Refusal && err.code === 'login_wanted') {
        // The address that asks, which a redirect may have led to: they go to that site and no other.
        if (err.url) setUrl(err.url)
        setLogin({ name: '', password: '' })
      } else if (err instanceof Refusal && err.code === 'no_feed' && !demo) {
        await api.previewSource(address, login, { watch: 'page' }).then(
          (page) => setWatching({ noFeed: page.preview }),
          (e: unknown) => setProblem(refused(e instanceof Refusal && e.code === 'no_text' ? err : e, words)),
        )
      } else {
        setProblem(refused(err, words))
        if (err instanceof Refusal && err.code === 'closed_site') setElsewhere(nameIn(address))
      }
    } finally {
      setBusy(false)
    }
  }
  useEffect(() => {
    // A shared page is looked at as soon as the dialog opens: the external system is the server's preview.
    // oxlint-disable-next-line react/set-state-in-effect
    if (address && !given.many && !seen && !asks && !watches) void look(url)
    // Once, for the address it opened with.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [address])
  async function follow() {
    if (!preview) return
    setBusy(true)
    setProblem('')
    try {
      onAdded((await api.addSource(preview.url, folder.trim(), list, login)).source)
    } catch (err) {
      setProblem(refused(err, words))
      setBusy(false)
    }
  }
  function submit(e: FormEvent) {
    e.preventDefault()
    const has = inHand(url)
    if (preview) void follow()
    else if (has.many) setSeveral({ text: has.many })
    else if (subject) onSubject?.(url)
    else take(url, login)
  }
  /** Looks at what was written, pasted or dropped. */
  function take(text: string, login?: Login) {
    const has = inHand(text)
    if (has.many) return setSeveral({ text: has.many })
    const one = has.one ?? text.trim()
    setUrl(one)
    void look(one, login)
  }

  const p = preview
  const subject = !!onSubject && isSubject(url)
  // A page without a feed is followed by one of its parts; another part of one followed already can be chosen.
  const part = p?.lists?.find((l) => l.list === list)
  const articles = part?.articles ?? p?.articles ?? []
  const settled = p?.following && (!p.list || list === p.followed)
  const name = p?.title || (p ? siteOf(p.siteUrl || p.url) : '')
  return (
    <Dialog
      title={again ? (watching ? words.watching.what : words.pagePart) : words.addSource}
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
      <Dropped className="flex flex-col gap-4" onText={again || demo || tab === 'mail' ? undefined : take}>
        {!address && !others && !watching && !several && !again && (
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
        ) : several ? (
          <ManySources
            key={several.subject?.id ?? several.text}
            words={words}
            text={several.text}
            subject={several.subject}
            folders={folders}
            seen={seenMany}
            onBack={() => setSeveral(null)}
            onOne={(a) => {
              setSeveral(null)
              setUrl(a)
              void look(a)
            }}
            onFollowed={(n, folder) => onManyFollowed?.(n, folder)}
          />
        ) : others && p?.network ? (
          <Follows
            words={words}
            account={p.url}
            network={p.network}
            name={name}
            folders={folders}
            onBack={() => setOthers(false)}
            onFollowed={(n) => onManyFollowed?.(n)}
          />
        ) : watching ? (
          <WatchPage
            words={words}
            url={url}
            login={login}
            folders={folders}
            seen={watching.noFeed ?? (watches ? seen : undefined)}
            noFeed={!!watching.noFeed}
            again={again}
            onBack={() => (again ? onClose() : setWatching(false))}
            onAdded={onAdded}
          />
        ) : (
          <form className="flex flex-col gap-5" onSubmit={submit}>
            {!p && again && !problem && !login && <p className="text-muted">{words.looking}</p>}
            <div className={again ? 'hidden' : 'flex items-end gap-2'}>
              <Field
                className="min-w-0 flex-1"
                label={p || login ? words.address : onSubject ? words.several.field : words.several.fieldPlain}
                value={url}
                onChange={(e) => {
                  setUrl(e.target.value)
                  setLogin(undefined)
                  if (p) setPreview(null)
                  if (problem) setProblem('')
                  setElsewhere('')
                }}
                onPaste={(e) => {
                  // One press less: an address pasted in the empty field is looked at, and a list keeps its lines.
                  const text = e.clipboardData.getData('text')
                  const has = inHand(text)
                  if (!has.many && (!has.one || url.trim())) return
                  e.preventDefault()
                  take(text)
                }}
                placeholder="quantamagazine.org"
                inputMode={onSubject ? undefined : 'url'}
                autoCapitalize="none"
                autoFocus
                data-focus
                required
              />
              {!p && !login && (
                <Button type="submit" disabled={busy || !url.trim()}>
                  {busy ? words.looking : subject ? words.find.search : words.look}
                </Button>
              )}
            </div>
            {!p && !login && !again && !busy && !url.trim() && !demo && (
              <>
                <FileButton words={words} onText={(text) => setSeveral({ text })} />
                <Starters words={words} seen={subjects} onPick={(s) => setSeveral({ subject: s })} />
              </>
            )}
            {!p && login && (
              <>
                <p role="status" className="flex items-start gap-2 text-body text-default">
                  <Icon name="key-round" size="sm" className="mt-1 shrink-0 text-muted" />
                  {loginLine(words, url)}
                </p>
                <LoginFields words={words} login={login} onChange={setLogin} autoFocus={!asks} />
              </>
            )}
            {p && (
              <>
                {!again && (
                  <div className="flex items-start gap-3">
                    <SourceAvatar name={name} size="lg" />
                    <div className="flex min-w-0 flex-col gap-1">
                      <p className="text-h3 font-semibold text-strong">{name}</p>
                      <p className="truncate text-meta text-muted">{siteOf(p.siteUrl || p.url)}</p>
                      {p.description && <p className="line-clamp-2 text-meta text-default">{p.description}</p>}
                      {part ? (
                        <p className="text-meta text-muted">
                          {words.noFeedPage}
                          {part.perDay > 0 && ` ${words.previewWrites(part.perDay, 0)}`}
                        </p>
                      ) : (
                        !p.waiting && (
                          <p className="text-meta font-medium text-strong">
                            {words.previewWrites(p.perDay, p.minutes)}
                          </p>
                        )
                      )}
                    </div>
                  </div>
                )}
                {(again || picking) && p.lists && p.lists.length > 1 && (
                  <label className="flex flex-col gap-1.5">
                    <span className="text-meta font-medium text-strong">{words.otherPart}</span>
                    <Select
                      className="truncate"
                      value={list}
                      disabled={busy}
                      autoFocus={picking}
                      onChange={(e) => setList(e.target.value)}
                    >
                      {p.lists.map((l) => (
                        <option key={l.list} value={l.list}>
                          {words.partOf(l.articles[0]?.title ?? l.list, l.count)}
                        </option>
                      ))}
                    </Select>
                  </label>
                )}
                {p.waiting && (
                  <p className="flex items-start gap-2 text-body text-default">
                    <Icon name="clock" size="sm" className="mt-1 shrink-0 text-muted" />
                    {words.several.waiting}
                  </p>
                )}
                {articles.length > 0 && (
                  <div className="flex flex-col gap-1">
                    {part ? (
                      <p className="text-meta text-muted">{words.onThePage(part.count)}</p>
                    ) : (
                      <p className="text-hint font-medium tracking-wide text-muted uppercase">{words.latest}</p>
                    )}
                    <ul className="flex flex-col divide-y [&>*]:border-default">
                      {articles.slice(0, 4).map((a) => (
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
                {!again && !picking && p.lists && p.lists.length > 1 && (
                  <Button variant="ghost" size="sm" className="-mt-3 self-start" onClick={() => setPicking(true)}>
                    {words.notThese}
                  </Button>
                )}
                {settled && !again ? (
                  <p className="flex items-center gap-2 rounded-card bg-sunken p-3 text-meta text-default">
                    <Icon name="check" size="sm" className="text-success" />
                    {words.followingAlready}
                  </p>
                ) : again ? (
                  p.lists?.length === 1 && <p className="text-meta text-muted">{words.onlyPart}</p>
                ) : p.following ? null : (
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
                {p.network && !demo && !again && (
                  <Button variant="ghost" size="sm" className="self-start" onClick={() => setOthers(true)}>
                    <Icon name="users" size="sm" />
                    {words.whomTheyFollow}
                  </Button>
                )}
                {!demo && !again && !p.network && (
                  <Button variant="ghost" size="sm" className="self-start" onClick={() => setWatching({})}>
                    <Icon name="bell" size="sm" />
                    {words.watching.offer}
                  </Button>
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
                            setLogin(undefined)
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
            {elsewhere && onSubject && (
              <Button className="self-start" onClick={() => onSubject(elsewhere)}>
                <Icon name="search" size="sm" />
                {words.several.closedFind(elsewhere)}
              </Button>
            )}
            <div className="flex justify-end gap-2">
              {(p || login || again) && <Button onClick={onClose}>{words.cancel}</Button>}
              {!p && login && (
                <Button variant="primary" type="submit" disabled={busy || (!login.name && !login.password)}>
                  {busy ? words.looking : words.look}
                </Button>
              )}
              {p && (again || !settled) && (
                <Button variant="primary" type="submit" disabled={busy || settled}>
                  {busy ? words.adding : again || p.following ? words.usePart : words.followName(name)}
                </Button>
              )}
            </div>
          </form>
        )}
      </Dropped>
    </Dialog>
  )
}

/** Why an address could not be followed, in the person's language where the app knows the reason. */
function refused(err: unknown, words: Words): string {
  if (!(err instanceof Refusal)) return words.offline
  if (err.code === 'closed_site' && err.network) return words.several.closed(err.network)
  return words.sourceRefused[err.code] ?? (err.message || words.offline)
}
