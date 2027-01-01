import type { Atlas, EntityCount, EntityKind, Item, NameOf, Tie } from '../api'

const all: [string, EntityKind, number][] = [
  ['Italia', 'place', 64],
  ['OpenAI', 'org', 58],
  ['Europa', 'place', 41],
  ['Sam Altman', 'person', 37],
  ['Google', 'org', 33],
  ['Ursula von der Leyen', 'person', 21],
  ['Microsoft', 'org', 19],
  ['Bruxelles', 'place', 17],
  ['Nvidia', 'org', 16],
  ['ChatGPT', '', 15],
  ['Parlamento europeo', 'org', 12],
  ['Milano', 'place', 11],
  ['Jensen Huang', 'person', 9],
  ['Satya Nadella', 'person', 8],
  ['San Francisco', 'place', 8],
  ['Taiwan', 'place', 7],
  ['Codex', '', 6],
  ['Politecnico di Milano', 'org', 5],
]
export const sampleNames: EntityCount[] = all.map(([name, kind, count], i) => ({ id: i + 1, kind, name, count }))

const tie = (a: number, b: number, count: number): Tie => ({ a, b, count })
const ties = [
  tie(2, 4, 30),
  tie(2, 10, 14),
  tie(2, 7, 12),
  tie(3, 6, 15),
  tie(6, 8, 10),
  tie(6, 11, 8),
  tie(8, 11, 7),
  tie(1, 12, 9),
  tie(12, 18, 5),
  tie(1, 3, 11),
  tie(5, 2, 9),
  tie(9, 13, 9),
  tie(9, 16, 6),
  tie(7, 14, 7),
  tie(4, 15, 4),
  tie(10, 17, 5),
  tie(7, 9, 4),
  tie(4, 14, 3),
]
export const sampleAtlas: Atlas = { names: sampleNames, ties, reading: false }

const item = (id: number, source: string, title: string, saying: string): Item & { saying: string } => ({
  id,
  sourceId: `s${id}`,
  source,
  url: `https://example.com/${id}`,
  title,
  summary: '',
  published: `2026-12-${30 - id}T09:00:00Z`,
  read: false,
  minutes: 3 + id,
  labels: [],
  saying,
})

export const sampleName: NameOf = {
  ...sampleNames[3],
  articles: 37,
  kept: 1,
  intro: {
    text: 'Sam Altman, amministratore delegato di OpenAI, ha parlato ieri a Bruxelles davanti al Parlamento europeo.',
    itemId: 1,
    source: 'Il Post',
  },
  beside: [2, 10, 14, 15, 6, 8, 11, 7, 9].map((id, i) => ({ ...sampleNames[id - 1], count: 20 - 2 * i })),
  ties: [
    ...ties,
    ...[2, 10, 14, 15, 6, 8, 11, 7, 9].filter((id) => ![2, 14, 15].includes(id)).map((id, i) => tie(4, id, 9 - i)),
  ],
  marks: [
    {
      id: 1,
      quote: 'Altman dice che il prezzo scenderà di dieci volte ogni anno.',
      at: 0,
      note: 'Confrontare con i dati di Epoch.',
      createdAt: '2026-12-20T09:00:00Z',
      keptId: 9,
      title: 'Quanto costa pensare',
    },
  ],
  memory: [],
  items: [
    item(1, 'Il Post', 'L’Europa e le regole sui modelli', 'Altman ha incontrato von der Leyen per la seconda volta.'),
    item(2, 'Ars Technica', 'Un nuovo accordo con Microsoft', 'Secondo Sam Altman, l’accordo dura fino al 2032.'),
  ],
  sources: [
    { id: 's1', title: 'Il Post', count: 14 },
    { id: 's2', title: 'Ars Technica', count: 9 },
  ],
  like: [{ id: 40, kind: '', name: 'Altman', count: 6 }],
  joined: [{ id: 41, kind: 'person', name: 'Samuel Altman' }],
}
