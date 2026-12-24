import { useState } from 'react'
import { Refusal, type PassageAsk } from '../api'
import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'

export type AskAbout = (ask: PassageAsk) => Promise<string>

/** What the person's AI can say of the words selected: explain them, translate them, or answer a question. The answer
 * goes away with the selection, unless it is kept as the note of a highlight. */
export function AskPassage({
  words,
  quote,
  onAsk,
  onKeep,
  onClose,
}: {
  words: Words
  quote: string
  onAsk: AskAbout
  onKeep: (answer: string) => void
  onClose: () => void
}) {
  const [question, setQuestion] = useState('')
  const [busy, setBusy] = useState(false)
  const [answer, setAnswer] = useState('')
  const [problem, setProblem] = useState('')
  async function ask(what: Omit<PassageAsk, 'quote'>) {
    setBusy(true)
    setProblem('')
    try {
      setAnswer(await onAsk({ quote, ...what }))
    } catch (e) {
      setProblem(e instanceof Refusal && e.message ? e.message : words.offline)
    } finally {
      setBusy(false)
    }
  }
  const close = (
    <Button size="sm" variant="ghost" className="ui-btn--icon" aria-label={words.close} onClick={onClose}>
      <Icon name="x" />
    </Button>
  )
  if (answer)
    return (
      <div className="flex flex-col gap-1 p-1">
        <p role="status" className="max-h-60 overflow-y-auto px-2 pt-1 text-body whitespace-pre-line text-default">
          {answer}
        </p>
        <div className="flex items-center justify-between">
          <Button size="sm" variant="ghost" onClick={() => onKeep(answer)}>
            <Icon name="pencil" size="sm" /> {words.keepAsNote}
          </Button>
          {close}
        </div>
      </div>
    )
  return (
    <div className="flex flex-col gap-1">
      <div className="flex items-center justify-between gap-0.5">
        {busy ? (
          <p role="status" className="flex items-center gap-2 px-2 text-meta text-muted">
            <Icon name="sparkles" size="sm" /> {words.askingAI}
          </p>
        ) : (
          <div className="flex gap-0.5">
            <Button size="sm" variant="ghost" onClick={() => void ask({ do: 'explain' })}>
              {words.explain}
            </Button>
            <Button size="sm" variant="ghost" onClick={() => void ask({ do: 'translate' })}>
              {words.translate}
            </Button>
          </div>
        )}
        {close}
      </div>
      {!busy && (
        <form
          className="flex items-center gap-1 px-1 pb-1"
          onSubmit={(e) => {
            e.preventDefault()
            if (question.trim()) void ask({ do: 'ask', question: question.trim() })
          }}
        >
          <input
            value={question}
            onChange={(e) => setQuestion(e.target.value)}
            aria-label={words.askWords}
            placeholder={words.askWords}
            maxLength={500}
            enterKeyHint="send"
            className="min-w-0 flex-1 rounded-control bg-sunken px-2 py-1.5 text-body outline-none focus-visible:ring-2 focus-visible:ring-focus"
          />
          <Button size="sm" variant="ghost" type="submit" disabled={!question.trim()}>
            {words.ask}
          </Button>
        </form>
      )}
      {problem && (
        <p role="alert" className="px-2 pb-1 text-meta text-danger">
          {problem}
        </p>
      )}
    </div>
  )
}
