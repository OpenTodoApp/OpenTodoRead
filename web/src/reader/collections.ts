/** The collection a person means by a name: the one there is, whatever the capitals, or a new one. */
export function sameName(collections: string[], name: string): string {
  const meant = name.trim()
  const low = meant.toLocaleLowerCase()
  return collections.includes(meant) ? meant : (collections.find((c) => c.toLocaleLowerCase() === low) ?? meant)
}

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
