import { useEffect, useState } from 'react'
import { api, Refusal, type Mark } from '../api'
import type { Words } from '../i18n/words'
import { Problem } from '../ui'
import { Sitting } from './Sitting'

/** How many highlights one goes back over at a time: few enough to always reach the end. */
const FEW = 5

/** A sitting with a few highlights that may come back today, of a category when one is given. */
export function GoBackOver({
  words,
  category,
  onRead,
  onClose,
}: {
  words: Words
  category?: string
  onRead: (keptId: number) => void
  onClose: () => void
}) {
  const [marks, setMarks] = useState<Mark[]>()
  const [problem, setProblem] = useState('')
  const failed = (e: unknown) => setProblem(e instanceof Refusal && e.message ? e.message : words.offline)
  useEffect(() => {
    let gone = false
    api.givenBack(FEW, category).then(
      (r) => !gone && setMarks(r.marks),
      (e: unknown) => !gone && setProblem(e instanceof Refusal && e.message ? e.message : words.offline),
    )
    return () => {
      gone = true
    }
  }, [category, words.offline])

  return (
    <>
      {marks && (
        <Sitting
          words={words}
          marks={marks}
          onAnswer={(m, again) => void api.changeMark(m.id, { again }).catch(failed)}
          onAsk={(m, question, hide) => {
            setMarks(marks.map((x) => (x.id === m.id ? { ...x, question, hide } : x)))
            void api.changeMark(m.id, { question, hide }).catch(failed)
          }}
          onRead={onRead}
          onClose={onClose}
          problem={problem}
        />
      )}
      {!marks && <Problem>{problem}</Problem>}
    </>
  )
}
