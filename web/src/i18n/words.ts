/** Every word the app shows, in each language it speaks. English is the reference: another language has every key. */
export const en = {
  name: 'OpenTodo Read',
  lead: 'Everything you follow, in one place. The AI does the editing, you do the reading.',
  emptyTitle: 'Nothing to read yet',
  emptyBody: 'Feeds, blogs, newsletters and podcasts arrive in the next version. This server is ready for them.',
  demo: 'Demo: a public preview. Do not store anything personal.',
  version: 'Version',
}

export type Words = typeof en

export const it: Words = {
  name: 'OpenTodo Read',
  lead: "Tutto quello che segui, in un posto solo. L'AI fa la redazione, tu leggi.",
  emptyTitle: 'Ancora niente da leggere',
  emptyBody:
    'Feed, blog, newsletter e podcast arrivano con la prossima versione. Questo server è pronto ad accoglierli.',
  demo: 'Demo: un’anteprima pubblica. Non salvare niente di personale.',
  version: 'Versione',
}

/** The language of the device, when the app speaks it; else English. */
export function wordsFor(languages: readonly string[]): Words {
  for (const l of languages) {
    const base = l.toLowerCase().split('-')[0]
    if (base === 'it') return it
    if (base === 'en') return en
  }
  return en
}
