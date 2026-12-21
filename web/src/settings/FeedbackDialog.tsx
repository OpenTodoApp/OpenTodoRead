import { useEffect, useRef, useState } from 'react'
import type { Words } from '../i18n/words'
import { Dialog } from '../reader/Dialog'
import { copyText, Icon } from '../ui'
import { browserName, contextBlock, door, githubUrl, mailtoUrl } from './feedback'

/** "Something isn't working", as OpenTodo's: one text and two doors, a GitHub issue or an email. Below the person's
 * words is what the app knows of itself, to edit or delete. Nothing is sent from here. */
export function FeedbackDialog({ words, version, onClose }: { words: Words; version: string; onClose: () => void }) {
  const box = useRef<HTMLTextAreaElement>(null)
  const [text, setText] = useState(
    () =>
      `\n\n${contextBlock({
        version,
        browser: browserName(navigator.userAgent),
        language: navigator.language,
        offline: !navigator.onLine,
      })}`,
  )
  const [note, setNote] = useState('')
  // Ready to write, above what the app added.
  useEffect(() => {
    box.current?.focus()
    box.current?.setSelectionRange(0, 0)
  }, [])
  const email = door(mailtoUrl, text)
  const github = door(githubUrl(version), text)
  // The link opens by itself; a text it could not carry is copied, to paste there.
  const carry = async (cut: boolean) => {
    if (!cut) return
    const copied = await copyText(text)
    if (!copied) box.current?.select()
    setNote(copied ? words.feedbackCopied : words.feedbackCopy)
  }

  return (
    <Dialog title={words.feedback} words={words} onClose={onClose}>
      <p className="text-body text-default">{words.feedbackBody}</p>
      <textarea
        ref={box}
        aria-label={words.feedbackText}
        className="ui-input resize-y"
        rows={9}
        value={text}
        onChange={(e) => {
          setText(e.target.value)
          setNote('')
        }}
      />
      {note && (
        <p role="status" className="text-meta text-muted">
          {note}
        </p>
      )}
      <div className="flex flex-wrap justify-end gap-2">
        <a className="ui-btn ui-btn--secondary ui-btn--md" href={email.url} onClick={() => void carry(email.cut)}>
          <Icon name="mail" /> {words.feedbackEmail}
        </a>
        <a
          className="ui-btn ui-btn--primary ui-btn--md"
          href={github.url}
          target="_blank"
          rel="noopener noreferrer"
          onClick={() => void carry(github.cut)}
        >
          <Icon name="messages-square" /> {words.feedbackGitHub}
        </a>
      </div>
    </Dialog>
  )
}
