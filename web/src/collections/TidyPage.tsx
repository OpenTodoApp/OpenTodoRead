import { useCallback, useEffect, useRef, useState } from 'react'
import { api, type Loose, type Tidy, type TidyGroup } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { clean, levels, sameName } from '../reader/collections'
import { CollectMenu } from '../reader/DecideMenus'
import { Dialog } from '../reader/Dialog'
import { MenuButton } from '../reader/MenuButton'
import { Button, Icon, Problem } from '../ui'
import { Dot } from './Dot'

/** How many things of a group show before all of them are asked for. */
const FEW = 8
/** What moves up after a press is not pressed by the second click of the same hand. */
const SETTLES = 600

const keyOf = (t: Loose) => (t.id ? `i${t.id}` : `k${t.kept}`)
/** They are named as a bulk change names them: an article by its id, what is none by its own among those kept. */
const named = (things: Loose[]) => ({
  ids: things.flatMap((t) => t.id ?? []),
  kept: things.flatMap((t) => (!t.id && t.kept) || []),
})

/** What is to be filed where. */
type Filing = { things: Loose[]; label: string }

/** All that was kept or put off and never filed, in groups that belong together: a press puts a group where it belongs,
 * and another takes that back. */
export function TidyPage({
  words,
  onDone,
  ...rest
}: {
  words: Words
  collections: string[]
  /** What was filed, to say it, with how to take it back. */
  onDone: (text: string, back: () => Promise<void>) => void
  onOpen: (thing: Loose) => void
  onBack: () => void
  onMenu: () => void
}) {
  const [tidy, setTidy] = useState<Tidy>()
  const [problem, setProblem] = useState('')
  const load = useCallback(
    () =>
      api.tidy().then(
        (t) => {
          setTidy(t)
          setProblem('')
        },
        () => setProblem(words.offline),
      ),
    [words.offline],
  )
  useEffect(() => void load(), [load])
  async function file(all: Filing[]) {
    const undos: string[] = []
    let n = 0
    const done = new Set<string>()
    try {
      for (const { things, label } of all) {
        const r = await api.bulk({ ...named(things), do: 'label', label })
        n += r.changed
        if (r.undo) undos.unshift(r.undo) // the last first
        things.forEach((t) => done.add(keyOf(t)))
      }
      setProblem('')
    } catch {
      setProblem(words.offline)
    }
    if (!done.size) return
    const left = (things: Loose[]) => things.filter((t) => !done.has(keyOf(t)))
    setTidy(
      (t) =>
        t && {
          groups: t.groups.flatMap((g) => (left(g.things).length ? [{ ...g, things: left(g.things) }] : [])),
          rest: left(t.rest),
        },
    )
    const w = words.loose
    onDone(all.length === 1 ? w.filed(n, levels(all[0].label)) : w.filedAll(n), async () => {
      for (const u of undos) await api.undoBulk(u)
      await load()
    })
  }
  return <TidyView words={words} tidy={tidy} problem={problem} onFile={file} {...rest} />
}

export function TidyView({
  words,
  tidy,
  collections,
  problem,
  onFile,
  onOpen,
  onBack,
  onMenu,
}: {
  words: Words
  /** Undefined until it is known. */
  tidy?: Tidy
  collections: string[]
  problem?: string
  onFile: (all: Filing[]) => Promise<void>
  onOpen: (thing: Loose) => void
  onBack: () => void
  onMenu: () => void
}) {
  const w = words.loose
  const [busy, setBusy] = useState(false)
  // What the person let go of, or chose among those alone, and the names they gave to the new ones.
  const [turned, setTurned] = useState<ReadonlySet<string>>(new Set())
  const [names, setNames] = useState<Record<string, string>>({})
  const turn = (t: Loose) =>
    setTurned((s) => {
      const next = new Set(s)
      if (!next.delete(keyOf(t))) next.add(keyOf(t))
      return next
    })
  const first = (g: TidyGroup) => keyOf(g.things[0])
  const groups = tidy?.groups.map((g) => ({
    ...g,
    id: g.new ? `new:${g.label || first(g)}` : g.label,
    chosen: g.things.filter((t) => !turned.has(keyOf(t))),
  }))
  const nameOf = (g: TidyGroup & { id: string }) => (g.new ? sameName(collections, names[g.id] ?? g.label) : g.label)
  const ready = (groups ?? []).filter((g) => g.chosen.length > 0 && clean(nameOf(g)))
  const settled = useRef(0)
  async function run(all: Filing[]) {
    if (Date.now() < settled.current) return
    setBusy(true)
    await onFile(all)
    settled.current = Date.now() + SETTLES
    setBusy(false)
  }
  const nothing = tidy && tidy.groups.length + tidy.rest.length === 0
  return (
    <main aria-label={w.title} className="min-w-0 flex-1 bg-surface lg:min-h-0 lg:overflow-y-auto">
      <div className="page pb-16">
        <Button variant="ghost" className="-ms-3 max-lg:min-h-11" onClick={onBack}>
          <Icon name="arrow-left" /> {words.labels}
        </Button>
        <header className="mt-2 flex items-center gap-1">
          <h1 className="page-title">{w.title}</h1>
          <HelpLink words={words} page="collections" topic={w.title} className="me-auto" />
          {ready.length > 1 && (
            <Button
              disabled={busy}
              className="max-lg:min-h-11"
              onClick={() => void run(ready.map((g) => ({ things: g.chosen, label: nameOf(g) })))}
            >
              {w.all}
            </Button>
          )}
          <MenuButton words={words} onMenu={onMenu} />
        </header>
        <Problem>{problem}</Problem>
        {nothing && (
          <div className="mt-12 max-w-md">
            <p className="part-title">{w.done}</p>
            <p className="mt-2 text-body text-muted">{w.doneBody}</p>
          </div>
        )}
        <div className="mt-8 flex flex-col gap-10">
          {groups?.map((g) => (
            <Group
              key={g.id}
              words={words}
              label={nameOf(g)}
              name={g.new ? (names[g.id] ?? g.label) : undefined}
              onName={(name) => setNames((n) => ({ ...n, [g.id]: name }))}
              things={g.things}
              isOn={(t) => !turned.has(keyOf(t))}
              collections={collections}
              busy={busy}
              onTurn={turn}
              onOpen={onOpen}
              onFile={(things, label) => run([{ things, label }])}
            />
          ))}
          {!!tidy?.rest.length && (
            <Group
              words={words}
              things={tidy.rest}
              isOn={(t) => turned.has(keyOf(t))}
              collections={collections}
              busy={busy}
              onTurn={turn}
              onOpen={onOpen}
              onFile={(things, label) => run([{ things, label }])}
            />
          )}
        </div>
      </div>
    </main>
  )
}

/** Things that go together: the collection they go in, or the name of a new one, and a tick on each that goes. Those that
 * are alone have no collection: the person chooses some, and where. */
function Group({
  words,
  label,
  name,
  onName,
  things,
  isOn,
  collections,
  busy,
  onTurn,
  onOpen,
  onFile,
}: {
  words: Words
  label?: string
  /** What the new collection is called, as it is written. */
  name?: string
  onName?: (name: string) => void
  things: Loose[]
  isOn: (t: Loose) => boolean
  collections: string[]
  busy: boolean
  onTurn: (t: Loose) => void
  onOpen: (t: Loose) => void
  /** Those chosen among the ones in sight: nothing is filed unseen. */
  onFile: (things: Loose[], label: string) => Promise<void>
}) {
  const w = words.loose
  const [all, setAll] = useState(false)
  const [elsewhere, setElsewhere] = useState(false)
  const shown = all ? things : things.slice(0, FEW)
  const chosen = shown.filter(isOn)
  const off = busy || chosen.length === 0
  // It is made by the press, unless it was given the name of one there is.
  const isNew = name !== undefined && !collections.includes(label ?? '')
  const title = label === undefined ? w.alone : name === undefined ? levels(label) : name || w.newName
  return (
    <section aria-label={title}>
      <div className="flex min-h-11 items-center gap-2 border-b border-default pb-2">
        {label !== undefined && <Dot of={label} className="mx-0.5" />}
        {name === undefined ? (
          <h2 className="me-auto min-w-0 truncate part-title">{title}</h2>
        ) : (
          <h2 className="me-auto min-w-0 flex-1">
            <input
              value={name}
              onChange={(e) => onName?.(e.target.value)}
              aria-label={w.newName}
              placeholder={words.shape.name}
              maxLength={200}
              className="-mx-2 w-full rounded-control bg-transparent px-2 py-1 part-title outline-none placeholder:font-normal placeholder:text-muted hover:bg-sunken focus:bg-sunken focus:ring-2 focus:ring-focus/30"
            />
          </h2>
        )}
        {label !== undefined && (
          <Button
            variant="ghost"
            size="sm"
            className="ui-btn--icon max-lg:size-11"
            aria-label={w.elsewhere}
            aria-haspopup="dialog"
            disabled={off}
            onClick={() => setElsewhere(true)}
          >
            <Icon name="ellipsis" />
          </Button>
        )}
        <Button
          size="sm"
          className="max-lg:min-h-11"
          disabled={off || (label !== undefined && !clean(label))}
          aria-label={label ? (isNew ? w.makeOf : w.hereIn)(levels(label)) : undefined}
          aria-haspopup={label === undefined ? 'dialog' : undefined}
          onClick={() => (label === undefined ? setElsewhere(true) : void onFile(chosen, clean(label)))}
        >
          {label === undefined ? w.into : isNew ? w.make : w.here}
        </Button>
      </div>
      <ul className="[&>li+li]:border-t [&>li+li]:border-soft">
        {shown.map((t) => (
          <li key={keyOf(t)} className="flex items-center gap-1">
            <button
              type="button"
              role="checkbox"
              aria-checked={isOn(t)}
              aria-label={t.title}
              onClick={() => onTurn(t)}
              className="-ms-2 grid size-9 shrink-0 cursor-pointer place-items-center rounded-control hover:bg-hover max-lg:-ms-3 max-lg:-mt-0.5 max-lg:size-11 max-lg:self-start"
            >
              <span
                className={`grid size-5 place-items-center rounded-full border ${isOn(t) ? 'border-accent bg-accent text-on-accent' : 'border-input bg-surface'}`}
              >
                {isOn(t) && <Icon name="check" size="xs" />}
              </span>
            </button>
            <button
              type="button"
              onClick={() => onOpen(t)}
              className={`group/open flex min-h-11 min-w-0 flex-1 cursor-pointer flex-col justify-center gap-x-3 rounded-control py-2 text-start lg:flex-row lg:items-baseline ${isOn(t) ? '' : 'text-muted'}`}
            >
              <span
                className={`min-w-0 flex-1 font-serif text-[1.0625rem] leading-snug group-hover/open:underline max-lg:line-clamp-2 lg:truncate ${isOn(t) || label === undefined ? 'text-strong' : 'text-muted'}`}
              >
                {t.title}
              </span>
              <span className="truncate text-meta text-muted lg:max-w-48 lg:shrink-0">{t.source}</span>
            </button>
          </li>
        ))}
      </ul>
      {!all && things.length > FEW && (
        <Button variant="ghost" size="sm" className="mt-1 -ms-2 max-lg:min-h-11" onClick={() => setAll(true)}>
          {words.more}
        </Button>
      )}
      {elsewhere && (
        <Dialog
          title={label === undefined ? w.into : w.elsewhere}
          words={words}
          onClose={() => setElsewhere(false)}
          menu
        >
          <div className="-mx-2">
            <CollectMenu
              words={words}
              collections={collections}
              chosen={[]}
              about={named(chosen)}
              onChoose={async (c) => {
                setElsewhere(false)
                await onFile(chosen, c)
                return true
              }}
              onClose={() => setElsewhere(false)}
            />
          </div>
        </Dialog>
      )}
    </section>
  )
}
