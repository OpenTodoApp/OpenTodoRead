import { en, it, languages, type Language, type Words } from './words'

export type LanguagePreference = Language | 'device'
const key = 'otr-interface-language'

export function languagePreference(): LanguagePreference {
  try {
    const value = localStorage.getItem(key)
    const chosen = languages.find((l) => l === value)
    if (chosen) return chosen
  } catch {
    // Reading works even when storage is unavailable.
  }
  return 'device'
}

export function preferredLanguages(device: readonly string[]): readonly string[] {
  const value = languagePreference()
  return value === 'device' ? device : [value]
}

export function saveLanguagePreference(value: LanguagePreference): void {
  if (value === 'device') localStorage.removeItem(key)
  else localStorage.setItem(key, value)
}

/** Every word of a language. Ukrainian and Russian come in files of their own, so that who reads in another does not fetch them. */
export async function loadWords(language: Language): Promise<Words> {
  if (language === 'uk') return (await import('./uk')).uk
  if (language === 'ru') return (await import('./ru')).ru
  return language === 'it' ? it : en
}
