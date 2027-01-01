import { useEffect, useId, useRef, useState, type FormEvent, type ReactNode } from 'react'
import { api, Refusal, type EntityCount, type Front, type FrontTrial, type Source } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { Dialog } from '../reader/Dialog'
import { Removable, WordsField } from '../settings/rules/WordsField'
import { Button, Field, hueOf, Icon, Problem, SegmentedControl, Select } from '../ui'
import { drawn, drawsOf, hasPlaces, hasSubject, type Drafted } from './draws'

/** Makes a front page, or changes one: what it is about, the words, where its articles come from, and beside them what
 * the page would hold today, which changes while the person writes. */
export function FrontDialog({
  words,
  draft,
  sources,
  collections,
  talked,
  onClose,
  onSaved,
}: {
  words: Words
  /** What it begins with. */
  draft: Drafted
  sources: Source[]
  collections: string[]
  /** Who and what the articles are about, to begin from. */
  talked: EntityCount[]
  onClose: () => void
  onSaved: (f: Front) => void
}) {
  const w = words.fronts
  const about = useId()
  const field = useRef<HTMLTextAreaElement>(null)
  // A dialog that opens takes the focus to its first button; on a phone the keyboard would hide the rest.
  useEffect(() => {
    if (!globalThis.matchMedia?.('(pointer: coarse)').matches) field.current?.focus()
  }, [])
  const [d, setD] = useState(draft)
  const [leaving, setLeaving] = useState(draft.except.length > 0)
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')
  const set = (change: Partial<Drafted>) => setD((was) => ({ ...was, ...change }))
  const trial = useTrial(d)
  const folders = [...new Set(sources.map((s) => s.folder))].filter(Boolean).sort((a, b) => a.localeCompare(b))

  async function save(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setProblem('')
    // A page drawn from sources alone is called as the first of them, unless it has a name.
    const name = d.name.trim() || (hasSubject(d) || !d.sources.length ? '' : (named(sources, d.sources[0]) ?? ''))
    const body = { ...drawsOf(d), name: name.slice(0, 60) }
    try {
      onSaved(await (d.id ? api.changeFront(d.id, body) : api.addFront(body)))
    } catch (err) {
      setProblem(err instanceof Refusal && err.message ? err.message : words.offline)
      setBusy(false)
    }
  }

  return (
    <Dialog
      title={d.id ? w.edit : w.add}
      words={words}
      onClose={onClose}
      wide
      help={<HelpLink words={words} page="fronts" topic={w.title} />}
    >
      <form className="flex flex-col gap-6" onSubmit={(e) => void save(e)}>
        <div className="grid gap-x-8 gap-y-6 lg:grid-cols-[1.1fr_1fr]">
          <div className="flex min-w-0 flex-col gap-4">
            <div className="flex flex-col gap-1.5">
              <label htmlFor={about} className="text-meta font-medium text-default">
                {w.about}
              </label>
              <textarea
                id={about}
                rows={2}
                ref={field}
                maxLength={500}
                className="ui-input block field-sizing-content max-h-40 min-h-16 resize-none py-2"
                placeholder={w.aboutExample}
                value={d.about}
                onChange={(e) => set({ about: e.target.value.replace(/\n/g, ' ') })}
              />
            </div>
            <Part label={w.words}>
              <WordsField
                words={words}
                label={w.words}
                placeholder={words.ruleAddWord}
                or={words.ruleOr}
                max={30}
                length={200}
                list={d.words}
                onChange={(list) => set({ words: list })}
              />
            </Part>
            <Part label={w.places}>
              <Places
                words={words}
                d={d}
                sources={sources}
                folders={folders}
                collections={collections}
                onChange={set}
              />
            </Part>
            {hasSubject(d) && hasPlaces(d) && (
              <Part label={w.join}>
                <SegmentedControl
                  label={w.join}
                  value={d.either ? 'either' : 'both'}
                  options={[
                    { id: 'both', label: w.both },
                    { id: 'either', label: w.either },
                  ]}
                  className="w-full max-lg:*:min-h-10"
                  onChange={(v) => set({ either: v === 'either' })}
                />
              </Part>
            )}
            {leaving ? (
              <Part label={w.except}>
                <WordsField
                  words={words}
                  label={w.except}
                  placeholder={w.exceptAdd}
                  out
                  max={30}
                  length={200}
                  list={d.except}
                  onChange={(list) => set({ except: list })}
                />
              </Part>
            ) : (
              <Button
                variant="ghost"
                size="sm"
                className="-ms-2.5 self-start max-lg:min-h-11"
                onClick={() => setLeaving(true)}
              >
                <Icon name="plus" size="xs" />
                {w.except}
              </Button>
            )}
            <Field
              label={w.name}
              placeholder={d.about.trim() || d.words[0] || d.folders[0] || d.collections[0]}
              value={d.name}
              className="max-lg:[&_input]:min-h-11"
              maxLength={60}
              onChange={(e) => set({ name: e.target.value })}
            />
          </div>
          <div className="min-w-0 lg:border-s lg:border-soft lg:ps-8">
            {drawn(d) ? (
              <Trial words={words} trial={trial} />
            ) : (
              (folders.length > 0 || talked.length > 0) && (
                <section aria-label={w.start}>
                  <h3 className="text-meta font-semibold text-muted">{w.start}</h3>
                  <ul className="mt-3 flex flex-wrap gap-2">
                    {folders.slice(0, 6).map((f) => (
                      <Start key={`f ${f}`} icon="folder" name={f} onPick={() => set({ folders: [f] })} />
                    ))}
                    {talked.slice(0, 8).map((t) => (
                      <Start key={t.id} name={t.name} onPick={() => set({ words: [`"${t.name}"`] })} />
                    ))}
                  </ul>
                </section>
              )
            )}
          </div>
        </div>
        <Problem>{problem}</Problem>
        <div className="flex justify-end gap-2">
          <Button className="max-lg:min-h-11" onClick={onClose}>
            {words.cancel}
          </Button>
          <Button variant="primary" type="submit" className="max-lg:min-h-11" disabled={busy || !drawn(d)}>
            {d.id ? words.save : w.create}
          </Button>
        </div>
      </form>
    </Dialog>
  )
}

const named = (sources: Source[], id: string) => sources.find((s) => s.id === id)?.name

function Part({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div role="group" aria-label={label} className="flex flex-col gap-1.5">
      <p className="text-meta font-medium text-default">{label}</p>
      {children}
    </div>
  )
}

function Start({ icon, name, onPick }: { icon?: 'folder'; name: string; onPick: () => void }) {
  return (
    <li>
      <Button size="sm" className="rounded-full max-lg:min-h-11" onClick={onPick}>
        {icon && <Icon name={icon} size="xs" />}
        {name}
      </Button>
    </li>
  )
}

/** Where the articles come from: folders, collections and sources, in one list to add from. */
function Places({
  words,
  d,
  sources,
  folders,
  collections,
  onChange,
}: {
  words: Words
  d: Drafted
  sources: Source[]
  folders: string[]
  collections: string[]
  onChange: (change: Partial<Drafted>) => void
}) {
  const kinds = [
    { kind: 'folders', title: words.folder, icon: 'folder', all: folders.map((f) => [f, f]) },
    { kind: 'collections', title: words.labels, icon: 'tag', all: collections.map((c) => [c, c]) },
    { kind: 'sources', title: words.sources, icon: 'rss', all: sources.map((s) => [s.id, s.name]) },
  ] as const
  return (
    <div className="flex flex-wrap items-center gap-1.5">
      {kinds.map(({ kind, all }) =>
        d[kind].map((v) => {
          const name = all.find(([id]) => id === v)?.[1] ?? (kind === 'sources' ? words.ruleGone : v)
          return (
            <Removable
              key={`${kind} ${v}`}
              hue={hueOf(name)}
              label={words.removeWord(name)}
              onRemove={() => onChange({ [kind]: d[kind].filter((x) => x !== v) })}
            >
              {name}
            </Removable>
          )
        }),
      )}
      <Select
        aria-label={words.fronts.placesAdd}
        className="w-full max-lg:min-h-11"
        value=""
        onChange={(e) => {
          const at = e.target.value.indexOf(' ')
          const kind = e.target.value.slice(0, at) as (typeof kinds)[number]['kind']
          if (at > 0) onChange({ [kind]: [...d[kind], e.target.value.slice(at + 1)] })
        }}
      >
        <option value="">{words.fronts.placesAdd}</option>
        {kinds.map(({ kind, title, all }) => {
          const left = all.filter(([id]) => !d[kind].includes(id))
          return (
            left.length > 0 && (
              <optgroup key={kind} label={title}>
                {left.map(([id, name]) => (
                  <option key={id} value={`${kind} ${id}`}>
                    {name}
                  </option>
                ))}
              </optgroup>
            )
          )
        })}
      </Select>
    </div>
  )
}

/** What the page would hold, asked a moment after the last change; the last answer stays until the next. */
function useTrial(d: Drafted) {
  const [trial, setTrial] = useState<FrontTrial>()
  const sig = drawn(d) ? JSON.stringify(drawsOf(d)) : ''
  const first = useRef(true)
  useEffect(() => {
    if (!sig) return
    let live = true
    const wait = first.current ? 0 : 300
    first.current = false
    const t = setTimeout(
      () =>
        api.previewFront(JSON.parse(sig)).then(
          (got) => live && setTrial(got),
          () => live && setTrial(undefined),
        ),
      wait,
    )
    return () => {
      live = false
      clearTimeout(t)
    }
  }, [sig])
  return sig ? trial : undefined
}

function Trial({ words, trial }: { words: Words; trial?: FrontTrial }) {
  const w = words.fronts
  const said = !trial
    ? '…'
    : trial.fits === 0
      ? w.none
      : trial.ai
        ? w.byAI
        : trial.fits > trial.picks.length && w.fits(trial.fits)
  return (
    <section aria-label={w.today} aria-busy={!trial}>
      <h3 className="text-meta font-semibold text-muted">{w.today}</h3>
      {trial && trial.picks.length > 0 && (
        <ul className="mt-3 flex flex-col gap-3.5">
          {trial.picks.map((p) => (
            <li key={p.id} className="min-w-0">
              <p className="truncate text-hint text-muted">{p.source}</p>
              <p className="line-clamp-2 font-serif text-[1.0625rem] leading-snug text-strong">{p.title}</p>
            </li>
          ))}
        </ul>
      )}
      <p role="status" className="mt-4 text-meta text-muted">
        {said}
      </p>
    </section>
  )
}
