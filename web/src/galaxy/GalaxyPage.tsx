import { useCallback, useEffect, useRef, useState } from 'react'
import { api, Refusal, type Galaxy, type GalaxyStar } from '../api'
import type { Words } from '../i18n/words'
import { HelpLink } from '../help/HelpLink'
import { MenuButton } from '../reader/MenuButton'
import { Icon, Problem } from '../ui'
import { GalaxyView, type Chosen } from './GalaxyView'
import { sameTheme } from './sky'

/** How long what was marked read can be had back. */
const REGRET = 8000
/** How often a map that is being drawn is asked for. */
const AGAIN = 1500

/** What was on the page, for who comes back to it from an article. */
let last: { galaxy: Galaxy; chosen: Chosen; query: string } | null = null
export const forgetGalaxy = () => {
  last = null
}

/** The galaxy at /galaxy: the map from the server, the search in it, and what the person does to its articles. */
export function GalaxyPage({
  words,
  lang,
  onOpenItem,
  onOpenKept,
  onChanged,
  onMenu,
  onOut,
}: {
  words: Words
  lang: string
  onOpenItem: (id: number) => void
  onOpenKept: (id: number) => void
  /** Articles were marked read, or not: the counts beside the sources change. */
  onChanged: () => void
  onMenu: () => void
  onOut: () => void
}) {
  const [galaxy, setGalaxy] = useState<Galaxy | null>(last?.galaxy ?? null)
  const [chosen, setChosen] = useState<Chosen>(last?.chosen ?? { theme: null, star: null })
  const [query, setQuery] = useState(last?.query ?? '')
  const [lit, setLit] = useState<number[] | null>(null)
  const [undo, setUndo] = useState<{ count: number; back: () => void }>()
  const [problem, setProblem] = useState('')
  const on = useRef(true)

  const fail = useCallback(
    (e: unknown) => {
      if (!on.current) return
      if (e instanceof Refusal && e.status === 401) return onOut()
      setProblem(e instanceof Refusal && e.message ? e.message : words.offline)
    },
    [onOut, words.offline],
  )

  useEffect(() => {
    on.current = true
    let timer: ReturnType<typeof setTimeout>
    const load = () =>
      api.galaxy().then((g) => {
        if (!on.current) return
        setProblem('')
        const was = last?.galaxy
        if (was && was.made !== g.made) setChosen((c) => ({ ...c, theme: sameTheme(was, c.theme, g) }))
        setGalaxy(g)
        if (g.state === 'making') timer = setTimeout(load, AGAIN)
      }, fail)
    void load()
    return () => {
      on.current = false
      clearTimeout(timer)
    }
  }, [fail])

  useEffect(() => {
    if (galaxy?.state === 'ready') last = { galaxy, chosen, query }
  }, [galaxy, chosen, query])

  // The search waits for a moment without typing; an answer to earlier words is dropped.
  useEffect(() => {
    const q = query.trim()
    let current = true
    const timer = setTimeout(
      () => {
        if (!q) return setLit(null)
        api.searchGalaxy(q).then((r) => current && setLit(r.stars), fail)
      },
      q ? 250 : 0,
    )
    return () => {
      current = false
      clearTimeout(timer)
    }
  }, [query, fail])

  useEffect(() => {
    if (!undo) return
    const t = setTimeout(() => setUndo(undefined), REGRET)
    return () => clearTimeout(t)
  }, [undo])

  /** Changes stars on the page, and the counts of their themes. */
  function change(ids: Set<number>, to: Partial<GalaxyStar>) {
    setGalaxy((g) => {
      if (!g) return g
      const stars = g.stars.map((s) => (ids.has(s.id) ? { ...s, ...to } : s))
      const themes = g.themes.map((t) => {
        const mine = stars.filter((s) => s.theme === t.id || s.part === t.id)
        return {
          ...t,
          unread: mine.filter((s) => !s.kept && !s.read && !s.later).length,
          kept: mine.filter((s) => s.kept).length,
        }
      })
      return { ...g, stars, themes }
    })
  }

  async function mark(stars: GalaxyStar[], read: boolean) {
    const ids = stars.map((s) => s.id)
    change(new Set(ids), { read })
    setUndo(read ? { count: ids.length, back: () => void mark(stars, false) } : undefined)
    try {
      await api.markItems(ids, read)
      onChanged()
    } catch (e) {
      change(new Set(ids), { read: !read })
      setUndo(undefined)
      fail(e)
    }
  }

  async function keep(s: GalaxyStar) {
    try {
      const { kept } = await api.keep(s.id)
      change(new Set([s.id]), { kept: kept.id })
    } catch (e) {
      fail(e)
    }
  }

  if (!galaxy || galaxy.state !== 'ready')
    return (
      <main
        aria-label={words.galaxy.title}
        className="flex min-h-[70dvh] min-w-0 flex-1 flex-col px-5 pt-[calc(1.5rem+env(safe-area-inset-top))] lg:px-(--page-side) lg:pt-14"
      >
        <header className="flex items-center gap-1">
          <h1 className="page-title">{words.galaxy.title}</h1>
          <HelpLink words={words} page="galaxy" topic={words.galaxy.title} className="mr-auto" />
          <MenuButton words={words} onMenu={onMenu} />
        </header>
        <Problem>{problem}</Problem>
        {galaxy && !problem && (
          <p
            role="status"
            className="m-auto flex max-w-[36ch] text-center flex-col items-center gap-4 text-body text-muted"
          >
            <span className={galaxy.state === 'making' ? 'motion-safe:animate-pulse' : ''}>
              <Icon name="orbit" size="lg" />
            </span>
            {galaxy.state === 'making' ? words.galaxy.making : words.galaxy.few(galaxy.needs ?? 30)}
          </p>
        )}
      </main>
    )
  return (
    <>
      {problem && (
        <div className="fixed top-3 left-1/2 z-overlay -translate-x-1/2">
          <Problem>{problem}</Problem>
        </div>
      )}
      <GalaxyView
        words={words}
        lang={lang}
        galaxy={galaxy}
        chosen={chosen}
        onChosen={setChosen}
        query={query}
        onQuery={(q) => {
          setQuery(q)
          setChosen({ theme: null, star: null })
        }}
        lit={lit}
        undo={undo}
        onOpen={(s) => (s.id > 0 ? onOpenItem(s.id) : onOpenKept(-s.id))}
        onKeep={(s) => void keep(s)}
        onMarkRead={(stars) => void mark(stars, true)}
        onMenu={onMenu}
      />
    </>
  )
}
