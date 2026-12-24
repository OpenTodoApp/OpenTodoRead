import { useEffect, useRef, useState } from 'react'
import type { Again, Mark } from '../api'
import type { Words } from '../i18n/words'
import { Button, Icon, Problem } from '../ui'
import { useModal } from '../ui/useModal'
import { AskMe, Asked, isAsked } from './Asked'

/** Going back over a few highlights, one at a time and nothing around: for each, how soon it should come back. It has an
 * end, and leaving before it costs nothing: nobody keeps count of the days. */
export function Sitting({
  words,
  marks,
  onAnswer,
  onAsk,
  onRead,
  onClose,
  problem = '',
}: {
  words: Words
  marks: Mark[]
  onAnswer: (m: Mark, again: Again) => void
  /** Changes what is asked before a highlight is shown. */
  onAsk: (m: Mark, question: string, hide: number[]) => void
  onRead: (keptId: number) => void
  onClose: () => void
  problem?: string
}) {
  const [i, setI] = useState(0)
  const [shown, setShown] = useState(false)
  const [asking, setAsking] = useState(false)
  const dialog = useModal()
  const m = marks[i]
  const covered = !!m && isAsked(m) && !shown
  // The button pressed is gone with the highlight it was about: the focus goes to what took its place, so that the keys
  // go on working and a screen reader says it.
  const page = useRef<HTMLDivElement>(null)
  useEffect(() => {
    if (!asking) page.current?.focus()
  }, [i, covered, asking])

  function answer(again: Again) {
    onAnswer(m, again)
    setI(i + 1)
    setShown(false)
  }

  return (
    <dialog
      ref={dialog}
      aria-label={words.goBackOver}
      onClose={onClose}
      onKeyDown={(e) => {
        if (!m || asking || e.metaKey || e.ctrlKey || e.altKey) return
        if (covered) {
          if (e.key === ' ' && !(e.target instanceof HTMLButtonElement)) {
            e.preventDefault()
            setShown(true)
          }
        } else if (e.key === '1') answer('soon')
        else if (e.key === '2') answer('later')
        else if (e.key === '3') answer('never')
      }}
      className="fixed inset-0 m-0 h-dvh max-h-none w-screen max-w-none flex-col bg-surface text-strong outline-none open:flex"
    >
      <div className="flex items-center justify-between gap-3 px-5 pt-[calc(1rem+env(safe-area-inset-top))] lg:px-10 lg:pt-8">
        <div aria-hidden="true" className="flex gap-1.5">
          {(marks.length > 1 ? marks : []).map((x, n) => (
            <span key={x.id} className={`h-1 w-5 rounded-full ${n <= i ? 'bg-accent' : 'bg-(--ot-line-strong)'}`} />
          ))}
        </div>
        {i > 0 && m && !asking && (
          <Button
            variant="ghost"
            className="ui-btn--icon ms-auto size-11 shrink-0"
            aria-label={words.back}
            onClick={() => {
              setI(i - 1)
              setShown(true)
            }}
          >
            <Icon name="arrow-left" />
          </Button>
        )}
        {m && (
          <Button variant="ghost" className="ui-btn--icon size-11 shrink-0" aria-label={words.close} onClick={onClose}>
            <Icon name="x" />
          </Button>
        )}
      </div>
      <div ref={page} tabIndex={-1} className="flex min-h-0 flex-1 flex-col overflow-y-auto outline-none">
        <div key={m?.id ?? 'end'} className="rise-in mx-auto my-auto w-full max-w-[46rem] px-5 py-6 lg:px-10">
          {!m ? (
            <p className="font-serif text-[1.75rem] leading-tight lg:text-[2.25rem]">{words.thatsAll}</p>
          ) : asking ? (
            <AskMe
              words={words}
              mark={m}
              onClose={() => setAsking(false)}
              onSave={(q, hide) => {
                onAsk(m, q, hide)
                setAsking(false)
              }}
            />
          ) : (
            <figure className="flex flex-col gap-5">
              <Asked words={words} mark={m} covered={covered} />
              {!covered && m.note && (
                <p className="max-w-[52ch] border-s-2 border-highlight ps-3 text-body leading-[1.6] text-default">
                  {m.note}
                </p>
              )}
              <figcaption className="flex flex-wrap items-center gap-x-4 text-body text-muted">
                <button
                  type="button"
                  onClick={() => onRead(m.keptId)}
                  className="min-w-0 cursor-pointer text-left underline decoration-(--ot-line-strong) underline-offset-4 hover:text-strong max-lg:py-2.5"
                >
                  {m.title}
                </button>
                {!covered && (
                  <button
                    type="button"
                    className="cursor-pointer hover:text-strong max-lg:min-h-11"
                    onClick={() => setAsking(true)}
                  >
                    {words.askMe}
                  </button>
                )}
              </figcaption>
            </figure>
          )}
        </div>
      </div>
      <Problem>{problem}</Problem>
      {!asking && (
        <div className="mx-auto flex w-full max-w-[46rem] gap-2 px-5 pb-[calc(1.25rem+env(safe-area-inset-bottom))] lg:px-10 lg:pb-12">
          {!m ? (
            <Button className="max-lg:min-h-12 max-lg:flex-1" onClick={onClose}>
              {words.close}
            </Button>
          ) : covered ? (
            <Button
              variant="primary"

              className="max-lg:min-h-12 max-lg:flex-1"
              onClick={() => setShown(true)}
            >
              {words.showAnswer}
            </Button>
          ) : (
            <>
              <Button className="max-lg:min-h-12 max-lg:flex-1" onClick={() => answer('soon')}>
                {words.soonAgain}
              </Button>
              <Button className="max-lg:min-h-12 max-lg:flex-1" onClick={() => answer('later')}>
                {words.laterAgain}
              </Button>
              <Button variant="ghost" className="max-lg:min-h-12 max-lg:flex-1" onClick={() => answer('never')}>
                {words.neverAgain}
              </Button>
            </>
          )}
        </div>
      )}
    </dialog>
  )
}
