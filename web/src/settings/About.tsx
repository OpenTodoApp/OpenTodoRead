import { useState, type ReactNode } from 'react'
import { inIPhoneApp } from '../appShell'
import type { Words } from '../i18n/words'
import { LINKS } from '../links'
import { Icon, Logo, type IconName } from '../ui'
import { FEEDBACK_EMAIL } from './feedback'
import { FeedbackDialog } from './FeedbackDialog'

/** Settings › About: what Read is and which version runs, then where to find help and the project, and how to support
 * it. Two short lists instead of OpenTodo's row of buttons: each line says where it leads. */
export function About({ words, version }: { words: Words; version: string }) {
  const [writing, setWriting] = useState(false)
  // A version built from the code, not from a release, has no notes to show.
  const release = /^\d+\.\d+\.\d+$/.test(version)
  return (
    <>
      <section aria-label={words.name} className="flex flex-wrap items-center gap-x-5 gap-y-4">
        <span className="flex size-16 shrink-0 items-center justify-center rounded-surface border border-soft bg-surface shadow-2">
          <Logo size={36} />
        </span>
        <div className="min-w-0 flex-1 basis-56">
          <h2 className="flex flex-wrap items-baseline gap-x-2 text-h2 text-strong">
            {words.name}
            <span className="text-body font-normal text-muted tabular-nums">{version}</span>
          </h2>
          <p className="mt-1 text-meta text-muted">
            {words.familyLine}. {words.licenceLine}{' '}
            <a className="text-accent underline" {...out(LINKS.website)}>
              read.open-todo.app
            </a>
          </p>
        </div>
        {release && (
          <a className="ui-btn ui-btn--secondary ui-btn--sm" {...out(`${LINKS.repo}/releases/tag/v${version}`)}>
            <Icon name="sparkles" /> {words.whatsNew}
          </a>
        )}
      </section>

      <div className="grid gap-x-6 gap-y-8 sm:grid-cols-2">
        <Links title={words.helpGroup}>
          {/* Google Play wants a way to reach the people behind a news app, named as such, in the app itself. */}
          <Row icon="mail" label={words.contactUs} line={FEEDBACK_EMAIL} href={LINKS.contact} />
          <Row icon="book-open" label={words.docs} line={words.docsLine} href={LINKS.docs} />
          <Row
            icon="messages-square"
            label={words.feedback}
            line={words.feedbackLine}
            onClick={() => setWriting(true)}
          />
          <Row icon="list-checks" label={words.issues} line={words.issuesLine} href={LINKS.issues} />
        </Links>
        <Links title={words.projectGroup}>
          <Row icon="users" label={words.joinDiscord} line={words.discordLine} href={LINKS.discord} />
          <Row icon="code" label={words.sourceCode} line="GitHub" href={LINKS.repo} />
          <Row icon="x" label={words.followX} line="@opentodoapp" href={LINKS.x} />
        </Links>
      </div>

      {/* Apple takes a link to a donation in an app for a purchase outside its store (guideline 3.1.1). */}
      {!inIPhoneApp() && (
        <section
          aria-labelledby="about-support"
          className="flex flex-wrap items-center gap-x-6 gap-y-4 rounded-card border border-soft bg-surface p-4 max-lg:rounded-phone-card max-lg:border-0"
        >
          <div className="min-w-0 flex-1 basis-60">
            <h2 id="about-support" className="text-body font-semibold text-strong">
              {words.support}
            </h2>
            <p className="mt-1 text-meta text-muted">{words.supportLine}</p>
          </div>
          <div className="flex flex-wrap gap-2 max-sm:w-full max-sm:flex-col">
            <a className="ui-btn ui-btn--md bg-coffee text-on-coffee hover:brightness-95" {...out(LINKS.coffee)}>
              <Icon name="coffee" /> {words.coffee}
            </a>
            <a className="ui-btn ui-btn--secondary ui-btn--md" {...out(LINKS.sponsors)}>
              <Icon name="heart" /> {words.sponsor}
            </a>
          </div>
        </section>
      )}
      {writing && <FeedbackDialog words={words} version={version} onClose={() => setWriting(false)} />}
    </>
  )
}

const out = (href: string) => ({ href, target: '_blank', rel: 'noopener noreferrer' })

function Links({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="min-w-0">
      <h2 className="px-0.5 text-body font-semibold text-strong max-lg:px-1 max-lg:text-meta max-lg:text-muted">
        {title}
      </h2>
      <ul className="mt-3 divide-y divide-soft overflow-hidden rounded-card border border-soft bg-surface max-lg:rounded-phone-card max-lg:border-0">
        {children}
      </ul>
    </section>
  )
}

/** One way out: a page of the web, or something that opens here. */
function Row({
  icon,
  label,
  line,
  href,
  onClick,
}: {
  icon: IconName
  label: string
  line: string
  href?: string
  onClick?: () => void
}) {
  const className =
    'group flex w-full cursor-pointer items-center gap-3 px-4 py-2.5 text-start hover:bg-hover focus-visible:-outline-offset-2'
  const inside = (
    <>
      <span className="text-muted group-hover:text-accent">
        <Icon name={icon} />
      </span>
      <span className="min-w-0 flex-1">
        <span className="block text-body font-medium text-strong">{label}</span>
        <span className="block text-meta text-muted">{line}</span>
      </span>
    </>
  )
  return (
    <li>
      {href ? (
        <a className={className} {...out(href)}>
          {inside}
        </a>
      ) : (
        <button type="button" className={className} onClick={onClick}>
          {inside}
        </button>
      )}
    </li>
  )
}
