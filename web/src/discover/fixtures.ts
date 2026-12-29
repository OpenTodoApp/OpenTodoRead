import type { FoundSite } from '../api'
import type { Discover } from './useDiscover'

const site = (title: string, at: string, perDay: number, by: string[], description: string, articles: string[]) =>
  ({
    title,
    url: `https://${at}/feed.xml`,
    siteUrl: `https://${at}/`,
    description,
    perDay,
    by,
    articles: articles.map((title) => ({ title })),
  }) as FoundSite

/** Made-up sites about a made-up search, for the stories and the tests. */
export const sites = [
  site(
    'Quanti e quark',
    'quantiequark.example',
    0.3,
    ['scienzafacile.example', 'libriefisica.example', 'orbite.example'],
    'La fisica di tutti i giorni, raccontata con calma da chi la insegna.',
    [],
  ),
  site('La mela di Newton', 'meladinewton.example', 0.14, ['scienzafacile.example'], '', [
    'Perché il cielo di notte è buio',
    'Quanto pesa davvero una nuvola',
  ]),
  site(
    'Osservatorio del mattino: appunti di astronomia e di fisica per chi comincia',
    'osservatoriodelmattino.example',
    1.2,
    [],
    'Notizie dal cielo, esperimenti da fare in cucina e lunghe spiegazioni sulla luce, il tempo e la materia, per chi a scuola non le ha capite e adesso vorrebbe.',
    [],
  ),
  site('Entropia', 'entropia.example', 0.05, ['orbite.example', 'libriefisica.example'], 'Saggi brevi.', []),
]

/** Explore before a search. */
export const notSearched: Discover = {
  about: '',
  sites: [],
  busy: false,
  ask: () => {},
  search: async () => {},
  close: () => {},
  follow: async () => {},
  refuse: () => {},
}
