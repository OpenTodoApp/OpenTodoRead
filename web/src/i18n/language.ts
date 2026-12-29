import { en, it, type Language, type Words } from './words'

export type LanguagePreference = Language | 'device'
const key = 'otr-interface-language'

export function languagePreference(): LanguagePreference {
  try {
    const value = localStorage.getItem(key)
    if (value === 'en' || value === 'it' || value === 'uk') return value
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

/** Every word of a language. Ukrainian comes in a file of its own, so that who reads in another does not fetch it. */
export async function loadWords(language: Language): Promise<Words> {
  if (language === 'uk') return (await import('./uk')).uk
  return language === 'it' ? it : en
}
