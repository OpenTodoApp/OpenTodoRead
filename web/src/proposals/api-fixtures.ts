// The proposals' articles as the API sends them, at a fixed time, for the reader's stories: the screenshots do not
// change from one day to the next.
import type { Edition, EntityCount, Item, LabelCount, Source, Watcher } from '../api'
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
  saved: Boolean(s.saved),
  labels: i === 1 ? ['da rileggere'] : [],
  minutes: s.minutes,
}))

export const article: Item = {
  ...items[0],
  author: 'Francesca Rossi',
  read: true,
  content: body.map((p) => `<p>${p}</p>`).join(''),
  entities: [
    { id: 1, kind: 'org', name: 'Unione Europea' },
    { id: 2, kind: 'place', name: 'Bruxelles' },
    { id: 3, kind: 'topic', name: 'intelligenza artificiale' },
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
  { id: 'w1', name: 'SQLite', words: 'sqlite', new: 3 },
  { id: 'w2', name: 'Rilasci di Go', words: 'go release', new: 1, hook: 'https://ntfy.sh/ada-read' },
  { id: 'w3', name: 'Marte', words: '', entityId: 4, new: 0 },
]
