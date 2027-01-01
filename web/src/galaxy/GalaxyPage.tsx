import { useCallback, useEffect, useRef, useState } from 'react'
import {
  api,
  Refusal,
  type Galaxy,
  type GalaxyStar,
  type Item,
  type Source,
  type SourcesChange,
  type Worlds,
} from '../api'
import { feel } from '../appShell'
import type { Words } from '../i18n/words'
import { HelpLink } from '../help/HelpLink'
import { MenuButton } from '../reader/MenuButton'
import { Icon, Problem } from '../ui'
import { isIn } from '../reader/collections'
import type { Bulk } from '../reader/SelectionBar'
import { changedBy } from '../reader/state'
import { decidable, itemOf, starOf } from './entries'
import { GalaxyView, nothingChosen, type Chosen } from './GalaxyView'
import { sameTheme } from './sky'

/** How long what was done can be taken back. */
const REGRET = 12_000
/** How often a map that is being drawn is asked for. */
const AGAIN = 1500

/** What was on the page, for who comes back to it from an article. */
let last: { galaxy: Galaxy; worlds?: Worlds; sources?: Source[]; chosen: Chosen; query: string } | null = null
export const forgetGalaxy = () => {
  last = null
}

/** What the page is opened for, from elsewhere in the app. */
let wanted: Chosen | null = null
export const lookFor = (what: Partial<Chosen>) => {
  wanted = { ...nothingChosen, ...what }
}

/** The galaxy at /galaxy: the map from the server, the search in it, and what the person does to its articles. */
export function GalaxyPage({
  words,
  lang,
  collections,
  demo = false,
  onOpenItem,
  onOpenKept,
  onList,
  onChanged,
  onPicking,
  followed = '',
  onSubject,
  onStart,
  onMenu,
  onOut,
}: {
  words: Words
  lang: string
  collections: string[]
  demo?: boolean
  onOpenItem: (id: number) => void
  onOpenKept: (id: number) => void
  onList: (by: 'collection' | 'source', id: string) => void
  /** Articles changed: the counts and the collections beside the page do too. */
  onChanged: () => void
  /** The person selects, or not any more: the bar of what to do takes the place of the phone's tabs. */
  onPicking: (on: boolean) => void
  /** Another when sources were followed or left elsewhere in the app. */
  followed?: string
  /** Searches the web for sources on a subject; absent on the demo. */
  onSubject?: (about: string) => void
  /** Opens one of Read's own selections, by its id. */
  onStart?: (id: string) => void
  onMenu: () => void
  onOut: () => void
}) {
  const [galaxy, setGalaxy] = useState<Galaxy | null>(last?.galaxy ?? null)
  const [arriving] = useState(wanted !== null)
  const [chosen, setChosen] = useState<Chosen>(wanted ?? last?.chosen ?? nothingChosen)
  const [query, setQuery] = useState(wanted ? '' : (last?.query ?? ''))
  const [worlds, setWorlds] = useState(last?.worlds)
  const [sources, setSources] = useState(last?.sources)
  const [found, setFound] = useState<number[] | null>(null)
  const [known, setKnown] = useState(new Map<number, Item>())
  const [close, setClose] = useState<{ to: string; stars: GalaxyStar[] }>()
  const [picking, setPicking] = useState<ReadonlySet<number> | null>(null)
  const [undo, setUndo] = useState<{ text: string; back?: () => void }>()
  const [problem, setProblem] = useState('')
  const on = useRef(true)
  const asked = useRef(new Set<number>())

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
    wanted = null
    let timer: ReturnType<typeof setTimeout>
    const load = () =>
      api.galaxy().then((g) => {
        if (!on.current) return
        setProblem('')
        const was = last?.galaxy
        if (was && was.made !== g.made)
          setChosen((c) => {
            if (c.by !== 'theme' || c.group === null) return c
            const same = sameTheme(was, +c.group, g)
            return { ...c, group: same === null ? null : `${same}` }
          })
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
    if (galaxy?.state === 'ready') last = { galaxy, worlds, sources, chosen, query }
  }, [galaxy, worlds, sources, chosen, query])

  /** Reads the map of the sources, and that of the articles again when it was drawn since. */
  const loadWorlds = useCallback(
    async (again = false) => {
      const [w, { sources }] = await Promise.all([api.worlds(lang), api.sources()])
      const g = again || w.made !== last?.galaxy.made ? await api.galaxy() : undefined
      if (!on.current) return
      if (g?.state === 'ready') setGalaxy(g)
      setSources(sources)
      setWorlds(w)
    },
    [lang],
  )
  const bySource = chosen.by === 'source' && galaxy?.state === 'ready'
  useEffect(() => {
    // oxlint-disable-next-line react/set-state-in-effect
    if (bySource) loadWorlds().catch(fail)
  }, [bySource, followed, loadWorlds, fail])

  const choosing = picking !== null
  useEffect(() => {
    if (!choosing) return
    onPicking(true)
    return () => onPicking(false)
  }, [choosing, onPicking])

  // The search waits for a moment without typing; an answer to earlier words is dropped.
  useEffect(() => {
    const q = query.trim()
    let current = true
    const timer = setTimeout(
      () => {
        if (!q) return setFound(null)
        api.searchGalaxy(q).then((r) => current && setFound(r.stars), fail)
      },
      q ? 250 : 0,
    )
    return () => {
      current = false
      clearTimeout(timer)
    }
  }, [query, fail])

  // What is close to the collection looked at. Without an answer there is nothing to suggest, and nothing to say.
  const collection = chosen.by === 'collection' && chosen.group ? chosen.group : ''
  useEffect(() => {
    if (!collection) return
    let current = true
    api.closeTo(collection).then(
      (r) => current && setClose({ to: collection, stars: r.articles }),
      () => {},
    )
    return () => {
      current = false
    }
  }, [collection])

  useEffect(() => {
    if (!undo) return
    const t = setTimeout(() => setUndo(undefined), REGRET)
    return () => clearTimeout(t)
  }, [undo])

  /** Asks once for more of some articles; the map does without what does not come. */
  const look = useCallback((ids: number[]) => {
    const some = ids.filter((id) => !asked.current.has(id))
    if (some.length === 0) return
    some.forEach((id) => asked.current.add(id))
    api.galaxyArticles(some).then(
      ({ items }) => setKnown((k) => new Map([...k, ...items.map((i) => [i.id, i] as const)])),
      () => some.forEach((id) => asked.current.delete(id)),
    )
  }, [])

  /** Changes articles on the page. */
  function patch(ids: ReadonlySet<number>, to: (i: Item) => Partial<Item>) {
    setGalaxy(
      (g) =>
        g && {
          ...g,
          stars: g.stars.map((s) => (ids.has(s.id) ? { ...s, ...starOf(to(itemOf(s, known.get(s.id)))) } : s)),
        },
    )
    setKnown((k) => new Map([...k].map(([id, i]) => [id, ids.has(id) ? { ...i, ...to(i) } : i])))
  }

  /** Makes one change to some articles, which can be taken back for a while. */
  async function change(ids: number[], bulk: Bulk): Promise<boolean> {
    if (!galaxy || ids.length === 0) return false
    setProblem('')
    const those = new Set(ids)
    const stars = new Map(galaxy.stars.filter((s) => those.has(s.id)).map((s) => [s.id, s]))
    const items = new Map([...known].filter(([id]) => those.has(id)))
    try {
      const until = bulk.do === 'later' && bulk.until !== 'someday' ? bulk.until : undefined
      const { changed, kept, undo } = await api.bulk({ ids, ...bulk, until })
      patch(those, (i) => changedBy(bulk, i, kept))
      onChanged()
      feel('success')
      const w = words.many
      if (undo)
        setUndo({
          text: bulk.do === 'label' || bulk.do === 'unlabel' ? w[bulk.do](changed, bulk.label) : w[bulk.do](changed),
          back: () => {
            setUndo(undefined)
            api.undoBulk(undo).then(() => {
              setGalaxy((g) => g && { ...g, stars: g.stars.map((s) => stars.get(s.id) ?? s) })
              setKnown((k) => new Map([...k, ...items]))
              onChanged()
            }, fail)
          },
        })
      return true
    } catch (e) {
      fail(e)
      return false
    }
  }

  /** Makes one change to some sources; what can be put back as it was is. */
  async function changeSources(ids: string[], what: SourcesChange, note: string): Promise<boolean> {
    setProblem('')
    const were = (sources ?? []).filter((s) => ids.includes(s.id))
    try {
      await api.changeSources(ids, what)
      await loadWorlds('unfollow' in what)
      onChanged()
      feel('success')
      const before = (s: Source): SourcesChange | undefined =>
        'folder' in what ? { folder: s.folder } : 'weight' in what ? { weight: s.weight ?? 0 } : undefined
      setUndo({
        text: note,
        back: were.every(before)
          ? async () => {
              setUndo(undefined)
              try {
                for (const s of were) await api.changeSources([s.id], before(s)!)
                await loadWorlds()
                onChanged()
              } catch (e) {
                fail(e)
              }
            }
          : undefined,
      })
      return true
    } catch (e) {
      fail(e)
      return false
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
      {problem && !picking && (
        <div className="fixed top-3 left-1/2 z-overlay -translate-x-1/2">
          <Problem>{problem}</Problem>
        </div>
      )}
      <GalaxyView
        words={words}
        lang={lang}
        galaxy={galaxy}
        worlds={worlds}
        sources={sources}
        chosen={chosen}
        arriving={arriving}
        onChosen={setChosen}
        query={query}
        onQuery={(q) => {
          setQuery(q)
          setChosen((c) => ({ ...c, group: null, trail: [] }))
        }}
        found={found}
        known={known}
        close={
          close?.to === collection ? close.stars.filter((s) => decidable(s) && !filed(galaxy, s.id, collection)) : []
        }
        collections={collections}
        demo={demo}
        undo={undo}
        problem={problem}
        picking={picking}
        onPicking={setPicking}
        onLook={look}
        onOpen={(s) => (s.id > 0 ? onOpenItem(s.id) : onOpenKept(-s.id))}
        onList={onList}
        onChange={change}
        onCopy={(id, to) => {
          patch(new Set([id]), () => to)
          onChanged()
        }}
        onProblem={setProblem}
        onSources={changeSources}
        onSubject={onSubject}
        onStart={onStart}
        onMenu={onMenu}
      />
    </>
  )
}

const filed = (g: Galaxy, id: number, collection: string) =>
  !!g.stars.find((s) => s.id === id)?.collections?.some((c) => isIn(c, collection))
