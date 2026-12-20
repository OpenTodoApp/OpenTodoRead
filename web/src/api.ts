/** The server's API, as the app uses it. Every call is same-origin; the cookie signs in. */

export type Person = { id: string; email: string; name: string; role: 'owner' | 'member'; demo?: boolean }
export type Status = { version: string; demo: boolean; setup: boolean; me?: Person }
export type Source = {
  id: string
  url: string
  name: string
  title: string
  siteUrl: string
  folder: string
  unread: number
  lastFetch?: string
  error?: string
}
export type Item = {
  id: number
  sourceId: string
  source: string
  url: string
  title: string
  author?: string
  summary: string
  content?: string
  published: string
  read: boolean
  saved: boolean
  enclosureUrl?: string
  enclosureType?: string
  minutes?: number
}
export type Show = 'unread' | 'saved' | 'all'

/** A refusal of the server: a code for the app and a sentence for the person. */
export class Refusal extends Error {
  readonly status: number
  readonly code: string
  constructor(status: number, code: string, message: string) {
    super(message)
    this.status = status
    this.code = code
  }
}

async function call<T>(method: string, path: string, body?: unknown, raw?: string): Promise<T> {
  const headers: Record<string, string> = { Accept: 'application/json' }
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  if (raw !== undefined) headers['Content-Type'] = 'text/xml'
  let r: Response
  try {
    r = await fetch(path, { method, headers, body: raw ?? (body === undefined ? undefined : JSON.stringify(body)) })
  } catch {
    throw new Refusal(0, 'offline', '')
  }
  if (r.status === 204) return undefined as T
  const json = (await r.json().catch(() => ({}))) as { error?: { code: string; message: string } }
  if (!r.ok) throw new Refusal(r.status, json.error?.code ?? 'internal', json.error?.message ?? '')
  return json as T
}

export const api = {
  status: () => call<Status>('GET', '/api/v1/status'),
  setup: (code: string, name: string, email: string, password: string) =>
    call<{ me: Person }>('POST', '/api/v1/setup', { code, name, email, password }),
  signIn: (email: string, password: string) => call<{ me: Person }>('POST', '/api/v1/signin', { email, password }),
  signOut: () => call<void>('POST', '/api/v1/signout'),
  demo: () => call<{ me: Person }>('POST', '/api/v1/demo'),
  password: (old: string, next: string) => call<void>('POST', '/api/v1/password', { old, new: next }),
  checkInvite: (secret: string) => call<void>('GET', `/api/v1/invites/${encodeURIComponent(secret)}`),
  join: (invite: string, name: string, email: string, password: string) =>
    call<{ me: Person }>('POST', '/api/v1/join', { invite, name, email, password }),
  invite: () => call<{ link: string; until: string }>('POST', '/api/v1/invites'),
  people: () => call<{ people: Person[] }>('GET', '/api/v1/people'),
  removePerson: (id: string) => call<void>('DELETE', `/api/v1/people/${encodeURIComponent(id)}`),
  sources: () => call<{ sources: Source[] }>('GET', '/api/v1/sources'),
  addSource: (url: string, folder: string) => call<{ source: Source }>('POST', '/api/v1/sources', { url, folder }),
  renameSource: (id: string, name: string, folder: string) =>
    call<void>('PATCH', `/api/v1/sources/${encodeURIComponent(id)}`, { name, folder }),
  removeSource: (id: string) => call<void>('DELETE', `/api/v1/sources/${encodeURIComponent(id)}`),
  refreshSource: (id: string) =>
    call<{ sources: Source[] }>('POST', `/api/v1/sources/${encodeURIComponent(id)}/refresh`),
  items: (p: { show: Show; source?: string; folder?: string; before?: string }) => {
    const q = new URLSearchParams({ show: p.show })
    if (p.source) q.set('source', p.source)
    if (p.folder) q.set('folder', p.folder)
    if (p.before) q.set('before', p.before)
    return call<{ items: Item[]; next?: string }>('GET', `/api/v1/items?${q}`)
  },
  item: (id: number) => call<{ item: Item }>('GET', `/api/v1/items/${id}`),
  setItem: (id: number, state: { read?: boolean; saved?: boolean }) =>
    call<void>('PATCH', `/api/v1/items/${id}`, state),
  markRead: (p: { source?: string; folder?: string; upTo: number }) =>
    call<{ marked: number }>('POST', '/api/v1/items/read', p),
  importOPML: (xml: string) => call<{ added: number; skipped: number }>('POST', '/api/v1/opml', undefined, xml),
}
