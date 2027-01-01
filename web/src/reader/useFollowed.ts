import { useCallback, useEffect, useRef, useState } from 'react'
import {
  api,
  Refusal,
  type EntityCount,
  type FamilyApp,
  type Front,
  type LabelCount,
  type Pin,
  type ListShow,
  type Source,
  type Suggestion,
  type Watcher,
} from '../api'

/** For how long what was read is not read again, in milliseconds. */
const FRESH = 5_000

/** What the sidebar lists, read together and again every minute while the app is in view: the sources with their
 * unread counts, the places pinned, the collections, the rules proposed from skipped articles, what is talked about, the watchers and the front pages. */
export function useFollowed(onOut: () => void) {
  const [sources, setSources] = useState<Source[]>([])
  /** What the person chose for the lists of their folders. */
  const [shows, setShows] = useState<Record<string, ListShow>>({})
  // Whether the sources were read at least once: before that, none is not an answer.
  const [known, setKnown] = useState(false)
  const [pins, setPins] = useState<Pin[]>([])
  // Until the person pins something, places stand in for the pins.
  const [chosen, setChosen] = useState(false)
  const [labels, setLabels] = useState<LabelCount[]>([])
  const [suggestions, setSuggestions] = useState<Suggestion[]>([])
  const [talked, setTalked] = useState<EntityCount[]>([])
  const [watchers, setWatchers] = useState<Watcher[]>([])
  const [fronts, setFronts] = useState<Front[]>([])
  const [apps, setApps] = useState<FamilyApp[]>([])

  // When the sources were last asked for.
  const asked = useRef(0)

  const reload = useCallback(async () => {
    // Each part is shown when it comes: one that fails does not leave the others as they were.
    const part = <T>(answer: Promise<T>, show: (r: T) => void) =>
      answer.then(show).catch((e) => void (e instanceof Refusal && e.status === 401 && onOut()))
    asked.current = Date.now()
    await Promise.all([
      part(api.sources(), (r) => {
        setSources(r.sources)
        setShows(r.shows ?? {})
        setKnown(true)
      }),
      part(api.labels(), (r) => setLabels(r.labels)),
      // They need the server: without a network, none.
      part(
        api.suggestions().catch(() => ({ suggestions: [] })),
        (r) => setSuggestions(r.suggestions),
      ),
      part(api.entities(), (r) => setTalked(r.entities.slice(0, 8))),
      part(api.watchers(), (r) => setWatchers(r.watchers)),
      part(api.fronts(), (r) => setFronts(r.fronts)),
      part(api.pins(), (r) => {
        setPins(r.pins)
        setChosen(r.chosen)
      }),
      part(api.yourApps(), (r) => setApps(r.apps)),
    ])
  }, [onOut])

  /** Reads the unread counts again, unless they were just read: a list opened now may have what they do not count yet. */
  const recount = useCallback(() => {
    if (Date.now() - asked.current < FRESH) return
    asked.current = Date.now()
    api.sources().then(
      (r) => {
        setSources(r.sources)
        setShows(r.shows ?? {})
      },
      () => {}, // the list says that the server is away
    )
  }, [])

  useEffect(() => {
    // Reading the server is the external system this effect follows; the state is set when it answers.
    // oxlint-disable-next-line react/set-state-in-effect
    void reload()
    // New articles arrive in the background: look again now and then, while the app is open, and as soon as it is seen again.
    const look = (after: number) =>
      document.visibilityState === 'visible' && Date.now() - asked.current >= after && void reload()
    const t = setInterval(() => look(0), 60_000)
    const back = () => look(FRESH)
    document.addEventListener('visibilitychange', back)
    return () => {
      clearInterval(t)
      document.removeEventListener('visibilitychange', back)
    }
  }, [reload])

  return {
    sources,
    apps,
    setSources,
    shows,
    setShows,
    known,
    pins,
    setPins,
    chosen,
    setChosen,
    labels,
    setLabels,
    suggestions,
    setSuggestions,
    talked,
    watchers,
    setWatchers,
    fronts,
    setFronts,
    reload,
    recount,
  }
}
