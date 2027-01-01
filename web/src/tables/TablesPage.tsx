import { useEffect, useState } from 'react'
import { api, Refusal, type TableSeen, type ToLay } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { dayName } from '../library/when'
import { levels } from '../reader/collections'
import { MenuButton } from '../reader/MenuButton'
import { Button, hueOf, Icon, Problem } from '../ui'
import { Mini } from './Mini'

/** What was on the page, for who comes back to it. */
let last: TableSeen[] | undefined

/** Every table, the last changed first, each drawn small. With none, one begins empty or from a collection. */
export function TablesPage({
  words,
  lang,
  collections,
  onTable,
  onMenu,
  onOut,
}: {
  words: Words
  lang: string
  collections: string[]
  onTable: (id: string) => void
  onMenu: () => void
  onOut: () => void
}) {
  const w = words.tables
  const [tables, setTables] = useState(last)
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')
  const fail = (e: unknown) => {
    if (e instanceof Refusal && e.status === 401) return onOut()
    setProblem(e instanceof Refusal && e.message ? e.message : words.offline)
  }
  useEffect(() => {
    let on = true
    api.tables().then(
      (r) => on && setTables((last = r.tables)),
      (e) => on && fail(e),
    )
    return () => {
      on = false
    }
    // oxlint-disable-next-line react/exhaustive-deps
  }, [])
  async function begin(name = '', lay?: ToLay) {
    // One begun and left as it was is taken up again.
    const bare = !lay && tables?.find((t) => !t.cards && !t.name && !t.written)
    if (bare) return onTable(bare.id)
    setBusy(true)
    try {
      onTable((await api.addTable(name, lay)).id)
    } catch (e) {
      fail(e)
    } finally {
      setBusy(false)
    }
  }
  return (
    <main aria-label={w.title} className="min-w-0 flex-1 lg:overflow-y-auto">
      <div className="page pb-16">
        <header className="mb-6 flex items-center gap-1 lg:mb-8">
          <h1 className="page-title">{w.title}</h1>
          <HelpLink words={words} page="tables" topic={w.title} className="me-auto" />
          <Button
            variant="primary"
            className="max-lg:size-11 max-lg:p-0"
            aria-label={w.new}
            aria-busy={busy}
            onClick={() => void begin()}
          >
            <Icon name="plus" />
            <span className="max-lg:hidden">{w.new}</span>
          </Button>
          <MenuButton words={words} onMenu={onMenu} />
        </header>
        <Problem>{problem}</Problem>
        {tables && tables.length > 0 && (
          <ul className="grid grid-cols-[repeat(auto-fill,minmax(15rem,1fr))] gap-x-5 gap-y-7">
            {tables.map((t) => (
              <li key={t.id}>
                <button
                  type="button"
                  onClick={() => onTable(t.id)}
                  className="group flex w-full cursor-pointer flex-col gap-2.5 rounded-card text-start outline-offset-4"
                >
                  <span className="table-ground block aspect-5/3 w-full overflow-hidden rounded-card border border-default bg-size-[14px_14px] transition-shadow group-hover:shadow-2">
                    <Mini dots={t.dots} className="size-full" />
                  </span>
                  <span className="flex flex-col gap-0.5 px-0.5">
                    <span className="line-clamp-2 font-serif text-[1.125rem] leading-snug text-strong">
                      {t.name || <span className="text-muted">{t.about || w.untitled}</span>}
                    </span>
                    <span className="text-meta text-muted">{dayName(t.changed, lang)}</span>
                  </span>
                </button>
              </li>
            ))}
          </ul>
        )}
        {tables && !tables.length && collections.length > 0 && (
          <section>
            <h2 className="part-title mb-2">{w.fromCollection}</h2>
            <ul className="row-list -mx-3">
              {collections.slice(0, 12).map((c) => (
                <li key={c}>
                  <button
                    type="button"
                    onClick={() => void begin(c.slice(0, 120), { collection: c, highlights: true })}
                    className="flex min-h-11 w-full cursor-pointer items-center gap-3 rounded-control px-3 text-start text-body text-default hover:bg-hover"
                  >
                    <span aria-hidden="true" data-hue={hueOf(c)} className="size-2.5 rounded-full bg-hue-solid" />
                    <span className="min-w-0 truncate">{levels(c)}</span>
                  </button>
                </li>
              ))}
            </ul>
          </section>
        )}
      </div>
    </main>
  )
}
