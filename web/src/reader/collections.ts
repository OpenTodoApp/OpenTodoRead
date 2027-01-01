/** A name as the server keeps it: its levels without the spaces around them, and no empty one. */
export const clean = (name: string) =>
  name
    .split('/')
    .map((l) => l.trim().replace(/\s+/g, ' '))
    .filter(Boolean)
    .join('/')

/** The collection a person means by a name: the one there is, whatever the capitals, or a new one. */
export function sameName(collections: string[], name: string): string {
  const meant = clean(name)
  const low = meant.toLocaleLowerCase()
  return collections.includes(meant) ? meant : (collections.find((c) => c.toLocaleLowerCase() === low) ?? meant)
}

const plain = (s: string) => s.normalize('NFD').replace(/\p{M}/gu, '').toLocaleLowerCase()
/** Whether what is written is in a collection's name, whatever the capitals and the accents. */
export const finds = (name: string, written: string) => plain(name).includes(plain(clean(written)))

/** A collection as it is read: its levels one after the other. */
export const levels = (name: string) => name.split('/').join(' › ')

/** Whether something filed under a name is in a collection: in it, or below it. */
export const isIn = (name: string, collection: string) => name === collection || name.startsWith(`${collection}/`)

/** Those with none of the others above them, or those right below one. */
export const below = (collections: string[], of?: string) => {
  const inside = of === undefined ? collections : collections.filter((c) => c !== of && isIn(c, of))
  return inside.filter((c) => !inside.some((o) => o !== c && isIn(c, o)))
}

/** The name of a collection said inside another: only the rest of it when it is below. */
export const nameIn = (name: string, collection?: string) =>
  collection && name.startsWith(`${collection}/`) ? name.slice(collection.length + 1) : name

/** The one a collection is right inside, '' when it is in none. */
export const insideOf = (name: string) => name.slice(0, Math.max(0, name.lastIndexOf('/')))

/** The collections with one of them, and what is in it, moved before or after another beside it. */
export function movedBeside(collections: string[], moved: string, beside: string, after: boolean): string[] {
  const rest = collections.filter((c) => !isIn(c, moved))
  const first = rest.findIndex((c) => isIn(c, beside))
  if (first < 0) return collections
  const at = after ? rest.findLastIndex((c) => isIn(c, beside)) + 1 : first
  return [...rest.slice(0, at), ...collections.filter((c) => isIn(c, moved)), ...rest.slice(at)]
}
