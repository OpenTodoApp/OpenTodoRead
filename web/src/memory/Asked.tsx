import { useState } from 'react'
import type { Mark } from '../api'
import type { Words } from '../i18n/words'
import { Button, Field } from '../ui'

/** Whether something is asked before a highlight is shown. */
export const isAsked = (m: Mark) => !!m.question || !!m.hide?.length

const QUOTE = 'max-w-[34ch] font-serif text-[1.5rem] leading-[1.35] text-strong lg:text-[2rem]'

/** A highlight as it comes back: whole, or first its question, or first with some of its words covered. */
export function Asked({ words, mark: m, covered }: { words: Words; mark: Mark; covered: boolean }) {
  if (covered && m.question) return <p className={QUOTE}>{m.question}</p>
  const hide = new Set(m.hide)
  return (
    <blockquote className={QUOTE}>
      {m.quote.split(' ').map((w, i) => (
        <span key={i}>
          {i > 0 && ' '}
          {!hide.has(i) ? (
            w
          ) : covered ? (
            <span className="rounded-chip bg-(--ot-line-strong) text-transparent select-none">
              <span className="sr-only">{words.hiddenWord}</span>
              <span aria-hidden="true">{w}</span>
            </span>
          ) : (
            <span className="rounded-chip bg-highlight px-0.5 text-on-highlight">{w}</span>
          )}
        </span>
      ))}
    </blockquote>
  )
}

/** Chooses what to be asked: the words to hide, touched one by one, or a question. */
export function AskMe({
  words,
  mark: m,
  onSave,
  onClose,
}: {
  words: Words
  mark: Mark
  onSave: (question: string, hide: number[]) => void
  onClose: () => void
}) {
  const [hide, setHide] = useState(m.hide ?? [])
  const [question, setQuestion] = useState(m.question ?? '')
  return (
    <form
      className="flex flex-col gap-6"
      onSubmit={(e) => {
        e.preventDefault()
        onSave(question.trim(), hide)
      }}
    >
      <p className="text-body text-muted">{words.askMeHint}</p>
      <div className={QUOTE}>
        {m.quote.split(' ').map((w, i) => {
          const on = hide.includes(i)
          return (
            <span key={i}>
              {i > 0 && ' '}
              <button
                type="button"
                aria-pressed={on}
                onClick={() => setHide(on ? hide.filter((x) => x !== i) : [...hide, i].sort((a, b) => a - b))}
                className={`cursor-pointer rounded-chip px-0.5 ${on ? 'bg-highlight text-on-highlight' : 'hover:bg-hover'}`}
              >
                {w}
              </button>
            </span>
          )
        })}
      </div>
      <Field label={words.question} value={question} onChange={(e) => setQuestion(e.target.value)} maxLength={300} />
      <div className="flex gap-2">
        <Button variant="primary" type="submit" className="max-lg:min-h-12">
          {words.save}
        </Button>
        <Button variant="ghost" className="max-lg:min-h-12" onClick={onClose}>
          {words.cancel}
        </Button>
      </div>
    </form>
  )
}
