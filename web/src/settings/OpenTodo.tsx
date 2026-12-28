import { useEffect, useId, useState } from 'react'
import { api, type OTDChoices, type OTDMoment, type OTDNamed, type OTDView } from '../api'
import type { Words } from '../i18n/words'
import { when } from '../reader/place'
import { Button, Icon, type IconName, Logo, Problem, SettingRow, SettingsSection } from '../ui'
import type { PageProps } from './page'

/** Settings › OpenTodo, as the maintainer chose (A · Una frase): the link in one line, then what happens as two
 * sentences to complete, each underlined word a choice, with the tasks as OpenTodo will show them beside it and the
 * latest passages both ways below. Before the link: three steps and the address and token, tried before saving. */
export function OpenTodo({ words, onNote, onFail, onLinked }: PageProps) {
  const [view, setView] = useState<OTDView | null>(null)
  const [projects, setProjects] = useState<OTDNamed[]>([])
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    api.otd().then(setView, onFail)
    // Once, when the page opens: onFail is a new function on every render of the settings.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [])
  useEffect(() => {
    if (!view?.linked) return
    api.otdProjects().then((t) => setProjects(t.projects ?? []), onFail)
    // When the link changes, not when the choices do.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [view?.linked, view?.url])

  if (!view) return null
  if (!view.linked)
    return (
      <Connect
        words={words}
        onLinked={(v) => {
          setView(v)
          onLinked?.()
          onNote(words.otdSaved)
        }}
      />
    )

  async function choose(next: OTDChoices) {
    setView((v) => v && { ...v, choices: next })
    try {
      await api.otdChoose(next)
      onNote(words.otdSaved)
    } catch (e) {
      onFail(e)
    }
  }
  async function sync() {
    setBusy(true)
    try {
      const d = await api.otdSync()
      setView(await api.otd())
      onNote(d.problem || words.otdSynced(d))
    } catch (e) {
      onFail(e)
    } finally {
      setBusy(false)
    }
  }
  async function unlink() {
    try {
      await api.otdUnlink()
      setView(await api.otd())
      onLinked?.()
      onNote(words.otdUnlinked)
    } catch (e) {
      onFail(e)
    }
  }

  return (
    <OpenTodoPage
      words={words}
      view={view}
      projects={projects}
      lang={document.documentElement.lang || 'en'}
      busy={busy}
      onChoose={choose}
      onSync={sync}
      onUnlink={unlink}
    />
  )
}

/** The page once linked: the link, the two sentences, the preview and the passages. */
export function OpenTodoPage({
  words,
  view,
  projects,
  lang,
  busy,
  onChoose,
  onSync,
  onUnlink,
}: {
  words: Words
  view: OTDView
  projects: OTDNamed[]
  lang: string
  busy: boolean
  onChoose: (c: OTDChoices) => void
  onSync: () => void
  onUnlink: () => void
}) {
  return (
    <div className="flex flex-col gap-8">
      <Linked words={words} view={view} lang={lang} busy={busy} onSync={onSync} onUnlink={onUnlink} />
      <div className="grid gap-8 xl:grid-cols-[minmax(0,1fr)_22rem]">
        <div className="flex flex-col gap-6">
          <Sentence words={words} choices={view.choices} projects={projects} lang={lang} onChoose={onChoose} />
          <p className="flex items-start gap-2 text-meta text-muted">
            <Icon name="clock" size="xs" className="mt-0.5" />
            {words.otdHint}
          </p>
          <Passages words={words} view={view} lang={lang} />
        </div>
        <Preview words={words} view={view} />
      </div>
    </div>
  )
}

/** The link as one line: where, as whom, when Read last looked, and its two actions. */
function Linked({
  words,
  view,
  lang,
  busy,
  onSync,
  onUnlink,
}: {
  words: Words
  view: OTDView
  lang: string
  busy: boolean
  onSync: () => void
  onUnlink: () => void
}) {
  const host = view.url ? new URL(view.url).host : ''
  const checked = view.checkedAt ? words.otdChecked(when(view.checkedAt, lang)) : words.otdNotYet
  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-wrap items-center gap-3 rounded-card border border-soft bg-surface px-4 py-3">
        <span className="grid size-8 place-items-center rounded-full bg-success-soft text-on-success-soft">
          <Icon name="check" size="sm" />
        </span>
        <span className="flex min-w-0 flex-1 flex-col">
          <span className="text-body text-strong">{words.otdLinked(host)}</span>
          <span className="text-meta text-muted">{words.otdLinkedLine(view.account ?? '', checked, view.sent)}</span>
        </span>
        <span className="flex w-full justify-end gap-1 sm:w-auto">
          <Button variant="ghost" size="sm" onClick={onSync} disabled={busy}>
            <Icon name="rotate-ccw" size="sm" />
            {words.otdSyncNow}
          </Button>
          <Button variant="ghost" size="sm" onClick={onUnlink}>
            {words.otdUnlink}
          </Button>
        </span>
      </div>
      <Problem>{view.problem}</Problem>
    </div>
  )
}

type Moment = OTDMoment | 'button'

/** The two sentences. A choice is a native select drawn as an underlined word, so keyboards and screen readers get a
 * real control. */
function Sentence({
  words,
  choices,
  projects,
  lang,
  onChoose,
}: {
  words: Words
  choices: OTDChoices
  projects: OTDNamed[]
  lang: string
  onChoose: (c: OTDChoices) => void
}) {
  const moment: Moment = choices.moments[0] ?? 'button'
  const set = (patch: Partial<OTDChoices>) => onChoose({ ...choices, lang, ...patch })
  const projectOptions: Record<string, string> = { '': words.otdInbox }
  for (const p of projects) projectOptions[p.id] = p.name
  if (choices.project && !projectOptions[choices.project])
    projectOptions[choices.project] = choices.projectName || choices.project
  return (
    <div className="flex flex-col gap-4 font-serif text-[1.375rem] leading-[1.7] text-strong lg:text-[1.625rem]">
      <p>
        {words.otdWhen}{' '}
        <Blank<Moment>
          label={words.otdLabel.moment}
          value={moment}
          options={words.otdMoment}
          onChange={(m) => set({ moments: m === 'button' ? [] : [m] })}
        />
        {words.otdCreate}{' '}
        <Blank
          label={words.otdLabel.shape}
          value={choices.shape}
          options={words.otdShape}
          onChange={(shape) => set({ shape })}
        />{' '}
        {words.otdInProject}{' '}
        <Blank
          label={words.otdLabel.project}
          value={choices.project}
          options={projectOptions}
          onChange={(project) => set({ project, projectName: project ? projectOptions[project] : '' })}
        />
        {words.otdWithLink}{' '}
        <Blank
          label={words.otdLabel.link}
          value={choices.link}
          options={words.otdLink}
          onChange={(link) => set({ link })}
        />
        .
      </p>
      <p>
        {words.otdTicked}{' '}
        <Blank
          label={words.otdLabel.back}
          value={choices.back ? 'yes' : 'no'}
          options={words.otdBack}
          onChange={(v) => set({ back: v === 'yes' })}
        />
        . {words.otdReadHere}{' '}
        <Blank
          label={words.otdLabel.forth}
          value={choices.forth ? 'yes' : 'no'}
          options={words.otdForth}
          onChange={(v) => set({ forth: v === 'yes' })}
        />
        .
      </p>
    </div>
  )
}

function Blank<T extends string>({
  label,
  value,
  options,
  onChange,
}: {
  label: string
  value: T
  options: Record<T, string>
  onChange: (v: T) => void
}) {
  return (
    <select
      aria-label={label}
      value={value}
      onChange={(e) => onChange(e.target.value as T)}
      className="mx-0.5 max-w-full cursor-pointer appearance-none rounded-chip border-b-2 border-accent bg-accent-soft px-1.5 font-semibold text-accent [field-sizing:content] focus-visible:ring-2 focus-visible:ring-focus focus-visible:outline-none"
    >
      {(Object.entries(options) as [T, string][]).map(([k, v]) => (
        <option key={k} value={k}>
          {v}
        </option>
      ))}
    </select>
  )
}

/** The tasks as OpenTodo will show them, with the latest articles sent (or examples before the first). */
function Preview({ words, view }: { words: Words; view: OTDView }) {
  const c = view.choices
  const sent = view.passages.filter((p) => p.kind === 'sent')
  const titles = (sent.length ? sent.map((p) => p.title) : words.otdSamples).slice(0, 3)
  const host = c.link === 'read' ? words.name : (sent[0]?.source ?? '')
  const project = c.projectName || words.otdInbox
  return (
    <section aria-labelledby="otd-preview" className="flex flex-col gap-3">
      <h2 id="otd-preview" className="flex items-center gap-2 text-meta font-medium tracking-wide text-muted uppercase">
        <Icon name="eye" size="xs" />
        {words.otdPreview}
      </h2>
      <div className="rounded-card border border-default bg-surface px-4 py-1">
        <ul className="divide-y divide-soft">
          {c.shape === 'each' ? (
            titles.map((t) => (
              <li key={t} className="flex gap-3 py-2.5">
                <span aria-hidden="true" className="mt-1 size-[1.125rem] shrink-0 rounded-full border border-strong" />
                <span className="flex min-w-0 flex-col gap-0.5">
                  <span className="text-body text-strong">{t}</span>
                  <span className="flex flex-wrap items-center gap-x-2 text-meta text-muted">
                    {host && (
                      <span className="inline-flex items-center gap-1">
                        <Icon name="external-link" size="xs" />
                        {host}
                      </span>
                    )}
                    <span className="inline-flex items-center gap-1">
                      <Icon name="hash" size="xs" />
                      {project}
                    </span>
                  </span>
                </span>
              </li>
            ))
          ) : (
            <li className="flex gap-3 py-2.5">
              <span aria-hidden="true" className="mt-1 size-[1.125rem] shrink-0 rounded-full border border-strong" />
              <span className="flex min-w-0 flex-1 flex-col gap-2">
                <span className="text-body text-strong">{words.otdDigest(c.shape === 'week', titles.length)}</span>
                <ul className="flex flex-col gap-1.5 rounded-control bg-sunken px-3 py-2">
                  {titles.map((t) => (
                    <li key={t} className="flex items-start gap-2 text-meta">
                      <span
                        aria-hidden="true"
                        className="mt-0.5 size-3.5 shrink-0 rounded-[3px] border border-strong"
                      />
                      <span className="text-accent underline">{t}</span>
                    </li>
                  ))}
                </ul>
                <span className="text-meta text-muted">
                  #{project} · {words.otdDigestEvery(c.shape === 'week')}
                </span>
              </span>
            </li>
          )}
        </ul>
      </div>
    </section>
  )
}

const passageIcon: Record<string, IconName> = { sent: 'upload', opentodo: 'check', read: 'book-open' }

function Passages({ words, view, lang }: { words: Words; view: OTDView; lang: string }) {
  return (
    <section aria-labelledby="otd-passages" className="flex flex-col gap-3">
      <h2 id="otd-passages" className="text-meta font-medium tracking-wide text-muted uppercase">
        {words.otdPassages}
      </h2>
      {view.passages.length === 0 ? (
        <div className="flex items-center gap-5 rounded-card border border-dashed border-default px-5 py-5">
          <span aria-hidden="true" className="flex shrink-0 items-center gap-1.5 text-faint">
            <span className="flex size-9 items-center justify-center rounded-control bg-surface">
              <Logo size={20} />
            </span>
            <span className="w-6 border-t-2 border-dotted border-strong" />
            <span className="flex size-9 items-center justify-center rounded-full border border-strong bg-surface text-muted">
              <Icon name="check" />
            </span>
          </span>
          <div className="min-w-0">
            <p className="text-body font-medium text-strong">{words.otdNoPassages}</p>
            <p className="mt-0.5 text-meta text-muted">{words.otdNoPassagesLine}</p>
          </div>
        </div>
      ) : (
        <ul className="divide-y divide-soft rounded-card border border-soft bg-surface px-4">
          {view.passages.map((p) => (
            <li key={`${p.kind}-${p.item}`} className="flex items-start gap-2.5 py-2.5 text-meta text-default">
              <Icon name={passageIcon[p.kind]} size="xs" className="mt-0.5 text-muted" />
              {p.task ? (
                <a href={p.task} target="_blank" rel="noreferrer" className="min-w-0 flex-1 hover:text-accent">
                  {words.otdPassage[p.kind](p.title)}
                </a>
              ) : (
                <span className="min-w-0 flex-1">{words.otdPassage[p.kind](p.title)}</span>
              )}
              <span className="shrink-0 text-faint">{when(p.at, lang)}</span>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}

/** Before the link: what will happen, in three steps, then the address and the token, tried before they are saved. */
export function Connect({ words, onLinked }: { words: Words; onLinked: (v: OTDView) => void }) {
  const [url, setUrl] = useState('')
  const [token, setToken] = useState('')
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')
  const id = useId()
  const icons: IconName[] = ['bookmark', 'list-checks', 'rotate-ccw']

  async function link() {
    setBusy(true)
    setProblem('')
    try {
      const t = await api.otdTry(url.trim(), token.trim())
      if (!t.ok) {
        setProblem(t.why ? words.otdWhy[t.why] : (t.problem ?? words.offline))
        return
      }
      const lang = document.documentElement.lang || 'en'
      const choices: OTDChoices = {
        moments: ['later'],
        shape: 'each',
        link: 'read',
        project: '',
        projectName: '',
        labels: [],
        back: true,
        forth: true,
        lang,
      }
      onLinked(await api.otdLink(url.trim(), token.trim(), choices))
    } catch (e) {
      setProblem(e instanceof Error && e.message ? e.message : words.offline)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="flex flex-col gap-6">
      <ol className="grid gap-3 sm:grid-cols-3">
        {words.otdSteps.map((text, i) => (
          <li key={text} className="flex flex-col gap-2 rounded-card border border-soft bg-surface p-4">
            <span className="flex items-center gap-2 text-meta text-muted">
              <span className="grid size-7 place-items-center rounded-full bg-accent-soft text-accent">
                <Icon name={icons[i]} size="xs" />
              </span>
              {i + 1}
            </span>
            <span className="text-body text-default">{text}</span>
          </li>
        ))}
      </ol>
      <SettingsSection title={words.otdConnect} description={words.otdConnectLine}>
        <SettingRow
          label={words.otdAddress}
          htmlFor={`${id}-url`}
          control={
            <input
              id={`${id}-url`}
              className="ui-input"
              type="url"
              placeholder="https://todo.example.com"
              value={url}
              onChange={(e) => setUrl(e.target.value)}
            />
          }
        />
        <SettingRow
          label={words.otdToken}
          htmlFor={`${id}-token`}
          control={
            <input
              id={`${id}-token`}
              className="ui-input"
              type="password"
              autoComplete="off"
              placeholder="ot_…"
              value={token}
              onChange={(e) => setToken(e.target.value)}
            />
          }
        />
        <div className="flex flex-col items-end gap-3 py-3">
          <Problem>{problem}</Problem>
          <Button variant="primary" size="sm" onClick={link} disabled={busy || !url.trim() || !token.trim()}>
            {words.otdTryLink}
          </Button>
        </div>
      </SettingsSection>
    </div>
  )
}
