import { useState } from 'react'
import type { Words } from '../i18n/words'
import { LINKS } from '../links'
import { Button, Icon, SettingsSection } from '../ui'
import { FeedbackDialog } from './FeedbackDialog'

function Out({ href, children }: { href: string; children: string }) {
  return (
    <a className="ui-btn ui-btn--secondary ui-btn--sm" href={href} target="_blank" rel="noopener noreferrer">
      {children} <Icon name="external-link" size="xs" />
    </a>
  )
}

/** Settings › About, as OpenTodo's AboutSection: the version, where to read, ask and report, and how to support it. */
export function About({ words, version }: { words: Words; version: string }) {
  const [writing, setWriting] = useState(false)
  const support =
    'flex items-center justify-center gap-2 rounded-control px-4 py-2.5 text-body font-semibold focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus'
  return (
    <>
      <SettingsSection title={`${words.name} ${version}`} description={words.licenceLine}>
        <div className="flex flex-wrap gap-2 py-4">
          <Button size="sm" onClick={() => setWriting(true)}>
            <Icon name="messages-square" /> {words.feedback}
          </Button>
          <Out href={LINKS.docs}>{words.docs}</Out>
          <Out href={LINKS.website}>read.open-todo.app</Out>
          <Out href={LINKS.repo}>{words.sourceCode}</Out>
          <Out href={LINKS.issues}>{words.issues}</Out>
          <Out href={LINKS.discord}>{words.joinDiscord}</Out>
          <Out href={LINKS.x}>{words.followX}</Out>
        </div>
      </SettingsSection>
      <SettingsSection title={words.support} description={words.supportLine}>
        <div className="grid gap-2 py-4 sm:grid-cols-2">
          <a
            className={`${support} bg-coffee text-on-coffee hover:brightness-95`}
            href={LINKS.coffee}
            target="_blank"
            rel="noopener noreferrer"
          >
            <Icon name="coffee" /> {words.coffee}
          </a>
          <a
            className={`${support} border border-default bg-surface text-default hover:bg-hover`}
            href={LINKS.sponsors}
            target="_blank"
            rel="noopener noreferrer"
          >
            <Icon name="heart" /> {words.sponsor}
          </a>
        </div>
      </SettingsSection>
      {writing && <FeedbackDialog words={words} version={version} onClose={() => setWriting(false)} />}
    </>
  )
}
