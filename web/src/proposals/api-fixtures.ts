// The proposals' articles as the API sends them, at a fixed time, for the reader's stories: the screenshots do not
// change from one day to the next.
import type { Chosen, Edition, EntityCount, Item, LabelCount, Signal, Source, Today, Watcher } from '../api'
import { body, sources as named, stories, talked as namedTalked } from './fixtures'

/** The stories' now: 20 December 2026, noon UTC. */
export const NOW = Date.UTC(2026, 11, 20, 12, 0)

function published(time: string, i: number): string {
  if (time === 'ieri') return new Date(NOW - (20 + i) * 3_600_000).toISOString()
  const [h, m] = time.split(':').map(Number)
  return new Date(Date.UTC(2026, 11, 20, h, m)).toISOString()
}

export const items: Item[] = stories.map((s, i) => ({
  id: s.id,
  sourceId: `s${named.findIndex((n) => n.name === s.source) + 1}`,
  source: s.source,
  url: 'https://example.com/' + s.id,
  title: s.title,
  summary: s.excerpt,
  published: published(s.time, i),
  read: !s.unread,
  labels: i === 1 ? ['da rileggere'] : [],
  minutes: s.minutes,
}))

export const article: Item = {
  ...items[0],
  author: 'Francesca Rossi',
  read: true,
  content: body.map((p) => `<p>${p}</p>`).join(''),
  entities: [
    { id: 1, kind: 'org', name: 'Unione Europea', others: 3 },
    { id: 2, kind: 'place', name: 'Bruxelles', others: 3 },
    { id: 3, kind: 'topic', name: 'intelligenza artificiale', others: 3 },
  ],
}

export const similar: Item[] = items.slice(3, 6)

export const sources: Source[] = named.map((s, i) => ({
  id: `s${i + 1}`,
  url: '',
  name: s.name,
  title: '',
  siteUrl: '',
  folder: s.folder,
  unread: s.unread,
  every: 0,
  error: i === 5 ? 'the address answered 404' : undefined,
}))

export const labels: LabelCount[] = [
  { label: 'da rileggere', unread: 1 },
  { label: 'lavoro', unread: 3 },
]

export const talked: EntityCount[] = namedTalked.map((t, i) => ({
  id: i + 1,
  kind: i === 1 ? 'topic' : i === 3 ? 'place' : 'org',
  name: t.name,
  count: t.n,
}))

/** The same news from other sources, as the edition shows it under its lead. */
function copy(id: number, source: string, title: string, at: string): Item {
  return {
    ...items[0],
    id,
    sourceId: source,
    source,
    title,
    summary: '',
    published: at,
    minutes: undefined,
    labels: [],
  }
}

export const edition: Edition = {
  since: new Date(NOW - 18 * 3_600_000).toISOString(),
  more: 12,
  stories: [
    {
      story: 1,
      lead: items[0],
      also: [
        copy(101, 'Internazionale', 'Bruxelles mette limiti all’AI in scuole e ospedali', '2026-12-20T10:03:00Z'),
        copy(102, 'Reuters', 'EU agrees curbs on AI in public services', '2026-12-20T08:51:00Z'),
        copy(103, 'Wired Italia', 'Cosa cambia con il nuovo accordo europeo sull’AI', '2026-12-20T11:20:00Z'),
      ],
      sources: 4,
    },
    {
      story: 2,
      lead: items[5],
      also: [copy(104, 'NASA', 'Perseverance finds water-formed rocks in Jezero', items[5].published)],
      sources: 2,
    },
    ...items.slice(1, 5).map((lead) => ({ lead, also: [], sources: 1 })),
  ],
}

/** Watchers: standing questions over what arrives. */
export const watchers: Watcher[] = [
  { id: 'w1', name: 'SQLite', words: 'sqlite', notify: false, new: 3 },
  { id: 'w2', name: 'Rilasci di Go', words: 'go release', notify: true, new: 1, hook: 'https://ntfy.sh/ada-read' },
  { id: 'w3', name: 'Marte', words: '', entityId: 4, notify: false, new: 0 },
]

/** An article as chosen for today, for the first of its signals. */
function chosen(i: number, more: Partial<Item>, ...signals: Signal[]): Chosen {
  const [first] = signals
  return { ...items[i], read: false, labels: [], ...more, why: first.text, reason: first.kind, signals }
}
const hoursAgo = (n: number, weight: number): Signal => ({ kind: 'recent', text: `Uscito ${n} ore fa`, weight })
const taste = (source: string, n: number): Signal => ({
  kind: 'taste',
  text: `Di ${source} apri ${n} articoli su 10`,
  weight: 0.6 * n,
})

/** The five of today, the first of them read, with who comes next. */
export const today: Today = {
  by: 'rules',
  pickedAt: new Date(NOW - 5 * 3_600_000).toISOString(),
  fresh: { articles: 214, sources: 61 },
  picks: [
    chosen(
      0,
      { read: true, covered: 4 },
      { kind: 'covered', text: 'Ne parlano 4 delle tue fonti', weight: 12 },
      hoursAgo(3, 1.9),
    ),
    chosen(2, {}, taste('Quanta Magazine', 10), hoursAgo(4, 1.9)),
    chosen(
      1,
      {},
      { kind: 'echo', text: 'Riprende «SQLite in produzione», che hai conservato', weight: 5 },
      hoursAgo(3, 1.9),
    ),
    chosen(5, { covered: 3 }, { kind: 'covered', text: 'Ne parlano 3 delle tue fonti', weight: 9 }, hoursAgo(25, 1.3)),
    chosen(3, {}, taste('NASA', 6), hoursAgo(5, 1.8)),
  ],
  upcoming: [chosen(4, { byRule: 'Go' }, { kind: 'rule', text: 'Regola: Go', weight: 4 }, hoursAgo(24, 1.3))],
}
