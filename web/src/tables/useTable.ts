import { useCallback, useEffect, useRef, useState } from 'react'
import { api, Refusal, type Table, type TableCard, type TableChange } from '../api'
import { changed, inverse, joined } from './cards'

/** How long what was changed waits for more before it is sent. */
const WAIT = 500
/** How long until another try, when the server is not reached; each time a little longer. */
const AGAIN = 2000

/** What takes a thing back and does it again. Steps of the same thing, as the words of a note while it is written, are one. */
export type Step = { back: TableChange; again: TableChange; of?: string }
/** Why a table is not as the person left it. */
export type Trouble = 'gone' | 'unsaved' | 'page' | { says: string }

/** One table, changed on the screen at once and on the server a moment later: what is changed meanwhile goes together,
 * and is sent again until the server is reached. Each thing done can be undone. */
export function useTable(id: string, onOut: () => void) {
  const [table, setTable] = useState<Table>()
  const [trouble, setTrouble] = useState<Trouble>()
  const [steps, setSteps] = useState<{ done: Step[]; undone: Step[] }>({ done: [], undone: [] })
  const now = useRef<Table>(undefined)
  const waiting = useRef<TableChange>(undefined)
  const sending = useRef<Promise<void>>(undefined)
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined)
  const tries = useRef(0)
  const here = useRef(true)

  const put = useCallback((t: Table) => {
    now.current = t
    if (here.current) setTable(t)
  }, [])

  const load = useCallback(
    () =>
      api.table(id).then(
        (t) => {
          // What was changed while it was on its way is still to be sent.
          if (!waiting.current && !sending.current) put(t)
          return t
        },
        (e) => {
          if (!here.current) return
          if (e instanceof Refusal && e.status === 401) onOut()
          else if (e instanceof Refusal && e.status === 404) setTrouble('gone')
          else if (!now.current) setTrouble({ says: '' })
        },
      ),
    [id, onOut, put],
  )

  const send = useCallback(
    async function sends(leaving = false): Promise<void> {
      clearTimeout(timer.current)
      if (sending.current) {
        await sending.current
        return sends(leaving)
      }
      const change = waiting.current
      if (!change || !now.current) return
      waiting.current = undefined
      const sent = { ...change, ...(change.page && { pageN: now.current.pageN }) }
      const work = api.changeTable(id, sent, leaving).then(
        (r) => {
          tries.current = 0
          put({ ...now.current!, ...r })
          if (here.current) setTrouble((t) => (t === 'unsaved' ? undefined : t))
        },
        (e) => {
          const status = e instanceof Refusal ? e.status : 0
          if (status === 401) return onOut()
          if (!status || status >= 500 || status === 429) {
            waiting.current = joined(change, waiting.current ?? {})
            tries.current++
            timer.current = setTimeout(() => void sends(), Math.min(30_000, AGAIN * tries.current))
            return setTrouble('unsaved')
          }
          if (e instanceof Refusal && e.code === 'page_changed') {
            // The rest was refused with it, and is sent again; the text waits for the person to choose.
            const { page: _, ...rest } = change
            if (Object.keys(rest).length) waiting.current = joined(rest, waiting.current ?? {})
            return setTrouble('page')
          }
          if (status === 404) return setTrouble('gone')
          setTrouble({ says: (e as Refusal).message })
          void load()
        },
      )
      sending.current = work.finally(() => {
        sending.current = undefined
      })
      await sending.current
      if (waiting.current && !tries.current) timer.current = setTimeout(() => void sends(), WAIT)
    },
    [id, load, onOut, put],
  )

  const apply = useCallback(
    (change: TableChange) => {
      if (!now.current) return
      put(changed(now.current, change))
      waiting.current = joined(waiting.current ?? {}, change)
      if (tries.current) return
      clearTimeout(timer.current)
      timer.current = setTimeout(() => void send(), WAIT)
    },
    [put, send],
  )

  /** Changes the table. Changes one after the other of the same thing are undone together. */
  const change = useCallback(
    (to: TableChange, of?: string) => {
      if (!now.current) return
      const step: Step = { back: inverse(now.current, to), again: to, of }
      setSteps(({ done }) => {
        const last = done.at(-1)
        if (!of || last?.of !== of) return { done: [...done.slice(-99), step], undone: [] }
        const both = { back: joined(step.back, last.back), again: joined(last.again, to), of }
        return { done: [...done.slice(0, -1), both], undone: [] }
      })
      apply(to)
    },
    [apply],
  )

  /** Puts on the screen what the server has done already, with what takes it back. */
  const done = useCallback(
    (cards: TableCard[], groups: string[][], step?: Step) => {
      if (!now.current) return
      const fresh = new Map(cards.map((c) => [c.id, c]))
      const kept = now.current.cards.map((c) => {
        const to = fresh.get(c.id)
        fresh.delete(c.id)
        return to ?? c
      })
      put({ ...now.current, cards: [...kept, ...fresh.values()], groups })
      if (step) setSteps(({ done }) => ({ done: [...done.slice(-99), step], undone: [] }))
    },
    [put],
  )

  const undo = useCallback(() => {
    const step = steps.done.at(-1)
    if (!step) return
    setSteps({ done: steps.done.slice(0, -1), undone: [...steps.undone, step] })
    apply(step.back)
  }, [apply, steps])
  const redo = useCallback(() => {
    const step = steps.undone.at(-1)
    if (!step) return
    setSteps({ done: [...steps.done, step], undone: steps.undone.slice(0, -1) })
    apply(step.again)
  }, [apply, steps])

  /** Ends a text written in two places: with the words that are here, or with those of the other. */
  const settle = useCallback(
    async (mine: boolean) => {
      const other = await api.table(id).catch(() => undefined)
      if (!other || !now.current) return
      const page = now.current.page
      put({ ...now.current, page: other.page, pageN: other.pageN })
      setTrouble(undefined)
      if (mine) apply({ page })
    },
    [apply, id, put],
  )

  useEffect(() => {
    here.current = true
    void load()
    const leave = () => {
      if (document.visibilityState === 'hidden') void send(true)
      else if (!waiting.current && !sending.current) void load()
    }
    document.addEventListener('visibilitychange', leave)
    return () => {
      here.current = false
      document.removeEventListener('visibilitychange', leave)
      void send(true)
    }
  }, [load, send])

  return {
    table,
    trouble,
    change,
    done,
    /** Sends what waits now: before the server is asked to do something with the table. */
    saved: send,
    undo: steps.done.length ? undo : undefined,
    redo: steps.undone.length ? redo : undefined,
    settle,
    quiet: () => setTrouble(undefined),
  }
}
