import { useCallback, useEffect, useRef, useState } from 'react'
import {
  api,
  Refusal,
  type Atlas,
  type Entity,
  type EntityCount,
  type EntityKind,
  type Item,
  type NameOf,
} from '../api'
import type { Words } from '../i18n/words'
import { AtlasFront } from './AtlasFront'
import { NamePage, type NameWays } from './NamePage'

/** How often the names are asked for while the articles are still being read. */
const AGAIN = 2000

/** The pages of names, by id; null for one that is not there. */
export type Names = Map<number, NameOf | null>

/** The same pages with other articles in them. */
export const inNames = (names: Names, change: (list: Item[]) => Item[]): Names =>
  new Map([...names].map(([id, n]) => [id, n && { ...n, items: change(n.items) }]))

/** The atlas at /atlas, and the page of one name at /atlas/<id>: what the server knows of them, and what the person says. */
export function AtlasPage({
  words,
  id,
  onName,
  onFront,
  onMenu,
  onOut,
  names,
  setNames,
  ...ways
}: Omit<NameWays, 'lang'> & {
  words: Words
  lang: string
  /** The name shown; none on the first page. */
  id?: number
  onName: (e: Pick<Entity, 'id'>, instead?: boolean) => void
  onFront: () => void
  onMenu: () => void
  onOut: () => void
  /** The names read, by what was asked for: one opened from another is there again when one goes back. They are with the
   * reader's lists, as what is done to an article shows here too. */
  names: Names
  setNames: (to: (was: Names) => Names) => void
}) {
  const [atlas, setAtlas] = useState<Atlas>()
  const [kind, setKind] = useState<EntityKind | 'all'>('all')
  const [typed, setTyped] = useState('')
  const [found, setFound] = useState<EntityCount[]>()
  /** The name pressed: it stands in the middle while the rest of its page comes. */
  const [pressed, setPressed] = useState<EntityCount>()
  const [problem, setProblem] = useState('')
  const on = useRef(true)
  useEffect(() => {
    on.current = true
    return () => void (on.current = false)
  }, [])

  const fail = useCallback(
    (e: unknown) => {
      if (!on.current) return
      if (e instanceof Refusal && e.status === 401) return onOut()
      setProblem(e instanceof Refusal && e.message ? e.message : words.offline)
    },
    [onOut, words.offline],
  )

  const front = id === undefined
  useEffect(() => {
    if (!front) return
    let current = true
    let timer: ReturnType<typeof setTimeout>
    const load = () =>
      api.atlas({ kind: kind === 'all' ? '' : kind }).then((a) => {
        if (!current) return
        setProblem('')
        setAtlas(a)
        if (a.reading) timer = setTimeout(load, AGAIN)
      }, fail)
    void load()
    return () => {
      current = false
      clearTimeout(timer)
    }
  }, [front, kind, fail])

  const q = typed.trim()
  useEffect(() => {
    let current = true
    const timer = setTimeout(
      () => {
        if (!q) return setFound(undefined)
        api.atlas({ q, kind: kind === 'all' ? '' : kind }).then((a) => current && setFound(a.names), fail)
      },
      q ? 150 : 0,
    )
    return () => {
      current = false
      clearTimeout(timer)
    }
  }, [q, kind, fail])

  const load = useCallback(
    (of: number) =>
      api.name(of).then(
        ({ name }) => {
          if (!on.current) return
          setProblem('')
          setNames((all) => new Map(all).set(of, name).set(name.id, name))
        },
        (e) => {
          if (e instanceof Refusal && e.status === 404) setNames((all) => new Map(all).set(of, null))
          else fail(e)
        },
      ),
    [fail, setNames],
  )
  useEffect(() => {
    if (id !== undefined) void load(id)
  }, [id, load])

  function open(e: EntityCount) {
    setPressed(e)
    onName(e)
  }

  async function say(of: number, what: Parameters<typeof api.changeName>[1]) {
    try {
      await api.changeName(of, what)
      await load(id ?? of)
    } catch (e) {
      fail(e)
    }
  }

  if (id === undefined)
    return (
      <AtlasFront
        words={words}
        atlas={atlas}
        kind={kind}
        onKind={setKind}
        typed={typed}
        onTyped={setTyped}
        found={q ? found : undefined}
        problem={problem}
        onOpen={open}
        onMenu={onMenu}
      />
    )
  const name = names.get(id)
  return (
    <NamePage
      {...ways}
      words={words}
      id={id}
      name={name}
      pressed={pressed?.id === id ? pressed : undefined}
      problem={problem}
      onName={open}
      onFront={onFront}
      onMenu={onMenu}
      onKind={(kind) => void say(id, { kind })}
      onHide={(hidden) => void say(id, { hidden })}
      onSame={(other, same) => void say(other, { sameAs: same ? (name?.id ?? id) : 0 })}
    />
  )
}
