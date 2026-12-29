import { useEffect, useLayoutEffect, useRef, useState, type MouseEvent } from 'react'
import { Refusal, type Person } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { Button, Icon, Problem } from '../ui'
import { About } from './About'
import { Account } from './Account'
import { AI } from './AI'
import { Appearance } from './Appearance'
import { Notifications } from './Notifications'
import { Keyboard } from './Keyboard'
import { Listening } from './Listening'
import { Search } from './Search'
import { Services } from './Services'
import { OpenTodo } from './OpenTodo'
import { go, useWide } from './route'
import { Rules } from './Rules'
import { Today } from './Today'
import { about, find, groups, type Section } from './sections'
import { Sources } from './Sources'
import { Tokens } from './Tokens'
import type { PageProps } from './page'

/**
 * The settings, laid out as OpenTodo's (its web/src/app/SettingsView.tsx): a page beside the app's sidebar, not a dialog.
 * From 1024 px a breadcrumb crosses the top, the section list is a pane on the left and the section, or the home of the
 * settings, scrolls beside it; below, the list is a page of its own and each section another, with a way back.
 */
export function SettingsView({
  words,
  me,
  demo,
  version,
  section,
  onMe,
  onLinked,
  onToday,
  onOut,
}: {
  words: Words
  me: Person
  demo: boolean
  version: string
  section?: string
  /** The person changed their name, address or picture. */
  onMe: (me: Person) => void
  /** OpenTodo was linked or unlinked. */
  onLinked?: () => void
  /** Leaves the settings for the five of today. */
  onToday: () => void
  onOut: () => void
}) {
  const wide = useWide()
  const shown = find(words, demo, section)
  // What the last action said, and why one failed: of the section on screen only.
  const [note, setNote] = useState<{ text: string } | null>(null)
  const [problem, setProblem] = useState('')
  const [last, setLast] = useState(shown?.id)
  if (last !== shown?.id) {
    setLast(shown?.id)
    setNote(null)
    setProblem('')
  }
  useEffect(() => {
    if (!note) return
    const t = setTimeout(() => setNote(null), 6000)
    return () => clearTimeout(t)
  }, [note])

  const column = useRef<HTMLElement>(null)
  useLayoutEffect(() => {
    column.current?.scrollTo?.({ top: 0 })
    if (!wide) window.scrollTo({ top: 0 })
  }, [shown?.id, wide])

  const props: PageProps = {
    words,
    me,
    demo,
    onLinked,
    onNote: (text) => {
      setProblem('')
      setNote({ text })
    },
    onFail: (e) => {
      setNote(null)
      setProblem(e instanceof Refusal && e.message ? e.message : words.offline)
    },
  }
  const page = shown && (
    <div key={shown.id} className="settings-in space-y-8">
      {/* The rules draw their own title: it has a button, and gives its place to the builder's. */}
      {shown.id !== 'rules' && (
        <div>
          <div className="flex min-h-8 items-center gap-1">
            <h1 className="text-h1 text-strong max-lg:text-display">{shown.label}</h1>
            {shown.help && <HelpLink words={words} page={shown.help} topic={shown.label} />}
          </div>
          <p className="mt-2 max-w-[72ch] text-body text-muted max-lg:text-meta">{shown.lead ?? shown.line}</p>
        </div>
      )}
      <Problem>{problem}</Problem>
      <Page id={shown.id} props={props} version={version} onMe={onMe} onToday={onToday} onOut={onOut} />
    </div>
  )
  const said = <Said note={note?.text} />

  if (!wide)
    return (
      <div className="w-full min-w-0 px-4 pt-[env(safe-area-inset-top)] pb-[calc(4rem+var(--player-room,0px))]">
        <div className="flex h-14 items-center">
          <Button
            variant="ghost"
            size="sm"
            className="-ml-2 min-h-11 text-body"
            onClick={() => go(shown ? { view: 'settings' } : { view: 'reader' })}
          >
            <Icon name="arrow-left" /> {shown ? words.settings : words.backToReading}
          </Button>
        </div>
        {page ? (
          <main className="pt-4">{page}</main>
        ) : (
          <main className="mx-auto max-w-[45rem]">
            <h1 className="mt-1 mb-6 px-1 text-display text-strong">{words.settings}</h1>
            <SettingsList words={words} demo={demo} version={version} />
          </main>
        )}
        {said}
      </div>
    )

  return (
    <div className="flex min-h-0 min-w-0 flex-1 flex-col">
      <nav
        aria-label={words.settings}
        className="flex h-14 shrink-0 items-center gap-1 border-b border-soft px-6 text-h3 font-normal text-muted"
      >
        <a
          href="/settings"
          aria-current={shown ? undefined : 'page'}
          className={`shrink-0 rounded-control ${shown ? 'hover:text-default' : 'text-strong'}`}
          onClick={(e) => {
            e.preventDefault()
            go({ view: 'settings' })
          }}
        >
          {words.settings}
        </a>
        {shown && (
          <>
            <Icon name="chevron-right" size="xs" />
            <span className="truncate text-strong">{shown.label}</span>
          </>
        )}
      </nav>
      <div className="grid min-h-0 flex-1 grid-cols-[16rem_minmax(0,1fr)]">
        <aside
          aria-label={words.settings}
          className="min-h-0 overflow-y-auto border-e border-soft py-5 ps-6 pe-4 [scrollbar-gutter:stable]"
        >
          <SettingsList words={words} demo={demo} version={version} current={shown?.id} compact />
        </aside>
        <main ref={column} className="min-h-0 min-w-0 overflow-y-auto">
          <div
            className={`px-8 pt-6 pb-16 ${shown?.id === 'sources' || shown?.id === 'opentodo' || shown?.id === 'rules' ? 'max-w-[76rem]' : shown ? 'max-w-[49rem]' : 'max-w-[59rem]'}`}
          >
            {page ?? <Home words={words} demo={demo} />}
          </div>
        </main>
      </div>
      {said}
    </div>
  )
}

/** What the last action did, for a few seconds at the foot of the window, where the reader says it too: nothing on the
 * page moves. The region is always there, so a screen reader hears what comes into it. */
function Said({ note }: { note?: string }) {
  return (
    <div
      aria-live="polite"
      className="pointer-events-none fixed inset-x-4 bottom-[calc(1rem+var(--player-room,0px)+env(safe-area-inset-bottom))] z-overlay flex justify-center"
    >
      {note && (
        <p
          data-holds-notice
          className="toast-in flex max-w-md items-start gap-2 rounded-control border border-default bg-pop px-3 py-2 text-body text-default shadow-3"
        >
          <span className="mt-0.5 text-success">
            <Icon name="check" />
          </span>
          {note}
        </p>
      )}
    </div>
  )
}

/** Goes to a section from its link; one opened in a new tab is left to the browser. */
const follow = (id: Section['id']) => (e: MouseEvent) => {
  if (e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return
  e.preventDefault()
  go({ view: 'settings', section: id })
}

/** The home of the settings beside the list, as OpenTodo's SettingsHome: every section with what it is for. */
export function Home({ words, demo }: { words: Words; demo: boolean }) {
  return (
    <div className="settings-in">
      <h1 className="text-h1 text-strong">{words.settings}</h1>
      <div className="mt-8 gap-x-10 xl:columns-2">
        {[...groups(words, demo), { id: 'read', label: words.name, sections: [about(words)] }].map((g) => (
          <section key={g.id} aria-labelledby={`home-${g.id}`} className="mb-10 break-inside-avoid">
            <h2 id={`home-${g.id}`} className="mb-2 text-h3 text-strong">
              {g.label}
            </h2>
            <ul className="divide-y divide-soft border-y border-soft">
              {g.sections.map((s) => (
                <li key={s.id}>
                  <a
                    href={`/settings/${s.id}`}
                    onClick={follow(s.id)}
                    className="group flex items-start gap-3 px-1 py-3 hover:bg-hover"
                  >
                    <span className="mt-0.5 text-muted group-hover:text-accent">
                      <Icon name={s.icon} />
                    </span>
                    <span className="min-w-0 flex-1">
                      <span className="block text-body font-medium text-strong">{s.label}</span>
                      <span className="mt-0.5 block text-meta text-muted">{s.line}</span>
                    </span>
                  </a>
                </li>
              ))}
            </ul>
          </section>
        ))}
      </div>
    </div>
  )
}

function Page({
  id,
  props,
  version,
  onMe,
  onToday,
  onOut,
}: {
  id: Section['id']
  props: PageProps
  version: string
  onMe: (me: Person) => void
  /** Leaves the settings for the five of today. */
  onToday: () => void
  onOut: () => void
}) {
  switch (id) {
    case 'account':
      return <Account {...props} onMe={onMe} onOut={onOut} />
    case 'appearance':
      return <Appearance {...props} />
    case 'keyboard':
      return <Keyboard {...props} />
    case 'sources':
      return <Sources {...props} />
    case 'rules':
      return <Rules {...props} />
    case 'today':
      return <Today {...props} onToday={onToday} />
    case 'notifications':
      return <Notifications {...props} />
    case 'opentodo':
      return <OpenTodo {...props} />
    case 'services':
      return <Services {...props} />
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
                      onClick={follow(s.id)}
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
          onClick={follow(last.id)}
          className={`flex min-h-[1.875rem] items-center gap-2.5 rounded-control px-2 text-meta ${current === 'about' ? 'bg-selected font-medium text-strong' : 'text-muted hover:bg-hover'}`}
        >
          <Icon name="heart" />
          {last.label}
        </a>
      ) : (
        <p className="text-meta text-faint">
          {words.licenceLine}{' '}
          <a className="underline" href="/settings/about" onClick={follow(last.id)}>
            {last.label}
          </a>
          {version && ` · ${version}`}
        </p>
      )}
    </div>
  )
}
