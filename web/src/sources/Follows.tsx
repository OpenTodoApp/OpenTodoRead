import { useEffect, useState } from 'react'
import { api, Refusal, type Follows as People } from '../api'
import type { Words } from '../i18n/words'
import { Button, Field, Problem } from '../ui'
import { SourceAvatar } from './parts'

/** The accounts that an account of Bluesky or Mastodon follows, to follow in Read those one wants. */
export function Follows({
  words,
  account,
  network,
  name,
  folders,
  seen,
  onBack,
  onFollowed,
}: {
  words: Words
  /** The feed of the account. */
  account: string
  network: string
  name: string
  folders: string[]
  /** The answer as already known (the workbench). */
  seen?: People
  onBack: () => void
  onFollowed: (n: number) => void
}) {
  const [people, setPeople] = useState<People | null>(seen ?? null)
  const [picked, setPicked] = useState<Set<string>>(new Set())
  const [looking, setLooking] = useState('')
  const [folder, setFolder] = useState(network)
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')
  const say = (err: unknown) =>
    setProblem(err instanceof Refusal ? (words.sourceRefused[err.code] ?? err.message) : words.offline)

  useEffect(() => {
    if (seen) return
    let here = true
    api.follows(account).then(
      (p) => here && setPeople(p),
      (err: unknown) => here && say(err),
    )
    return () => {
      here = false
    }
    // Once, for the account it opened with.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [account])

  async function follow() {
    setBusy(true)
    setProblem('')
    try {
      onFollowed((await api.followFollows(account, [...picked], folder.trim())).added)
    } catch (err) {
      say(err)
      setBusy(false)
    }
  }
  const asked = looking.trim().toLowerCase()
  const shown = (people?.people ?? []).filter((p) => `${p.name} ${p.handle}`.toLowerCase().includes(asked))
  const free = shown.filter((p) => !p.following)
  const all = free.length > 0 && free.every((p) => picked.has(p.url))
  function turn(urls: string[], on: boolean) {
    setPicked((was) => {
      const now = new Set(was)
      for (const u of urls) {
        if (on) now.add(u)
        else now.delete(u)
      }
      return now
    })
  }
  return (
    <div className="flex flex-col gap-4">
      <p className="text-body text-default">
        {people ? words.followsOf(name, people.people.length, people.more) : !problem && words.looking}
      </p>
      {people && (
        <>
          <div className="flex items-end gap-2">
            <Field
              className="min-w-0 flex-1"
              label={words.search}
              type="search"
              value={looking}
              onChange={(e) => setLooking(e.target.value)}
              autoFocus
            />
            <Button
              disabled={free.length === 0}
              onClick={() =>
                turn(
                  free.map((p) => p.url),
                  !all,
                )
              }
            >
              {all ? words.pickNone : words.pickAll}
            </Button>
          </div>
          <ul className="-mx-2 flex max-h-80 flex-col overflow-y-auto">
            {shown.map((p) => (
              <li key={p.url} className="[contain-intrinsic-size:auto_3.5rem] [content-visibility:auto]">
                <label className="flex min-h-14 cursor-pointer items-center gap-3 rounded-control px-2 py-2 hover:bg-hover has-[:disabled]:cursor-default has-[:disabled]:hover:bg-transparent">
                  <input
                    type="checkbox"
                    checked={p.following || picked.has(p.url)}
                    disabled={p.following}
                    onChange={(e) => turn([p.url], e.target.checked)}
                    className="size-4 shrink-0 accent-[var(--ot-accent)]"
                  />
                  <SourceAvatar name={p.name} />
                  <span className="flex min-w-0 flex-1 flex-col">
                    <span className="truncate text-body font-medium text-strong">{p.name}</span>
                    <span className="truncate text-meta text-muted">
                      {p.following ? words.followingAlready : p.handle}
                    </span>
                  </span>
                </label>
              </li>
            ))}
          </ul>
          {people.left > 0 && <p className="text-meta text-muted">{words.followsLeft(people.left)}</p>}
          <Field
            label={words.folder}
            value={folder}
            onChange={(e) => setFolder(e.target.value)}
            list="follows-folders"
          />
          <datalist id="follows-folders">
            {folders.map((f) => (
              <option key={f} value={f} />
            ))}
          </datalist>
        </>
      )}
      <Problem>{problem}</Problem>
      <div className="flex justify-end gap-2">
        <Button onClick={onBack}>{words.back}</Button>
        {people && (
          <Button variant="primary" disabled={busy || picked.size === 0} onClick={() => void follow()}>
            {words.followN(picked.size)}
          </Button>
        )}
      </div>
    </div>
  )
}
