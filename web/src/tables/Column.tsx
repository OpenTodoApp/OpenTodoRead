import { useImperativeHandle, useLayoutEffect, useRef, useState, type Ref } from 'react'
import type { NoteHue, Table, TableCard, TableChange } from '../api'
import type { Words } from '../i18n/words'
import { Icon } from '../ui'
import { CardFace } from './CardFace'
import { groupsOf, heard, linkOf, nameOf, newID, onTable, own, short } from './cards'
import type { SpaceHandle } from './Space'

/** The same table as a list, which a phone begins with: its groups one under the other, as they are read, and under each
 * card what it is linked to. */
export function Column({
  ref,
  table,
  words,
  hue,
  selected,
  label,
  onSelect,
  onChange,
  onOpen,
}: {
  ref: Ref<SpaceHandle>
  table: Table
  words: Words
  hue: NoteHue | undefined
  selected: string[]
  label: string
  onSelect: (ids: string[]) => void
  onChange: (change: TableChange, of?: string) => void
  onOpen: (card: TableCard) => void
}) {
  const w = words.tables
  const list = useRef<HTMLDivElement>(null)
  const [writing, setWriting] = useState<string>()
  const [tying, setTying] = useState<string>()
  const cards = onTable(table)
  const groups = groupsOf(table)

  const show = (id: string) =>
    requestAnimationFrame(() =>
      list.current?.querySelector(`[data-card="${id}"]`)?.scrollIntoView({ block: 'center', behavior: 'smooth' }),
    )
  function open(c: TableCard) {
    if (!own(c)) return onOpen(c)
    onSelect([c.id])
    setWriting(c.id)
  }
  useImperativeHandle(ref, () => ({
    see: (ids) => ids?.[0] && show(ids[0]),
    show,
    zoom: () => {},
    at: () => undefined,
    write: (kind) => {
      const id = newID()
      const foot = cards.reduce((y, c) => Math.max(y, c.y), -400)
      const x = cards.length ? Math.min(...cards.map((c) => c.x)) : 0
      onChange(
        {
          cards: [{ id, kind, x, y: foot + 400, z: 1, words: '', off: false, ...(kind === 'note' && hue && { hue }) }],
        },
        `words:${id}`,
      )
      onSelect([id])
      setWriting(id)
      show(id)
    },
    edit: (id) => {
      const c = cards.find((x) => x.id === id)
      if (c) open(c)
    },
    tie: setTying,
    settle: () => {},
    heights: () => ({}),
  }))
  // Left from here, a card that was to be linked is let go.
  useLayoutEffect(() => () => setTying(undefined), [])

  function press(c: TableCard) {
    if (tying) {
      if (tying !== c.id && !linkOf(table.links, tying, c.id)) onChange({ links: [{ from: tying, to: c.id }] })
      setTying(undefined)
      return onSelect([])
    }
    if (selected.includes(c.id)) open(c)
    else onSelect([c.id])
  }
  function written(c: TableCard) {
    setWriting(undefined)
    if (c.words.trim()) return
    onChange({ cards: [{ id: c.id, off: true }] }, `words:${c.id}`)
    onSelect([])
  }
  return (
    <div
      ref={list}
      aria-label={label}
      role="group"
      className="absolute inset-0 overflow-y-auto bg-canvas"
      onClick={(e) => e.target === e.currentTarget && onSelect([])}
    >
      <p
        role="status"
        className={
          tying
            ? 'sticky top-3 z-10 mx-auto mt-3 -mb-3 w-max max-w-[calc(100%-2rem)] rounded-control border border-default bg-pop px-3 py-1.5 text-center text-meta text-default shadow-2'
            : 'sr-only'
        }
      >
        {tying && w.tieTo(short(nameOf(table.cards.find((c) => c.id === tying)!)))}
      </p>
      <div className="mx-auto flex max-w-xl flex-col gap-10 px-5 pt-5 pb-56">
        {groups.map((g) => (
          <ul key={g[0].id} className="flex flex-col gap-3">
            {g.map((c) => {
              const tied = table.links.flatMap((l) => {
                const other = l.from === c.id ? l.to : l.to === c.id ? l.from : undefined
                const to = other && cards.find((x) => x.id === other)
                return to ? [{ to, says: l.says, out: l.from === c.id }] : []
              })
              const on = selected.includes(c.id) || tying === c.id
              const face = (
                <CardFace
                  card={c}
                  words={words}
                  writing={writing === c.id}
                  onWords={(text) => onChange({ cards: [{ id: c.id, words: text }] }, `words:${c.id}`)}
                  onWritten={() => written(c)}
                />
              )
              const look = `block w-full rounded-card text-start ${on ? 'outline-2 outline-offset-2 outline-accent' : ''}`
              return (
                <li key={c.id} data-card={c.id}>
                  {writing === c.id ? (
                    <div className={look}>{face}</div>
                  ) : (
                    <button
                      type="button"
                      aria-pressed={on}
                      aria-label={`${w.kinds[c.kind]}: ${heard(c)}`}
                      onClick={() => press(c)}
                      className={`cursor-pointer ${look}`}
                    >
                      {face}
                    </button>
                  )}
                  {tied.length > 0 && (
                    <ul className="mt-1.5 flex flex-col ps-3">
                      {tied.map(({ to, says, out }) => (
                        <li key={to.id}>
                          <button
                            type="button"
                            onClick={() => show(to.id)}
                            className="flex min-h-8 w-full cursor-pointer items-center gap-2 text-start text-meta text-muted pointer-coarse:min-h-11"
                          >
                            <Icon name="spline" size="xs" />
                            {out && says && <span className="shrink-0 font-medium text-default">{says}</span>}
                            <span className="min-w-0 truncate">{nameOf(to)}</span>
                            {/* On the card the line comes to, the words follow the one they were said of. */}
                            {!out && says && <span className="shrink-0 font-medium text-default">{says}</span>}
                          </button>
                        </li>
                      ))}
                    </ul>
                  )}
                </li>
              )
            })}
          </ul>
        ))}
      </div>
    </div>
  )
}
