import type { Words } from '../i18n/words'

/** The filters of a search (words.Filter on the server) that the panel offers, as a person writes them. */
type Group = Words['filterGroups'][number]

const same = (a: string, b: string) => a.toLowerCase() === b.toLowerCase()
/** Any filter, also one that the panel does not offer: as the server reads them (internal/words/filter.go). */
const anyFilter = /^-?(kind|tipo|is|stato|minutes|minuti|before|prima|after|dal):\S+$/i
const parts = (typed: string) => typed.match(/\S+/g) ?? []

/** Whether the search has this filter. */
export function hasFilter(typed: string, filter: string): boolean {
  return parts(typed).some((p) => same(p, filter))
}

/** The search with the filter, in place of another of its group; without it, when it was there. */
export function turnFilter(typed: string, group: Group, filter: string): string {
  const rest = parts(typed).filter((p) => !group.options.some(([f]) => same(p, f)))
  return (hasFilter(typed, filter) ? rest : [...rest, filter]).join(' ')
}

/** A search read as a view: its words, and its filters by the names the panel gives them. */
export function readFilters(words: Words, typed: string): { words: string; names: string[] } {
  const options = words.filterGroups.flatMap((g) => g.options)
  const all = parts(typed)
  const names = all.filter((p) => anyFilter.test(p)).map((p) => options.find(([f]) => same(p, f))?.[1] ?? p)
  return { words: all.filter((p) => !anyFilter.test(p)).join(' '), names }
}

/** The name a search gets when it is kept: "Podcasts · Under 15 min"; empty when its words name it. */
export function viewName(words: Words, typed: string): string {
  const { words: rest, names } = readFilters(words, typed)
  return names.length ? [...(rest ? [rest] : []), ...names].join(' · ').slice(0, 80) : ''
}
