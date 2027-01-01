import type { Table, TableCard, TableSeen } from '../api'

// A table for the stories and the tests: what someone with an old house found out about heat pumps.
const from = (source: string, n: number) => ({
  source,
  itemId: n,
  keptId: n,
  url: `https://example.org/${n}`,
  published: '2026-11-06T13:00:00Z',
})
const card = (c: Partial<TableCard> & Pick<TableCard, 'id' | 'kind' | 'x' | 'y'>): TableCard => ({
  z: 1,
  words: '',
  ...c,
})
const drawn = `data:image/svg+xml,${encodeURIComponent(
  '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 320 180"><rect width="320" height="180" fill="steelblue"/><path d="M90 150V90l70-45 70 45v60z" fill="indianred"/><path d="M0 150h320v30H0z" fill="whitesmoke"/><path d="M145 110h30v40h-30z" fill="seagreen"/><circle cx="265" cy="35" r="16" fill="wheat"/></svg>',
)}`

export const sampleTable: Table = {
  id: 'pompa',
  name: 'La pompa di calore in una casa vecchia',
  changed: '2026-12-20T09:30:00Z',
  pageN: 1,
  page: [
    { words: '## Da dove cominciare' },
    { words: 'Prima il sottotetto, poi la pompa: ogni preventivo dà per scontata una casa che tiene il caldo.' },
    { card: 'tetto' },
    { card: 'radiatori-q' },
    { words: 'Il resto lo decidono due numeri.' },
    { card: 'server-q' },
  ],
  cards: [
    card({ id: 'titolo', kind: 'heading', x: 0, y: 0, words: 'Da dove cominciare' }),
    card({
      id: 'comune',
      kind: 'article',
      x: 0,
      y: 68,
      title: 'Il Comune paga una parte del nuovo riscaldamento',
      ...from('La Gazzetta del Porto', 1),
    }),
    card({
      id: 'preventivi',
      kind: 'article',
      x: 368,
      y: 0,
      title: 'I preventivi per una pompa di calore, e come leggerli',
      ...from('La casa calda', 2),
    }),
    card({
      id: 'nota',
      kind: 'note',
      x: 368,
      y: 116,
      z: 2,
      hue: 'yellow',
      words: 'Prima il sottotetto: ogni preventivo dà per scontata una casa che tiene il caldo.',
    }),
    card({
      id: 'server-q',
      kind: 'quote',
      x: 736,
      y: 0,
      markId: 1,
      words: 'non l’ora migliore, ma la settimana peggiore',
      note: 'Chiedere questo numero all’installatore.',
      title: 'Che cosa hanno in comune una pompa di calore e un piccolo server',
      ...from('Sistemi semplici', 3),
    }),
    card({
      id: 'radiatori-q',
      kind: 'quote',
      x: 0,
      y: 340,
      markId: 2,
      words: 'In un giorno freddo, abbassa la caldaia a 45 gradi e aspetta la sera.',
      title: 'Una casa vecchia ha bisogno di radiatori nuovi?',
      ...from('La casa calda', 4),
    }),
    card({
      id: 'tetto',
      kind: 'article',
      x: 392,
      y: 340,
      title: 'Isola il sottotetto prima di comprare qualsiasi cosa',
      ...from('La casa calda', 5),
    }),
    card({
      id: 'rumore',
      kind: 'note',
      x: 392,
      y: 456,
      hue: 'blue',
      words: 'E il rumore al confine, di notte?',
    }),
    card({
      id: 'inverni',
      kind: 'article',
      x: 736,
      y: 300,
      title: 'Tre inverni con una pompa di calore in una casa del 1931',
      picture: drawn,
      ...from('La casa calda', 6),
    }),
  ],
  links: [{ from: 'nota', to: 'tetto', says: 'quindi' }],
  groups: [['titolo', 'comune'], ['preventivi', 'nota', 'tetto', 'rumore'], ['server-q'], ['radiatori-q'], ['inverni']],
}

export const emptyTable: Table = {
  id: 'vuoto',
  name: '',
  changed: '2026-12-20T09:30:00Z',
  pageN: 0,
  page: [],
  cards: [],
  links: [],
  groups: [],
}

const seen = (t: Table, more: Partial<TableSeen> = {}): TableSeen => ({
  id: t.id,
  name: t.name,
  changed: t.changed,
  cards: t.cards.length,
  written: !!t.page.length,
  dots: t.cards.map(({ x, y, kind, hue }) => ({ x, y, kind, hue })),
  ...more,
})
export const sampleTables: TableSeen[] = [
  seen(sampleTable),
  seen({ ...sampleTable, cards: sampleTable.cards.slice(4, 8) }, { id: 'rumori', name: 'Il rumore in città' }),
  seen(
    { ...sampleTable, cards: sampleTable.cards.slice(2, 4) },
    { id: 'due', name: '', about: 'I preventivi per una pompa di calore, e come leggerli' },
  ),
]

/** What a server with these tables answers, to put in place of fetch. What else is asked goes to `other`. */
export function tablesServer(
  table: Table = sampleTable,
  other?: (url: string, init?: RequestInit) => Response | undefined,
) {
  const offers = sampleTable.cards
    .filter((c) => (c.kind === 'article' || c.kind === 'quote') && !table.cards.some((o) => o.id === c.id))
    .map((c) => ({ ...c, id: '', x: 0, y: 0 }))
  return async (input: RequestInfo | URL, init?: RequestInit): Promise<Response> => {
    const url = String(input)
    const said = other?.(url, init)
    if (said) return said
    if (url.includes('/offers')) return Response.json({ cards: offers, near: 0 })
    if (url.endsWith('/tables')) return Response.json({ tables: sampleTables })
    if (init?.method === 'PATCH')
      return Response.json({ pageN: table.pageN + 1, groups: table.groups, changed: table.changed })
    return Response.json(table)
  }
}
