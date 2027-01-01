import type { GalaxyStar, Item } from '../api'

/** How many of the map's articles are asked for at once, as the server says. */
export const LOOKED = 60
/** How many are changed at once at most, as the server says. */
export const MANY = 5000

/** What is kept from elsewhere is not among the sources' articles: the decisions about those are not for it. */
export const decidable = (s: GalaxyStar) => s.id > 0

/** A star as the rest of the app knows an article: what was asked of it, with where it is now. */
export const itemOf = (s: GalaxyStar, known?: Item): Item => ({
  id: s.id,
  sourceId: s.sourceId ?? '',
  source: s.source,
  url: '',
  title: s.title,
  summary: '',
  published: s.published,
  ...known,
  read: !!s.read,
  kept: s.kept,
  labels: s.collections ?? [],
  later: s.later ? (known?.later ?? 'someday') : undefined,
})

/** What a change of an article changes in its star. */
export const starOf = (to: Partial<Item>): Partial<GalaxyStar> => ({
  ...('read' in to && { read: to.read }),
  ...('later' in to && { later: !!to.later }),
  ...('kept' in to && { kept: to.kept }),
  ...(to.labels && { collections: to.labels }),
})
