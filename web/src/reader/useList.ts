import { useCallback, useEffect, useState } from 'react'
import { api, Refusal, type Item, type Order, type PickProposal, type Today, type Watcher } from '../api'
import { refreshCopy } from '../offline/copy'
import { reach } from '../offline/reach'
import { withReads } from '../offline/reads'
import type { Words } from '../i18n/words'
import { pace } from './pace'
import { isToday, type Place } from './place'
import { waits } from './state'
import { once } from './versions'

/** Whether a place is the plain list to read, shown five at a time. */
export function isPaced(p: Place): boolean {
  return p.show === 'unread' && !p.month && !p.watcher && !p.label && !p.entity
}

/** The list of a place: its articles, the five in view, the five of today first with what their corrections propose,
 * the row open in place to decide, and the last decision, which can be undone for a while. */
export function useList({
  place,
  five,
  chosen: byChoice,
  words,
  onOut,
  onWatcherSeen,
  onRulesChanged,
  onSaid,
}: {
  place: Place
  /** Whether the lists to read stop every five articles; Today always does. */
  five: boolean
  /** Whether the plain list to read is Today, with its five chosen; else it is every unread article, by date. */
  chosen: boolean
  words: Words
  onOut: () => void
  onWatcherSeen: (w: Watcher) => void
  onRulesChanged: () => Promise<unknown>
  /** The thumb on an article changed: the open article shows it too. */
  onSaid: (id: number, said?: boolean) => void
}) {
  const [items, setItems] = useState<Item[]>([])
  const [next, setNext] = useState<string | undefined>()
  const [order, setOrder] = useState<Order>('newest')
  // The newest article there was when the list was read: marking all read stops there.
  const [upTo, setUpTo] = useState(0)
  // Five at a time: the articles in view.
  const [batch, setBatch] = useState<number[]>([])
  // The five of today, chosen for the person, which come first in the plain list to read.
  const [today, setToday] = useState<Today | null>(null)
  // What the corrections of the five suggest, one at a time.
  const [proposals, setProposals] = useState<PickProposal[]>([])
  const [peek, setPeek] = useState<number | null>(null)
  const [leaving, setLeaving] = useState<Record<number, 'left' | 'right'>>({})
  const [undo, setUndo] = useState<{ text: string; run: () => void; go?: () => void; stay?: number } | null>(null)
  const [problem, setProblem] = useState('')
  const [loaded, setLoaded] = useState(false)
  // Whether the list came from the copy on the device: the server may have a newer one.
  const [copied, setCopied] = useState(false)
  const paced = isPaced(place) && (five || (byChoice && isToday(place)))
  const shown = paced ? items.filter((i) => batch.includes(i.id)) : items

  const load = useCallback(
    async (p: Place) => {
      try {
        const chosen = byChoice && isToday(p)
        const [r, t] = await Promise.all([
          api.items(chosen ? { ...p, order: undefined } : p),
          chosen ? api.today().catch(() => null) : null,
        ])
        setToday(t)
        if (t)
          api.pickProposals().then(
            (x) => setProposals(x?.proposals ?? []),
            () => {},
          )
        const picks = withReads(t?.picks ?? [])
        if (t) refreshCopy() // the five are on the device whole, to read them offline
        const first = picks.map((x) => x.id)
        const others = withReads(r.items).filter((i) => !first.includes(i.id))
        setItems(once([...picks, ...(p.show === 'unread' ? others.filter((i) => !i.read) : others)]))
        setNext(r.next)
        // A list kept on the device before the app was updated does not say them.
        setOrder(r.order ?? 'newest')
        setUpTo(r.upTo ?? 0)
        setBatch(first.length ? first : r.items.slice(0, pace).map((i) => i.id))
        setProblem('')
        // Looking at a watcher: what it found is no longer new.
        const w = p.watcher
        if (w?.new) {
          await api.seeWatcher(w.id)
          onWatcherSeen(w)
        }
      } catch (e) {
        if (e instanceof Refusal && e.status === 401) onOut()
        else setProblem(e instanceof Refusal && e.message ? e.message : words.offline)
      } finally {
        setLoaded(true)
        setCopied(reach() !== 'server')
      }
    },
    [onOut, words, onWatcherSeen, byChoice],
  )

  useEffect(() => {
    // oxlint-disable-next-line react/set-state-in-effect
    void load(place)
  }, [place, load])

  useEffect(() => {
    if (!undo) return
    const t = setTimeout(() => setUndo(null), undo.stay ?? 6000)
    return () => clearTimeout(t)
  }, [undo])

  const reload = () => load(place)

  /** A decision takes the article out of the list it no longer belongs to, and can be undone for a while; go shows
   * where it went. */
  function decided(item: Item, text: string, change: Partial<Item>, back: () => void, go?: () => void) {
    const leaves = place.show === 'unread' && (change.read || change.later)
    const at = items.findIndex((i) => i.id === item.id)
    const after = shown[shown.findIndex((i) => i.id === item.id) + 1]
    if (leaves) {
      // It folds away toward its side, then leaves the list.
      setLeaving((l) => ({ ...l, [item.id]: change.read ? 'left' : 'right' }))
      setTimeout(() => {
        setItems((list) => list.filter((i) => i.id !== item.id))
        setLeaving(({ [item.id]: _, ...rest }) => rest)
      }, 260)
    } else setItems((list) => list.map((i) => (i.id === item.id ? { ...i, ...change } : i)))
    if (peek === item.id) setPeek(leaves && after ? after.id : peek)
    setUndo({
      text,
      go,
      run: () => {
        back()
        if (leaves)
          setItems((list) =>
            at < 0 || list.some((i) => i.id === item.id) ? list : [...list.slice(0, at), item, ...list.slice(at)],
          )
        else setItems((list) => list.map((i) => (i.id === item.id ? item : i)))
        setLeaving(({ [item.id]: _, ...rest }) => rest)
        setUndo(null)
      },
    })
  }

  /** The next page of a list that is not paced. */
  async function more() {
    if (!next) return
    const r = await api.items({ ...place, order, before: next })
    setItems((list) => once([...list, ...r.items]))
    setNext(r.next)
  }

  /** The next five: those not in view now, fetching more when the list has fewer. Says whether there were any. */
  async function nextFive(): Promise<boolean> {
    let list = items
    let cursor = next
    const fresh = (l: Item[]) => l.filter((i) => !batch.includes(i.id) && waits(i))
    const fetch = async (before?: string) => {
      const r = await api.items({ ...place, order, before })
      list = once([...list, ...r.items.filter((i) => !batch.includes(i.id) && !list.some((x) => x.id === i.id))])
      cursor = r.next
    }
    while (fresh(list).length < pace && cursor) await fetch(cursor)
    // The list is over: those that arrived since it was read are looked for from its start.
    if (fresh(list).length < pace) await fetch()
    setItems(list)
    setNext(cursor)
    if (fresh(list).length === 0) return false
    setBatch(
      fresh(list)
        .slice(0, pace)
        .map((i) => i.id),
    )
    setPeek(null)
    return true
  }

  /** Shows a new choice of today first, in place of the old one. */
  function showToday(t: Today) {
    setToday(t)
    const first = t.picks.map((x) => x.id)
    setItems((list) => once([...t.picks, ...list.filter((i) => !first.includes(i.id) && !batch.includes(i.id))]))
    setBatch(first)
  }

  /** More or less like this, on any article: a "less" on one of the five in view gives its place to the next; what
   * they say may make a proposal. */
  async function correct(item: Item, more: boolean) {
    const mark = (said?: boolean) => {
      setItems((list) => list.map((i) => (i.id === item.id ? { ...i, said } : i)))
      onSaid(item.id, said)
    }
    const chosen = batch.includes(item.id) && !!today?.picks.some((p) => p.id === item.id)
    if (item.said === more) {
      // Pressed again: taken back.
      mark(undefined)
      api.uncorrect(item.id).catch(() => setProblem(words.offline))
      return
    }
    try {
      const t = await api.correct(item.id, more)
      mark(more)
      if (more || !chosen) {
        if (today) setToday(t)
      } else {
        setLeaving((l) => ({ ...l, [item.id]: 'left' }))
        setTimeout(() => {
          setLeaving(({ [item.id]: _, ...rest }) => rest)
          showToday(t)
        }, 260)
        setUndo({
          text: words.replaced,
          run: () => {
            onSaid(item.id, undefined)
            setUndo(null)
            void api.uncorrect(item.id).then(reload)
          },
        })
      }
      setProposals((await api.pickProposals())?.proposals ?? [])
    } catch {
      setProblem(words.offline)
    }
  }

  async function answerProposal(p: PickProposal, accept: boolean) {
    setProposals((list) => list.filter((x) => x.key !== p.key))
    try {
      await api.answerPickProposal(p.key, accept)
      if (accept && p.kind === 'rule') await Promise.all([reload(), onRulesChanged()])
    } catch {
      setProblem(words.offline)
    }
  }

  /** Asks for a new choice of today, and shows it first. */
  async function chooseAgain() {
    try {
      showToday(await api.today(true))
      setPeek(null)
    } catch {
      setProblem(words.offline)
    }
  }

  return {
    items,
    setItems,
    shown,
    paced,
    batch,
    today,
    /** Something changed in what waits on a thin day. */
    changeWaiting: (change: (list: Item[]) => Item[]) =>
      setToday((t) => t && { ...t, waiting: t.waiting && change(t.waiting) }),
    proposal: proposals[0] as PickProposal | undefined,
    peek,
    setPeek,
    leaving,
    undo,
    setUndo,
    problem,
    setProblem,
    loaded,
    copied,
    hasMore: !!next,
    order,
    /** The newest article seen, by id. */
    upTo: Math.max(upTo, ...items.map((i) => i.id)),
    reload,
    decided,
    more,
    nextFive,
    correct,
    answerProposal,
    chooseAgain,
  }
}
