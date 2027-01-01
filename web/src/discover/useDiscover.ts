import { inHand } from '../sources/inHand'
import { useCallback, useRef, useState } from 'react'
import { api, Refusal, type FoundSite, type Source } from '../api'

/** A site found, and what the person did with it here. */
export type Proposed = {
  site: FoundSite
  did?: 'following' | 'refused'
  /** The source it became. */
  source?: Source
  problem?: string
}

export type Discovery = {
  /** The subject of the search on the page; empty when there is none. */
  about: string
  sites: Proposed[]
  /** The search still goes on. */
  busy: boolean
  /** The code of what went wrong. */
  problem?: string
  /** The search engine is asked for, or changed. */
  asking?: boolean
}

const none: Discovery = { about: '', sites: [], busy: false }

/** The search for new sites: kept while the app is open, so that coming back to Explore gives it back. */
export function useDiscover(onFollowed: () => void) {
  const [found, setFound] = useState<Discovery>(none)
  const now = useRef<AbortController>(undefined)

  const close = useCallback(() => {
    now.current?.abort()
    setFound(none)
  }, [])

  const search = useCallback(async (about: string) => {
    now.current?.abort()
    const mine = (now.current = new AbortController())
    const mind = (change: (f: Discovery) => Discovery) => !mine.signal.aborted && setFound(change)
    setFound({ about, sites: [], busy: true })
    try {
      const lang = document.documentElement.lang || 'en'
      await api.discover(about, lang, (site) => mind((f) => ({ ...f, sites: [...f.sites, { site }] })), mine.signal)
      mind((f) => ({ ...f, busy: false }))
    } catch (err) {
      const problem = err instanceof Refusal ? err.code : 'offline'
      mind((f) => ({ ...f, busy: false, problem, asking: problem === 'no_engine' }))
    }
  }, [])

  const change = (url: string, to: Partial<Proposed>) =>
    setFound((f) => ({ ...f, sites: f.sites.map((p) => (p.site.url === url ? { ...p, ...to } : p)) }))

  /** Follows a site at once, or, when it is followed from its preview, only says so. */
  async function follow(site: FoundSite, already?: Source) {
    change(site.url, { did: 'following', source: already, problem: undefined })
    if (already) return
    try {
      const { source } = await api.addSource(site.url, '')
      change(site.url, { source })
      onFollowed()
    } catch (err) {
      change(site.url, { did: undefined, problem: err instanceof Refusal ? err.code : 'offline' })
    }
  }

  function refuse(site: FoundSite, back = false) {
    change(site.url, { did: back ? undefined : 'refused' })
    api.refuseSite(site.url, back).catch(() => change(site.url, { did: undefined, problem: 'offline' }))
  }

  const ask = (asking: boolean) => setFound((f) => ({ ...f, asking }))

  return { ...found, ask, search, close, follow, refuse }
}

export type Discover = ReturnType<typeof useDiscover>

/** Whether what a person wrote where an address goes is a subject instead: words, or one without a dot. An account
 * (@name@server) is an address. */
export function isSubject(written: string): boolean {
  const w = written.trim()
  const has = inHand(w)
  return w !== '' && !has.one && !has.many
}
