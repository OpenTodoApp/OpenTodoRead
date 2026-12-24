import type { Cited } from '../api'
import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'

/** The AI's answer to a question, above the list, with the articles it cites. */
export function AnswerPanel({
  words,
  asking,
  answer,
  onOpen,
  onClose,
}: {
  words: Words
  asking: boolean
  answer: { question: string; text: string; sources: Cited[] } | null
  onOpen: (c: Cited) => void
  onClose: () => void
}) {
  return (
    <section
      aria-label={words.answer}
      aria-busy={asking}
      className="mx-2 mb-2 rounded-card bg-accent-soft px-4 py-3 text-body text-default"
    >
      {asking ? (
        <p className="flex items-center gap-2 text-muted">
          <Icon name="sparkles" /> {words.thinking}
        </p>
      ) : (
        answer && (
          <>
            <div className="mb-1 flex items-start justify-between gap-2">
              <h2 className="text-meta font-semibold text-muted">{answer.question}</h2>
              <Button
                variant="ghost"
                size="sm"
                className="ui-btn--icon -mt-1 -mr-2"
                aria-label={words.close}
                onClick={onClose}
              >
                <Icon name="x" />
              </Button>
            </div>
            <Answer text={answer.text} sources={answer.sources} onOpen={onOpen} />
            {answer.sources.length > 0 && (
              <ol className="mt-2 flex flex-col gap-0.5 text-meta">
                {answer.sources.map((c) => (
                  <li key={c.n}>
                    <button
                      type="button"
                      className="cursor-pointer text-left text-accent hover:underline"
                      onClick={() => onOpen(c)}
                    >
                      [{c.n}] {c.title}
                    </button>{' '}
                    <span className="text-muted">· {c.source}</span>
                  </li>
                ))}
              </ol>
            )}
          </>
        )
      )}
    </section>
  )
}

/** An answer with its [n] citations as buttons that open the article. */
function Answer({ text, sources, onOpen }: { text: string; sources: Cited[]; onOpen: (c: Cited) => void }) {
  const parts = text.split(/(\[\d{1,2}\])/)
  return (
    <p className="whitespace-pre-line">
      {parts.map((part, i) => {
        const n = /^\[(\d{1,2})\]$/.exec(part)?.[1]
        const c = n ? sources.find((x) => x.n === Number(n)) : undefined
        return c ? (
          <button
            key={i}
            type="button"
            data-tip={c.title}
            className="cursor-pointer text-accent hover:underline"
            onClick={() => onOpen(c)}
          >
            {part}
          </button>
        ) : (
          <span key={i}>{part}</span>
        )
      })}
    </p>
  )
}
