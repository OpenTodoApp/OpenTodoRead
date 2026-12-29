/** Whether the title is only the start of the text, as Read names a post that has none: then it need not be read twice. */
export function untitled(title: string, html: string): boolean {
  const bare = (s: string) => s.replace(/\s+/g, '')
  const name = bare(title)
  if (!name) return false
  const text = bare(new DOMParser().parseFromString(html, 'text/html').body.textContent ?? '')
  return name.endsWith('…') ? name.length > 1 && text.startsWith(name.slice(0, -1)) : text === name
}
