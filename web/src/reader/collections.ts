/** The collection a person means by a name: the one there is, whatever the capitals, or a new one. */
export function sameName(collections: string[], name: string): string {
  const meant = name.trim()
  const low = meant.toLocaleLowerCase()
  return collections.includes(meant) ? meant : (collections.find((c) => c.toLocaleLowerCase() === low) ?? meant)
}
