import { useState } from 'react'
import { Refusal } from '../api'
import type { Words } from '../i18n/words'

/** Has the server read the web page at an address, or a file: whether it is at it, and why it could not. */
export function useWebPage(words: Words) {
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')
  async function take<T>(ask: () => Promise<T>, done: (answer: T) => void) {
    setBusy(true)
    setProblem('')
    try {
      done(await ask())
    } catch (e) {
      const code = e instanceof Refusal ? e.code : ''
      const why: Record<string, string> = {
        page_address: words.keepPageAddress,
        document_kind: words.fileKind,
        document_locked: words.fileLocked,
        document_broken: words.fileBroken,
        document_apart: words.fileApart,
        too_large: words.fileLarge,
      }
      setProblem(why[code] ?? ((e instanceof Refusal && e.message) || words.offline))
    } finally {
      setBusy(false)
    }
  }
  return { take, busy, problem }
}
