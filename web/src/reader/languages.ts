/** The languages the AI can write in when one is chosen by name, each by its own name and in the order of the alphabet:
 * those of the server (internal/server/languages.go). */
export const languageNames = {
  id: 'Bahasa Indonesia',
  ca: 'Català',
  cs: 'Čeština',
  da: 'Dansk',
  de: 'Deutsch',
  en: 'English',
  es: 'Español',
  fr: 'Français',
  hr: 'Hrvatski',
  it: 'Italiano',
  hu: 'Magyar',
  nl: 'Nederlands',
  no: 'Norsk',
  pl: 'Polski',
  'pt-BR': 'Português (Brasil)',
  pt: 'Português (Portugal)',
  ro: 'Română',
  sk: 'Slovenčina',
  fi: 'Suomi',
  sv: 'Svenska',
  vi: 'Tiếng Việt',
  tr: 'Türkçe',
  el: 'Ελληνικά',
  bg: 'Български',
  ru: 'Русский',
  uk: 'Українська',
  he: 'עברית',
  ar: 'العربية',
  hi: 'हिन्दी',
  ko: '한국어',
  ja: '日本語',
  zh: '简体中文',
  'zh-TW': '繁體中文',
} as const

export type Language = keyof typeof languageNames

/** What a translation can be in: the language of the app, or one chosen by name. */
export type TranslationChoice = Language | 'interface'

/** What a summary can be in: the article's own language as well. The language of the app gives way to one the person's
 * instructions for summaries name; the others win over them. */
export type SummaryChoice = TranslationChoice | 'original'

const named = Object.keys(languageNames) as Language[]
export const translationChoices: readonly TranslationChoice[] = ['interface', ...named]
export const summaryChoices: readonly SummaryChoice[] = ['interface', 'original', ...named]

/** Whether a language is written from right to left. */
export const rightToLeft = (l: SummaryChoice) => l === 'ar' || l === 'he'

/** A choice remembered on this device. */
function remembered<T extends string>(key: string, choices: readonly T[], otherwise: T) {
  return {
    get(): T {
      try {
        const kept = localStorage.getItem(key)
        return choices.find((c) => c === kept) ?? otherwise
      } catch {
        return otherwise
      }
    },
    set(choice: T) {
      try {
        localStorage.setItem(key, choice)
      } catch {
        // Without storage it starts from the language of the app each time.
      }
    },
  }
}

/** Where every summary starts from. */
export const summaryLanguage = remembered('otr.summary-language', summaryChoices, 'interface')

/** What articles and passages are translated into. */
export const translationLanguage = remembered('otr.translation-language', translationChoices, 'interface')

/** The code to ask the server for, with the app in lang. */
export const translateInto = (lang: string, choice = translationLanguage.get()) =>
  choice === 'interface' ? lang : choice
