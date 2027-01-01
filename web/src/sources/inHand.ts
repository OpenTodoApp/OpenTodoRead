/** What a person has in hand where one address goes (sources, "Many sources at once"): one address, several or a file to
 * look at, or neither, which is a subject or a slip. */
export function inHand(text: string): { one?: string; many?: string } {
  const written = text.trim()
  if (!written) return {}
  if (written.startsWith('<')) return { many: written } // a file pasted whole
  const links = new Set(
    (written.match(/\b(?:https?|feeds?|podcast|itpc|pcast|rss):(?:\/\/)?[^\s<>"'()[\]]+/gi) ?? []).map((l) =>
      l.replace(/[.,;:!?]+$/, ''),
    ),
  )
  const parts = written.split(/[\s,;]+/).filter(Boolean)
  const lines = written.split(/\n+/).filter((l) => l.trim())
  const bare = (w: string) => /^@?[\w-]+([.@][\w-]+)*\.[a-z]{2,}(\/\S*)?$/i.test(w.trim())
  if (links.size > 1 || (parts.length > 1 && parts.every((w) => links.has(w) || bare(w)))) return { many: written }
  // A message with addresses on lines of their own: without https://, in the middle of a sentence, a name such as node.js is none.
  const alone = lines.filter((l) =>
    l
      .split(/[\s,;]+/)
      .filter(Boolean)
      .every((w) => links.has(w) || bare(w)),
  )
  if (alone.length > 1) return { many: written }
  if (links.size === 1 && parts.length > 1) return { one: [...links][0] }
  if (
    parts.length === 1 &&
    (/^@|:\/\/|^localhost\b/.test(written) || /[.:]/.test(written) || /^r\/\w+$/.test(written))
  ) {
    return { one: written }
  }
  return {}
}

/** The name that an address of a social network carries, to look for elsewhere. */
export function nameIn(address: string): string {
  const path = address.replace(/^[a-z]+:\/\//i, '').replace(/[?#].*$/, '')
  const parts = path
    .split('/')
    .slice(1)
    .map((p) => p.replace(/^@/, ''))
    .filter(Boolean)
  const kinds =
    /^(in|company|user|users|channel|c|groups|pages|people|p|reel|reels|status|show|episode|artist|school|stories|explore)$/i
  return (parts.find((p) => !kinds.test(p)) ?? '').replaceAll(/[-_.]+/g, ' ').trim()
}
