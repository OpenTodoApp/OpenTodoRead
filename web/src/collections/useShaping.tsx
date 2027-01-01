import { useEffect, useRef, useState, type ReactNode } from 'react'
import { api, type LabelChanged, type LabelCount } from '../api'
import type { Words } from '../i18n/words'
import { below, insideOf, isIn, levels, movedBeside } from '../reader/collections'
import type { ListAct } from '../reader/ListMenu'
import { EditCollection, JoinCollection, MoveCollection, RemoveCollection, sharedBy } from './EditCollection'

type Doing = { do: 'edit'; at?: string; inside?: string } | { do: 'join' | 'move' | 'remove'; at: string }
/** What was done, which can be taken back for a while. */
type Undo = { text: string; run: () => void; stay: number }

/** Changing the collections themselves, from wherever one is shown: what its menu has, and the dialogs they open. Each
 * change is made at once on the server, and can be taken back. */
export function useShaping({
  words,
  labels,
  setLabels,
  onUndo,
  onMoved,
  onFailed,
}: {
  words: Words
  labels: LabelCount[]
  setLabels: (to: LabelCount[]) => void
  onUndo: (undo: Undo | null) => void
  /** What was in a collection is in another, or in none: what is shown is read again. */
  onMoved: (from: string, to?: string) => void
  onFailed: (e: unknown) => void
}) {
  const [doing, setDoing] = useState<Doing>()
  const names = labels.map((l) => l.label)
  const w = words.shape
  const close = () => setDoing(undefined)
  // Taking a change back comes later, when something else may be shown.
  const moved = useRef(onMoved)
  useEffect(() => {
    moved.current = onMoved
  })

  function done({ label, undo }: LabelChanged, text: string, from: string, to?: string) {
    moved.current(from, to)
    if (!undo) return
    onUndo({
      text,
      stay: 12_000, // it may be about hundreds of articles
      run: () => {
        onUndo(null)
        api.undoBulk(undo).then(() => moved.current(to ?? label, from), onFailed)
      },
    })
  }

  async function rename(from: string, to: string, merge: boolean, hue?: LabelCount['hue'] | '') {
    const r = await api.changeLabel(from, { to, merge, hue })
    done(r, (merge ? w.joined : w.renamed)(levels(from), levels(r.label)), from, r.label)
  }

  /** Puts one inside another; where others read that one, it is asked first. */
  function nest(label: string, inside: string) {
    const to = `${inside}/${label.slice(label.lastIndexOf('/') + 1)}`
    if (names.includes(to) || sharedBy(labels, to, label)) return setDoing({ do: 'edit', at: label, inside })
    rename(label, to, false).catch(onFailed)
  }

  /** Puts one before or after another beside it, at once. */
  function order(label: string, beside: string, after: boolean) {
    const next = movedBeside(names, label, beside, after)
    const was = labels
    setLabels(next.map((n) => labels.find((l) => l.label === n)!))
    api.orderLabels(next).then(
      (r) => setLabels(r.labels),
      (e) => {
        setLabels(was)
        onFailed(e)
      },
    )
  }

  /** Those side by side with one, itself too. */
  const siblings = (label: string) => below(names, names.includes(insideOf(label)) ? insideOf(label) : undefined)

  /** What can be done with a collection, by name; `more` is what the app does with any place, and deleting is last. */
  const acts = (label: string, more: ListAct[] = []): ListAct[] => [
    { icon: 'pencil', label: w.edit, run: () => setDoing({ do: 'edit', at: label }) },
    ...more,
    ...(label.split('/').length < 4
      ? [{ icon: 'plus' as const, label: w.newIn, run: () => setDoing({ do: 'edit', inside: label }) }]
      : []),
    ...(siblings(label).length > 1
      ? [{ icon: 'arrow-up-down' as const, label: w.move, run: () => setDoing({ do: 'move', at: label }) }]
      : []),
    ...(names.some((n) => !isIn(n, label))
      ? [{ icon: 'layers' as const, label: w.join, run: () => setDoing({ do: 'join', at: label }) }]
      : []),
  ]
  const removal = (label: string): ListAct => ({
    icon: 'trash-2',
    label: w.remove,
    apart: true,
    run: () => setDoing({ do: 'remove', at: label }),
  })

  let dialog: ReactNode = null
  if (doing?.do === 'edit')
    dialog = (
      <EditCollection
        words={words}
        labels={labels}
        at={doing.at}
        inside={doing.inside}
        onClose={close}
        onSave={async ({ to, hue, merge }) => {
          const { at } = doing
          const was = labels.find((l) => l.label === at)?.hue ?? ''
          if (!at) await api.makeLabel(to, hue || undefined)
          else if (to !== at) return rename(at, to, merge, hue === was || merge ? undefined : hue)
          else if (hue !== was) await api.changeLabel(at, { hue })
          setLabels((await api.labels()).labels)
        }}
      />
    )
  else if (doing?.do === 'join')
    dialog = (
      <JoinCollection
        words={words}
        labels={labels}
        at={doing.at}
        onClose={close}
        onJoin={(to) => rename(doing.at, to, true)}
      />
    )
  else if (doing?.do === 'move')
    dialog = (
      <MoveCollection
        words={words}
        at={doing.at}
        beside={siblings(doing.at)}
        onClose={close}
        onMove={(to, after) => {
          close()
          order(doing.at, to, after)
        }}
      />
    )
  else if (doing?.do === 'remove')
    dialog = (
      <RemoveCollection
        words={words}
        labels={labels}
        at={doing.at}
        onClose={close}
        onYes={() => {
          close()
          const { at } = doing
          api.removeLabel(at).then((r) => done(r, w.removed(levels(at)), at), onFailed)
        }}
      />
    )
  return { acts, removal, nest, order, make: (inside?: string) => setDoing({ do: 'edit', inside }), dialog }
}
