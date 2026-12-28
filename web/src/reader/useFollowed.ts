import { useCallback, useEffect, useState } from 'react'
import {
  api,
  Refusal,
  type EntityCount,
  type FamilyApp,
  type LabelCount,
  type Pin,
  type Source,
  type Suggestion,
  type Watcher,
} from '../api'

/** What the sidebar lists, read together and again every minute while the app is in view: the sources with their
 * unread counts, the places pinned, the collections, the rules proposed from skipped articles, what is talked about and the watchers. */
export function useFollowed(onOut: () => void) {
  const [sources, setSources] = useState<Source[]>([])
  // Whether the sources were read at least once: before that, none is not an answer.
  const [known, setKnown] = useState(false)
  const [pins, setPins] = useState<Pin[]>([])
  // Until the person pins something, places stand in for the pins.
  const [chosen, setChosen] = useState(false)
  const [labels, setLabels] = useState<LabelCount[]>([])
  const [suggestions, setSuggestions] = useState<Suggestion[]>([])
  const [talked, setTalked] = useState<EntityCount[]>([])
  const [watchers, setWatchers] = useState<Watcher[]>([])
  const [apps, setApps] = useState<FamilyApp[]>([])

  const reload = useCallback(async () => {
    try {
      const [s, l, g, e, w, p, a] = await Promise.all([
        api.sources(),
        api.labels(),
        api.suggestions().catch(() => ({ suggestions: [] })), // they need the server: without a network, none
        api.entities(),
        api.watchers(),
        api.pins(),
        api.yourApps().catch(() => undefined), // away: those already there stay
      ])
      setSources(s.sources)
      setKnown(true)
      setWatchers(w.watchers)
      setLabels(l.labels)
      setPins(p.pins)
      if (a) setApps(a.apps)
      setChosen(p.chosen)
      setSuggestions(g.suggestions)
      setTalked(e.entities.slice(0, 8))
    } catch (e) {
      if (e instanceof Refusal && e.status === 401) onOut()
    }
  }, [onOut])

  useEffect(() => {
    // Reading the server is the external system this effect follows; the state is set when it answers.
    // oxlint-disable-next-line react/set-state-in-effect
    void reload()
    // New articles arrive in the background: look again now and then, while the app is open.
    const t = setInterval(() => document.visibilityState === 'visible' && void reload(), 60_000)
    return () => clearInterval(t)
  }, [reload])

  return {
    sources,
    apps,
    setSources,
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
    reload,
  }
}
