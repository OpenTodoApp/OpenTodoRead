import type { SummaryLanguage } from '../api'

/** What a summary can be asked for in: the language of the app, unless the person's instructions for summaries name
 * another, or one that wins over them. */
export type SummaryChoice = SummaryLanguage | 'interface'

export const summaryChoices: readonly SummaryChoice[] = ['interface', 'original', 'en', 'it', 'uk']

/** Each language by its own name. */
export const languageNames = { en: 'English', it: 'Italiano', uk: 'Українська' }

const key = 'otr.summary-language'

/** The choice a summary starts from, remembered on this device. */
export function summaryDefault(): SummaryChoice {
  try {
    const kept = localStorage.getItem(key)
    return summaryChoices.find((c) => c === kept) ?? 'interface'
  } catch {
    return 'interface'
  }
}

export function setSummaryDefault(choice: SummaryChoice) {
  try {
    localStorage.setItem(key, choice)
  } catch {
    // Without storage every summary starts from the language of the app.
  }
}
