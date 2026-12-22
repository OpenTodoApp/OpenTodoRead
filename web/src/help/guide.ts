import { PAGES, type GuidePage } from './pages'

// The guide's text, from docs/guide in the repository, the same the website shows. It is its own chunk, loaded when
// the first page opens.
const files = import.meta.glob<string>('../../../docs/guide/{*,it/*}.md', {
  query: '?raw',
  import: 'default',
  eager: true,
})

/** A page: its first line is the title, the rest is what it says. */
export function guidePage(page: GuidePage, lang: string): { title: string; body: string } {
  const text = files[`../../../docs/guide/${lang === 'it' ? 'it/' : ''}${page}.md`] ?? ''
  const end = text.indexOf('\n')
  return { title: text.slice(2, end), body: text.slice(end + 1).trim() }
}

/** Where a link of the guide goes: another page of it ("memory.md"), or an address on the web. */
export function guideLink(href: string): { page: GuidePage } | { url: string } | undefined {
  if (href.startsWith('https://')) return { url: href }
  const page = PAGES.find((p) => href === `${p}.md`)
  return page && { page }
}
