import type { Looked, Starter } from '../api'

/** The selections to start from, for the workbench. */
export const starters: Starter[] = [
  'Tecnologia',
  'Scienza',
  'Spazio',
  'Mondo',
  'Arte e design',
  'Libri e idee',
  'Natura e clima',
  'Storia',
  'Cucina',
  'Podcast',
].map((name, n) => ({
  id: `s${n}`,
  name,
  sources: ['Il molo', 'Sterna', 'Quaderni di bordo', 'Fari e lanterne', 'Maree', 'The Quay', 'Lighthouse Notes'].map(
    (title, i) => {
      const siteUrl = `https://${title.toLowerCase().replaceAll(' ', '-')}.example/`
      return { title, url: `${siteUrl}feed-${n}`, siteUrl, lang: i < 5 ? 'it' : 'en', following: i === 1 }
    },
  ),
}))

const at = (title: string, perDay: number, folder = ''): Looked => {
  const siteUrl = `https://${title.toLowerCase().replaceAll(/[^a-z]+/g, '-')}.example/`
  return { address: siteUrl, url: `${siteUrl}feed`, title, siteUrl, folder, perDay, latest: 'Il primo' }
}

/** What a message with ten addresses brings. */
export const found: Looked[] = [
  at('Il molo', 2.1, 'Mare'),
  at('Quaderni di bordo', 0.3, 'Mare'),
  { ...at('Sterna', 1), following: true },
  { address: 'https://www.instagram.com/gabbiano', problem: 'closed_site', network: 'Instagram' },
  at('Fari e lanterne', 0.1),
  { ...at('Maree', 0), waiting: true },
  { address: 'https://porto.example/privato.xml', problem: 'login_wanted' },
  { address: 'https://molo-vecchio.example/', problem: 'unreachable' },
]

/** The file of another reader. */
export const listed: Looked[] = ['Mare', 'Città', ''].flatMap((folder, f) =>
  ['Il molo', 'Sterna', 'Maree', 'Fari e lanterne'].slice(f).map((title) => {
    const url = `https://${title.toLowerCase().replaceAll(' ', '-')}-${f}.example/feed`
    return { address: url, url, title, folder }
  }),
)
