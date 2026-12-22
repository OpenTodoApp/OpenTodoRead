/** Summary preferences are independent of the interface and remembered on this device. */
export const summaryLanguages = ['original', 'en', 'it', 'uk'] as const
export type SummaryLanguage = (typeof summaryLanguages)[number]
export type SummaryPreference = SummaryLanguage | 'interface'

const key = 'otr.summary-language'

export function isSummaryLanguage(value: string): value is SummaryLanguage {
  return summaryLanguages.some((language) => language === value)
}

export function readSummaryPreference(): SummaryPreference {
  try {
    const value = localStorage.getItem(key) ?? ''
    if (isSummaryLanguage(value)) return value
  } catch {
    // Use the interface language when storage is unavailable.
  }
  return 'interface'
}

export function saveSummaryPreference(value: SummaryPreference) {
  try {
    localStorage.setItem(key, value)
  } catch {
    // The preference remains usable until the page is closed.
  }
}

export function resolveSummaryLanguage(lang: string, preference = readSummaryPreference()): SummaryLanguage {
  if (preference !== 'interface') return preference
  return isSummaryLanguage(lang) && lang !== 'original' ? lang : 'en'
}

const labels = {
  en: {
    language: 'Summary language',
    defaultLanguage: 'Default summary language',
    hint: 'Remembered on this device. You can change it for each article.',
    interface: 'Interface language',
    original: 'Article language',
    regenerate: 'Regenerate',
  },
  it: {
    language: 'Lingua del riassunto',
    defaultLanguage: 'Lingua predefinita del riassunto',
    hint: 'Memorizzata su questo dispositivo. Puoi cambiarla per ogni articolo.',
    interface: 'Lingua dell’interfaccia',
    original: 'Lingua dell’articolo',
    regenerate: 'Rigenera',
  },
  uk: {
    language: 'Мова підсумку',
    defaultLanguage: 'Мова підсумків за замовчуванням',
    hint: 'Зберігається на цьому пристрої. Мову можна змінити для кожної статті.',
    interface: 'Мова інтерфейсу',
    original: 'Мова статті',
    regenerate: 'Створити знову',
  },
}

export function summaryLabels(lang: string) {
  return lang === 'uk' ? labels.uk : lang === 'it' ? labels.it : labels.en
}

export function summaryOptions(lang: string) {
  return [
    { value: 'original' as const, label: summaryLabels(lang).original },
    { value: 'en' as const, label: 'English' },
    { value: 'it' as const, label: 'Italiano' },
    { value: 'uk' as const, label: 'Українська' },
  ]
}
