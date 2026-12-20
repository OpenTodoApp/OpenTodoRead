import type { Person } from '../api'
import type { Words } from '../i18n/words'

/** What every settings page is given: who is looking, and where to say what happened. */
export type PageProps = {
  words: Words
  me: Person
  demo: boolean
  onNote: (note: string) => void
  onFail: (e: unknown) => void
}
