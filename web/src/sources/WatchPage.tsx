import { useEffect, useId, useState, type FormEvent } from 'react'
import { api, Refusal, type Login, type PagePart, type Preview, type Source } from '../api'
import type { Words } from '../i18n/words'
import { useDevices } from '../notify/device'
import { NotifyField } from '../notify/NotifyField'
import { Button, Field, Problem } from '../ui'
import { SourceAvatar, siteOf } from './parts'

/** A page followed for what changes in it: the parts that can be watched, each with what it says now, or the piece with
 * some words the person writes. */
export function WatchPage({
  words,
  url,
  login,
  folders,
  seen,
  noFeed = false,
  again = false,
  onBack,
  onAdded,
}: {
  words: Words
  url: string
  login?: Login
  folders: string[]
  /** What can be watched of the page, when it is known already. */
  seen?: Preview
  /** The page has nothing else to follow. */
  noFeed?: boolean
  /** The page is watched already: only its part is chosen again. */
  again?: boolean
  onBack: () => void
  onAdded: (s: Source) => void
}) {
  const [p, setPreview] = useState<Preview | null>(seen ?? null)
  const [watch, setWatch] = useState(seen?.watch)
  const [asked, setAsked] = useState('')
  const [folder, setFolder] = useState('')
  const [notify, setNotify] = useState<boolean>()
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')
  const { here } = useDevices()
  const say = (err: unknown) =>
    setProblem(err instanceof Refusal ? (words.sourceRefused[err.code] ?? err.message) : words.offline)

  useEffect(() => {
    if (seen) return
    let open = true
    api.previewSource(url, login, { watch: 'page' }).then(
      ({ preview }) => {
        if (!open) return
        setPreview(preview)
        setWatch(preview.watch)
      },
      (err: unknown) => open && say(err),
    )
    return () => {
      open = false
    }
    // Once, for the page it opened with.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [url])

  async function find() {
    if (!asked.trim() || busy) return
    setBusy(true)
    setProblem('')
    try {
      const { preview } = await api.previewSource(url, login, { words: asked.trim() })
      setPreview(preview)
      setWatch(preview.watch)
    } catch (err) {
      say(err)
    } finally {
      setBusy(false)
    }
  }
  async function submit(e: FormEvent) {
    e.preventDefault()
    if (!p || !watch) return
    setBusy(true)
    setProblem('')
    try {
      const told = !again && (notify ?? !!here)
      onAdded((await api.addSource(p.url, folder.trim(), undefined, login, watch, told)).source)
    } catch (err) {
      say(err)
      setBusy(false)
    }
  }

  const name = p ? p.title || siteOf(p.url) : ''
  return (
    <form className="flex flex-col gap-5" onSubmit={(e) => void submit(e)}>
      {!p && !problem && (
        <p role="status" className="text-muted">
          {words.looking}
        </p>
      )}
      {p && (
        <>
          <div className="flex items-start gap-3">
            <SourceAvatar name={name} size="lg" />
            <div className="flex min-w-0 flex-col gap-1">
              <p className="text-h3 font-semibold text-strong">{name}</p>
              <p className="truncate text-meta text-muted">{siteOf(p.url)}</p>
              {noFeed && <p className="text-meta text-default">{words.watching.noFeed}</p>}
            </div>
          </div>
          <Parts words={words} titled={again} parts={p.parts ?? []} value={watch} onChange={setWatch} />
          <div className="flex items-end gap-2">
            <Field
              className="min-w-0 flex-1"
              label={words.watching.words}
              value={asked}
              onChange={(e) => setAsked(e.target.value)}
              onKeyDown={(e) => {
                if (e.key !== 'Enter') return
                e.preventDefault()
                void find()
              }}
              placeholder={words.watching.example}
              maxLength={300}
            />
            <Button disabled={busy || !asked.trim()} onClick={() => void find()}>
              {words.watching.find}
            </Button>
          </div>
          {!again && (
            <>
              <Field
                label={words.folder}
                value={folder}
                onChange={(e) => setFolder(e.target.value)}
                list="watch-folders"
              />
              <datalist id="watch-folders">
                {folders.map((f) => (
                  <option key={f} value={f} />
                ))}
              </datalist>
              <NotifyField words={words} checked={notify ?? !!here} onChange={setNotify} />
            </>
          )}
        </>
      )}
      <Problem>{problem}</Problem>
      <div className="flex justify-end gap-2">
        <Button onClick={onBack}>{again ? words.cancel : words.back}</Button>
        {p && (
          <Button variant="primary" type="submit" disabled={busy || !watch || (p.following && watch === p.followed)}>
            {again ? words.save : words.watching.start}
          </Button>
        )}
      </div>
    </form>
  )
}

/** The parts of a page, one to choose, each with what it says now. */
function Parts({
  words,
  titled,
  parts,
  value,
  onChange,
}: {
  words: Words
  /** The dialog's title says it already. */
  titled: boolean
  parts: PagePart[]
  value?: string
  onChange: (watch: string) => void
}) {
  const id = useId()
  return (
    <div role="radiogroup" aria-labelledby={id} className="flex flex-col gap-2">
      <p id={id} className={titled ? 'sr-only' : 'text-meta font-medium text-default'}>
        {words.watching.what}
      </p>
      {parts.map((part) => (
        <label
          key={part.watch}
          className="flex cursor-pointer items-start gap-3 rounded-card border border-default p-3 hover:bg-hover has-checked:border-accent has-checked:bg-accent-soft"
        >
          <input
            type="radio"
            name={id}
            checked={part.watch === value}
            onChange={() => onChange(part.watch)}
            className="mt-0.5 size-4 shrink-0 accent-[var(--ot-accent)]"
          />
          <span className="flex min-w-0 flex-1 flex-col gap-0.5">
            <span className="text-body font-medium text-strong">{partName(words, part.watch)}</span>
            <span className="line-clamp-2 text-body break-words text-default">{part.text.replaceAll('\n', ' · ')}</span>
          </span>
        </label>
      ))}
    </div>
  )
}

/** What a watched part of a page is called. */
export const partName = (words: Words, watch: string) =>
  watch === 'price' ? words.watching.price : watch === 'page' ? words.watching.page : words.watching.piece
