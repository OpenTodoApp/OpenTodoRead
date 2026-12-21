import { useState } from 'react'
import { api, Refusal, type Cited } from '../api'
import type { Words } from '../i18n/words'

export type Answer = { question: string; text: string; sources: Cited[] }

/** A question to the AI about what was read, and its answer with the articles it cites. */
export function useAsk(words: Words, lang: string, onProblem: (text: string) => void) {
  const [answer, setAnswer] = useState<Answer | null>(null)
  const [asking, setAsking] = useState(false)

  async function ask(question: string) {
    if (!question || asking) return
    setAsking(true)
    onProblem('')
    try {
      const r = await api.ask(question, lang)
      setAnswer({ question, text: r.answer, sources: r.sources })
    } catch (err) {
      onProblem(err instanceof Refusal && err.message ? err.message : words.offline)
    } finally {
      setAsking(false)
    }
  }

  return { answer, asking, ask, close: () => setAnswer(null) }
}
