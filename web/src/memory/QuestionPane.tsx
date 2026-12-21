import { useCallback, useEffect, useState } from 'react'
import { api, type QuestionPage } from '../api'
import type { Words } from '../i18n/words'
import { NewQuestion, QuestionView } from './QuestionView'

/** The page of a question, or of a new one: it reads and changes it on the server, and says when the list of questions
 * has changed. */
export function QuestionPane({
  words,
  lang,
  id,
  reason,
  onOpened,
  onChanged,
  onBack,
  onOpenKept,
}: {
  words: Words
  lang: string
  /** The question; undefined opens a new one. */
  id?: number
  /** What to say of a failure; it also signs out when the session is over. */
  reason: (e: unknown) => string
  onOpened: (id: number) => void
  onChanged: () => void
  onBack: () => void
  onOpenKept: (id: number) => void
}) {
  const [page, setPage] = useState<QuestionPage>()
  const [problem, setProblem] = useState('')

  const load = useCallback(async () => {
    if (id === undefined) return
    try {
      setPage(await api.question(id))
    } catch (e) {
      setProblem(reason(e))
    }
  }, [id, reason])
  useEffect(() => {
    // Reading the server is the external system this effect follows; the state is set when it answers.
    // oxlint-disable-next-line react/set-state-in-effect
    void load()
  }, [load])

  /** Does something; its answer is the page when it is one, otherwise the page is read again. */
  async function change(work: () => Promise<QuestionPage | void>) {
    try {
      const after = await work()
      if (after) setPage(after)
      else await load()
      setProblem('')
      onChanged()
    } catch (e) {
      setProblem(reason(e))
    }
  }

  if (id === undefined)
    return (
      <NewQuestion
        words={words}
        problem={problem}
        onBack={onBack}
        onOpen={(question) =>
          void api.addQuestion(question).then(
            (p) => {
              onChanged()
              onOpened(p.question.id)
            },
            (e) => setProblem(reason(e)),
          )
        }
      />
    )
  if (!page) return problem ? <p className="p-6 text-body text-muted">{problem}</p> : null
  return (
    <QuestionView
      words={words}
      lang={lang}
      page={page}
      problem={problem}
      onBack={onBack}
      onOpenKept={onOpenKept}
      onReword={(question) => void change(() => api.changeQuestion(id, question))}
      onRemove={() =>
        void api.removeQuestion(id).then(
          () => {
            onChanged()
            onBack()
          },
          (e) => setProblem(reason(e)),
        )
      }
      onThink={(text) => void change(() => api.addStep(id, { text }))}
      onAdd={(keptId, s) => void change(() => api.addStep(id, { keptId, ...s }))}
      onChangeStep={(step, s) => void change(() => api.changeStep(step, s))}
      onRemoveStep={(step) => void change(() => api.removeStep(step))}
    />
  )
}
