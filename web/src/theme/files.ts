import type { ThemeDocument } from './kit/theme-kit.js'

/** `nord.opentodo-theme.json`, as OpenTodo names its exports. */
export function themeFileName(name: string): string {
  const slug = name
    .toLowerCase()
    .normalize('NFKD')
    .replace(/[\u0300-\u036f]/g, '')
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-|-$/g, '')
    .slice(0, 60)
  return `${slug || 'theme'}.opentodo-theme.json`
}

/** Gives the person a theme as a file that OpenTodo and Read import. */
export function saveTheme(doc: ThemeDocument): void {
  const url = URL.createObjectURL(new Blob([JSON.stringify(doc, null, 2) + '\n'], { type: 'application/json' }))
  const a = document.createElement('a')
  a.href = url
  a.download = themeFileName(doc.name)
  a.click()
  setTimeout(() => URL.revokeObjectURL(url), 10_000)
}

/** What a text brought: themes to add, or why not. */
export type Found = { docs: ThemeDocument[] } | { problem: Problem }
/** `code` is the kit's; `key` is the part of the theme it is about. */
export type Problem = { code: string; key: string }

const refused = (code: string, path = ''): Found => ({ problem: { code, key: path.split('.').pop() ?? '' } })

/** Reads a theme link's payload, a theme link, or a theme's text. Nothing is asked of any address in it. */
export async function findThemes(from: { payload: string } | { text: string }): Promise<Found> {
  const kit = await import('./kit/theme-kit.js')
  const link = 'payload' in from ? await kit.decodeThemePayload(from.payload) : await kit.decodeThemeLink(from.text)
  if (link?.ok) return { docs: link.docs }
  if (link) return link.code === 'document' ? refused(link.error ?? 'json', link.path) : refused(link.code)
  if (!('text' in from)) return refused('json')
  const r = kit.readTheme(from.text)
  return r.ok ? { docs: [r.doc] } : refused(r.error, r.path)
}
