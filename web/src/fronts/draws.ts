import type { Front, FrontDraws } from '../api'
import type { Place } from '../reader/place'

export const noDraws: FrontDraws = {
  about: '',
  words: [],
  except: [],
  sources: [],
  folders: [],
  collections: [],
  either: false,
}

/** A page while it is made or changed: without an id it is a new one. */
export type Drafted = FrontDraws & { id?: string; name: string }

export const hasSubject = (d: FrontDraws) => !!d.about.trim() || d.words.length > 0
export const hasPlaces = (d: FrontDraws) => d.sources.length + d.folders.length + d.collections.length > 0
export const drawn = (d: FrontDraws) => hasSubject(d) || hasPlaces(d)

/** What a page draws from, and nothing else of it. */
export const drawsOf = ({ about, words, except, sources, folders, collections, either }: FrontDraws): FrontDraws => ({
  about,
  words,
  except,
  sources,
  folders,
  collections,
  either: either && (!!about.trim() || words.length > 0) && sources.length + folders.length + collections.length > 0,
})

/** The page that a list would be: of a source, a folder, a collection, who it is about or what is watched. */
export function fromPlace(p: Place, title: string): Drafted | undefined {
  const d: Drafted = { ...noDraws, name: title }
  if (p.source) return { ...d, sources: [p.source] }
  if (p.folder) return { ...d, folders: [p.folder] }
  if (p.label) return { ...d, collections: [p.label] }
  if (p.entity) return { ...d, words: [`"${p.entity.name}"`] }
  if (p.watcher?.words) return { ...d, words: [p.watcher.words] }
  return undefined
}

/** What to look for on the web to feed a page: what it is about, or its words, without the marks of a search. */
export const subjectOf = (f: Front) => f.about || f.words.map((w) => w.replace(/["“”„«»]/g, '')).join(', ')
