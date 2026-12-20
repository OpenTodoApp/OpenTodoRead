// The proposals' articles as the API sends them, at a fixed time, for the reader's stories: the screenshots do not
// change from one day to the next.
import type { EntityCount, Item, LabelCount, Source } from '../api'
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
