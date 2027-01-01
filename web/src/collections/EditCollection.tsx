import { useState, type FormEvent } from 'react'
import { Refusal, type LabelCount } from '../api'
import type { Words } from '../i18n/words'
import { clean, insideOf, isIn, levels, nameIn, sameName } from '../reader/collections'
import { Dialog } from '../reader/Dialog'
import { Button, Choices, Field, HUES, Icon, Problem, Select, type Hue } from '../ui'
import { Dot } from './Dot'
import { hueIn } from './hues'

/** What a collection is to be: its whole name, and its colour, '' for that of its name. */
export type Shape = { to: string; hue: Hue | ''; merge: boolean }

/** The shared collection whose readers would have what is in `from` too, once it is called `to`. */
export const sharedBy = (labels: LabelCount[], to: string, from?: string) =>
  labels.find((l) => l.shared && l.label !== from && isIn(to, l.label) && !(from && isIn(from, l.label)))?.label

/** Makes a collection, or changes one: its name, the one it is inside, its colour. The name of another joins the two,
 * and the button says so. */
export function EditCollection({
  words,
  labels,
  at,
  inside = at ? insideOf(at) : '',
  onSave,
  onClose,
}: {
  words: Words
  labels: LabelCount[]
  /** The one to change; a new one without it. */
  at?: string
  /** The one it is in, or goes in. */
  inside?: string
  onSave: (to: Shape) => Promise<unknown>
  onClose: () => void
}) {
  const w = words.shape
  const was = labels.find((l) => l.label === at)
  const [name, setName] = useState(at ? nameIn(at, insideOf(at)) : '')
  const [within, setWithin] = useState(inside)
  const [hue, setHue] = useState<Hue | ''>(was?.hue ?? '')
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')
  const names = labels.map((l) => l.label)
  const others = names.filter((n) => n !== at)
  const typed = clean(name)
  const to = typed && sameName(others, within ? `${within}/${typed}` : typed)
  const there = !!at && others.includes(to)
  const shared = to && sharedBy(labels, to, at)
  // The colour it has when none is chosen: that of the one it is in, or of its name.
  const own = Object.fromEntries(labels.flatMap((l) => (l.hue && l.label !== at ? [[l.label, l.hue]] : [])))
  async function save(e: FormEvent) {
    e.preventDefault()
    if (!to || busy) return
    setBusy(true)
    setProblem('')
    try {
      await onSave({ to, hue, merge: there })
      onClose()
    } catch (err) {
      setProblem(err instanceof Refusal && err.message ? err.message : words.offline)
      setBusy(false)
    }
  }
  return (
    <Dialog title={at ? w.editTitle : words.newLabel} words={words} onClose={onClose}>
      <form onSubmit={save} className="flex flex-col gap-5">
        <Field label={w.name} value={name} onChange={(e) => setName(e.target.value)} maxLength={200} data-focus />
        {(others.length > 0 || within) && (
          <label className="flex flex-col gap-1.5 text-meta font-medium text-default">
            {w.inside}
            <Select value={within} onChange={(e) => setWithin(e.target.value)}>
              <option value="">{w.alone}</option>
              {[...new Set([...others, ...(within ? [within] : [])])]
                .filter((n) => !(at && isIn(n, at)) && n.split('/').length < 4)
                .map((n) => (
                  <option key={n} value={n}>
                    {levels(n)}
                  </option>
                ))}
            </Select>
          </label>
        )}
        <div className="flex flex-col gap-1.5">
          <p className="text-meta font-medium text-default">{words.colour}</p>
          {/* One chosen already goes back, pressed again, to the one it would have by itself. */}
          <Choices
            label={words.colour}
            options={HUES.map((h) => ({ id: h, name: words.hues[h] }))}
            value={hue || hueIn(own, to || at || '·')}
            onChange={(h) => setHue(h === hue ? '' : h)}
            className="-mx-1.5 grid grid-cols-6 justify-items-center gap-1 sm:grid-cols-12"
          >
            {(h, on) => (
              <span className={`rounded-full p-0.5 ${on ? 'ring-2 ring-focus' : ''}`}>
                <span data-hue={h} className="block size-6 rounded-full bg-hue-solid" />
              </span>
            )}
          </Choices>
        </div>
        {there && <p className="text-meta text-muted">{w.joinBody(levels(to))}</p>}
        {shared && <SharedToo>{w.shared(levels(shared))}</SharedToo>}
        <Problem>{problem}</Problem>
        <div className="flex justify-end gap-2">
          <Button onClick={onClose}>{words.cancel}</Button>
          <Button variant="primary" type="submit" disabled={!to || busy}>
            <span className="truncate">{there ? w.joinTo(levels(to)) : at ? words.save : words.add}</span>
          </Button>
        </div>
      </form>
    </Dialog>
  )
}

function SharedToo({ children }: { children: string }) {
  return (
    <p className="flex items-start gap-2 text-meta text-default">
      <Icon name="share-2" size="sm" className="mt-px shrink-0 text-muted" /> {children}
    </p>
  )
}

/** Joins a collection to another, chosen here: what is in both is in that one. */
export function JoinCollection({
  words,
  labels,
  at,
  onJoin,
  onClose,
}: {
  words: Words
  labels: LabelCount[]
  at: string
  onJoin: (to: string) => Promise<unknown>
  onClose: () => void
}) {
  const w = words.shape
  const others = labels.map((l) => l.label).filter((n) => !isIn(n, at))
  const [to, setTo] = useState(others[0] ?? '')
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')
  const shared = sharedBy(labels, to, at)
  async function join() {
    setBusy(true)
    try {
      await onJoin(to)
      onClose()
    } catch (err) {
      setProblem(err instanceof Refusal && err.message ? err.message : words.offline)
      setBusy(false)
    }
  }
  return (
    <Dialog title={levels(at)} words={words} onClose={onClose}>
      <label className="flex flex-col gap-1.5 text-meta font-medium text-default">
        {w.join}
        <Select value={to} onChange={(e) => setTo(e.target.value)} data-focus>
          {others.map((n) => (
            <option key={n} value={n}>
              {levels(n)}
            </option>
          ))}
        </Select>
      </label>
      <p className="text-meta text-muted">{w.joinBody(levels(to))}</p>
      {shared && <SharedToo>{w.shared(levels(shared))}</SharedToo>}
      <Problem>{problem}</Problem>
      <div className="flex justify-end gap-2">
        <Button onClick={onClose}>{words.cancel}</Button>
        <Button variant="primary" disabled={!to || busy} onClick={() => void join()}>
          <span className="truncate">{w.joinTo(levels(to))}</span>
        </Button>
      </div>
    </Dialog>
  )
}

/** Where a collection goes among those beside it: before the one chosen, or at the end. */
export function MoveCollection({
  words,
  at,
  beside,
  onMove,
  onClose,
}: {
  words: Words
  at: string
  beside: string[]
  /** Before one of them, or after the last. */
  onMove: (to: string, after: boolean) => void
  onClose: () => void
}) {
  const next = beside[beside.indexOf(at) + 1]
  const row = (key: string, label: string, run: () => void) => (
    <li key={key}>
      <button
        type="button"
        onClick={run}
        className="flex min-h-10 w-full cursor-pointer items-center gap-3 rounded-control px-2 text-start text-body text-default hover:bg-hover max-lg:min-h-11 pointer-coarse:min-h-11"
      >
        {key ? <Dot of={key} /> : <Icon name="arrow-down" size="xs" className="-mx-0.5 text-muted" />}
        <span className="min-w-0 truncate">{label}</span>
      </button>
    </li>
  )
  return (
    <Dialog title={levels(at)} words={words} onClose={onClose} sheet>
      <div>
        <h3 className="text-meta font-semibold text-muted">{words.shape.before}</h3>
        <ul className="-mx-2 mt-1 max-h-[55dvh] overflow-y-auto">
          {beside
            .filter((n) => n !== at && n !== next)
            .map((n) => row(n, levels(nameIn(n, insideOf(at))), () => onMove(n, false)))}
          {next && row('', words.shape.last, () => onMove(beside.at(-1)!, true))}
        </ul>
      </div>
    </Dialog>
  )
}

/** Asks before a collection goes, and says that what is in it stays. */
export function RemoveCollection({
  words,
  labels,
  at,
  onYes,
  onClose,
}: {
  words: Words
  labels: LabelCount[]
  at: string
  onYes: () => void
  onClose: () => void
}) {
  const w = words.shape
  const below = labels.some((l) => l.label !== at && isIn(l.label, at))
  return (
    <Dialog title={w.removeAsk(levels(at))} words={words} onClose={onClose}>
      <p className="text-body text-default">{below ? w.removeBelow : w.removeBody}</p>
      <div className="flex justify-end gap-2">
        <Button onClick={onClose}>{words.cancel}</Button>
        <Button variant="danger" onClick={onYes}>
          {w.remove}
        </Button>
      </div>
    </Dialog>
  )
}
