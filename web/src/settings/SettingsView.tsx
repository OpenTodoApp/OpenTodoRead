import { useState, type ReactNode } from 'react'
import { Refusal, type Person } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { Button, Icon, Problem } from '../ui'
import { About } from './About'
import { Account } from './Account'
import { AI } from './AI'
import { Appearance } from './Appearance'
import { Notifications } from './Notifications'
import { Listening } from './Listening'
import { Search } from './Search'
import { OpenTodo } from './OpenTodo'
import { go, useWide } from './route'
import { Rules } from './Rules'
import { Today } from './Today'
import { about, find, groups, type Section } from './sections'
import { Sources } from './Sources'
import { Tokens } from './Tokens'
import type { PageProps } from './page'

/**
 * The settings, laid out as OpenTodo's (its web/src/app/SettingsView.tsx): a page, not a dialog. From 1024 px the
 * section list is a pane on the left and the section a page beside it, under a breadcrumb; below, the list is a page
 * of its own and each section another, with a way back.
 */
export function SettingsView({
  words,
  me,
  demo,
  version,
  section,
  onMe,
  onOut,
}: {
  words: Words
  me: Person
  demo: boolean
  version: string
  section?: string
  /** The person changed their name, address or picture. */
  onMe: (me: Person) => void
  onOut: () => void
}) {
  const wide = useWide()
  const first = groups(words, demo)[0].sections[0]
  const shown = find(words, demo, section) ?? (wide ? first : undefined)
  const [note, setNote] = useState('')
  const [problem, setProblem] = useState('')
  const props: PageProps = {
    words,
    me,
    demo,
    onNote: (n) => {
      setProblem('')
      setNote(n)
    },
    onFail: (e) => {
      setNote('')
      setProblem(e instanceof Refusal && e.message ? e.message : words.offline)
    },
  }
  const toReader = () => go({ view: 'reader' })

  if (!shown)
    return (
      <div className="min-h-dvh bg-canvas pb-[var(--player-room,0px)] max-lg:bg-ground">
        <div className="mx-auto max-w-[45rem] px-4 pb-16 max-lg:pt-[env(safe-area-inset-top)]">
          <Bar>
            <Button variant="ghost" size="sm" className="-ml-2 max-lg:min-h-11 max-lg:text-body" onClick={toReader}>
              <Icon name="arrow-left" /> {words.backToReading}
            </Button>
          </Bar>
          <h1 className="mt-2 mb-6 text-h1 text-strong max-lg:mt-1 max-lg:px-1 max-lg:text-display">
            {words.settings}
          </h1>
          <SettingsList words={words} demo={demo} version={version} />
        </div>
      </div>
    )

  return (
    <div className="min-h-dvh bg-canvas pb-[var(--player-room,0px)] max-lg:bg-ground">
      <div className="px-4 lg:px-6 max-lg:pt-[env(safe-area-inset-top)]">
        <Bar>
          {wide ? (
            <>
              <Button
                variant="ghost"
                size="sm"
                className="ui-btn--icon -ml-2"
                aria-label={words.backToReading}
                onClick={toReader}
              >
                <Icon name="arrow-left" />
              </Button>
              <nav
                aria-label={words.settings}
                className="flex min-w-0 items-center gap-1 text-h3 font-normal text-muted"
              >
                <a
                  href="/settings"
                  className="shrink-0 rounded-control hover:text-default"
                  onClick={(e) => {
                    e.preventDefault()
                    go({ view: 'settings', section: first.id })
                  }}
                >
                  {words.settings}
                </a>
                <Icon name="chevron-right" size="xs" />
                <span className="truncate text-strong">{shown.label}</span>
              </nav>
            </>
          ) : (
            <Button
              variant="ghost"
              size="sm"
              className="-ml-2 max-lg:min-h-11 max-lg:text-body"
              onClick={() => go({ view: 'settings' })}
            >
              <Icon name="arrow-left" /> {words.settings}
            </Button>
          )}
        </Bar>
      </div>
      <div className="lg:grid lg:grid-cols-[16rem_minmax(0,1fr)] lg:border-t lg:border-soft">
        {wide && (
          <aside
            aria-label={words.settings}
            className="sticky top-0 max-h-[calc(100dvh-var(--player-room,0px))] min-h-[calc(100dvh-3.5rem-var(--player-room,0px))] self-start overflow-y-auto border-e border-soft py-5 ps-6 pe-4"
          >
            <SettingsList words={words} demo={demo} version={version} current={shown.id} compact />
          </aside>
        )}
        <main
          className={`min-w-0 space-y-8 px-4 pt-4 pb-16 lg:ps-8 lg:pt-6 ${shown.id === 'sources' || shown.id === 'opentodo' || shown.id === 'rules' ? 'lg:max-w-[76rem]' : 'lg:max-w-[49rem]'}`}
        >
          {/* The rules draw their own title: it has a button, and gives its place to the builder's. */}
          {shown.id !== 'rules' && (
            <div>
              <div className="flex min-h-8 items-center gap-1">
                <h1 className="text-h1 text-strong max-lg:text-display">{shown.label}</h1>
                {shown.help && <HelpLink key={shown.help} words={words} page={shown.help} topic={shown.label} />}
              </div>
              <p className="mt-2 max-w-[72ch] text-body text-muted max-lg:text-meta">{shown.lead ?? shown.line}</p>
            </div>
          )}
          <Problem>{problem}</Problem>
          {note && (
            <p role="status" className="rounded-card bg-success-soft px-4 py-2.5 text-meta text-on-success-soft">
              {note}
            </p>
          )}
          <Page id={shown.id} props={props} version={version} onMe={onMe} onOut={onOut} />
        </main>
      </div>
    </div>
  )
}

function Bar({ children }: { children: ReactNode }) {
  return <div className="flex h-14 items-center gap-2">{children}</div>
}

function Page({
  id,
  props,
  version,
  onMe,
  onOut,
}: {
  id: Section['id']
  props: PageProps
  version: string
  onMe: (me: Person) => void
  onOut: () => void
}) {
  switch (id) {
    case 'account':
      return <Account {...props} onMe={onMe} onOut={onOut} />
    case 'appearance':
      return <Appearance {...props} />
    case 'sources':
      return <Sources {...props} />
    case 'rules':
      return <Rules {...props} />
    case 'today':
      return <Today {...props} />
    case 'notifications':
      return <Notifications {...props} />
    case 'opentodo':
      return <OpenTodo {...props} />
    case 'search':
      return <Search {...props} />
    case 'listening':
      return <Listening {...props} />
    case 'ai':
      return <AI {...props} />
    case 'tokens':
      return <Tokens {...props} />
    case 'about':
      return <About {...props} version={version} />
  }
}

/** The section list, as OpenTodo's SettingsList: the groups as labelled lists, About apart at the end. `compact` is
 * the pane beside a section; otherwise each section is a row with its icon, its line and a chevron. */
export function SettingsList({
  words,
  demo,
  version,
  current,
  compact,
}: {
  words: Words
  demo: boolean
  version: string
  current?: string
  compact?: boolean
}) {
  const open = (s: Section) => (e: React.MouseEvent) => {
    e.preventDefault()
    go({ view: 'settings', section: s.id })
  }
  const last = about(words)
  return (
    <div className={compact ? 'space-y-4' : 'space-y-6'}>
      <nav aria-label={words.settingsSections} className={compact ? 'space-y-4' : 'space-y-6'}>
        {groups(words, demo).map((g) => (
          <section key={g.id} aria-labelledby={`group-${g.id}`}>
            <h2
              id={`group-${g.id}`}
              className={
                compact
                  ? 'px-2 pb-1 text-hint text-faint'
                  : 'mb-2 px-1 text-hint font-semibold tracking-wide text-faint uppercase'
              }
            >
              {g.label}
            </h2>
            <ul
              className={
                compact
                  ? 'space-y-0.5'
                  : 'divide-y divide-default overflow-hidden rounded-card border border-default bg-surface max-lg:rounded-phone-card max-lg:border-0 max-lg:divide-soft'
              }
            >
              {g.sections.map((s) => {
                const on = s.id === current
                return (
                  <li key={s.id}>
                    <a
                      href={`/settings/${s.id}`}
                      aria-current={on ? 'page' : undefined}
                      onClick={open(s)}
                      className={
                        compact
                          ? `flex min-h-[1.875rem] items-center gap-2.5 rounded-control px-2 text-body ${on ? 'bg-selected font-medium text-strong' : 'text-default hover:bg-hover'}`
                          : 'flex min-h-14 items-center gap-3 px-4 py-3 hover:bg-sunken'
                      }
                    >
                      {compact ? (
                        <span className={on ? 'text-strong' : 'text-muted'}>
                          <Icon name={s.icon} />
                        </span>
                      ) : (
                        <span className="flex size-9 shrink-0 items-center justify-center rounded-control bg-accent-soft text-on-accent-soft">
                          <Icon name={s.icon} size="md" />
                        </span>
                      )}
                      <span className="min-w-0 flex-1">
                        <span className={`block font-medium ${compact ? 'truncate' : 'text-strong'}`}>{s.label}</span>
                        {!compact && <span className="block text-meta text-muted">{s.line}</span>}
                      </span>
                      {!compact && (
                        <span className="text-faint">
                          <Icon name="chevron-right" />
                        </span>
                      )}
                    </a>
                  </li>
                )
              })}
            </ul>
          </section>
        ))}
      </nav>
      {compact ? (
        <a
          href="/settings/about"
          aria-current={current === 'about' ? 'page' : undefined}
          onClick={open(last)}
          className={`flex min-h-[1.875rem] items-center gap-2.5 rounded-control px-2 text-meta ${current === 'about' ? 'bg-selected font-medium text-strong' : 'text-muted hover:bg-hover'}`}
        >
          <Icon name="heart" />
          {last.label}
        </a>
      ) : (
        <p className="text-meta text-faint">
          {words.licenceLine}{' '}
          <a className="underline" href="/settings/about" onClick={open(last)}>
            {last.label}
          </a>
          {version && ` · ${version}`}
        </p>
      )}
    </div>
  )
}
