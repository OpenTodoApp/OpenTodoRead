import { useCallback, useEffect, useMemo, useRef, useState, type PointerEvent as Press } from 'react'
import { api, Refusal, type NoteHue, type TableCard, type ToLay } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { MenuItem, Popover } from '../reader/DecideMenus'
import { Dialog } from '../reader/Dialog'
import { ListMenu, type ListAct } from '../reader/ListMenu'
import { MenuButton } from '../reader/MenuButton'
import { useWide } from '../settings/route'
import { Button, copyText, Icon, Notice, SegmentedControl, type IconName } from '../ui'
import { CardFace } from './CardFace'
import { cited, HUES, inserted, onTable, own, type Caret, type Point } from './cards'
import { Column } from './Column'
import { Offers } from './Offers'
import { Space, type SpaceHandle } from './Space'
import { useTable } from './useTable'
import { Writing } from './Writing'

type View = 'column' | 'space' | 'text'
/** From this width of the window the table has room between what can be added and the text. */
const ROOMY = 1500
/** How the person sees their tables on this device, and the colour of their last note. */
const LOOK = 'table-look'
type Look = { view?: 'column' | 'space'; text?: boolean; hue?: NoteHue | '' }
function lookNow(): Look {
  try {
    return (JSON.parse(localStorage.getItem(LOOK) ?? '{}') as Look) ?? {}
  } catch {
    return {}
  }
}
function keepLook(to: Look) {
  try {
    localStorage.setItem(LOOK, JSON.stringify({ ...lookNow(), ...to }))
  } catch {
    // A browser that keeps nothing: it is as new next time.
  }
}

/** One table: the free space with its tools, and beside it what can be added and the text. On a phone each has the page
 * to itself. */
export function TablePage({
  id,
  words,
  lang,
  away = false,
  onBack,
  onOpenItem,
  onOpenKept,
  onMenu,
  onOut,
}: {
  id: string
  words: Words
  lang: string
  /** An article opened from it lies over it. */
  away?: boolean
  onBack: () => void
  onOpenItem: (id: number) => void
  onOpenKept: (id: number) => void
  onMenu: () => void
  onOut: () => void
}) {
  const w = words.tables
  const wide = useWide()
  const { table, trouble, change, done, saved, undo, redo, settle, quiet } = useTable(id, onOut)
  const space = useRef<SpaceHandle>(null)
  const pane = useRef<HTMLElement>(null)
  const caret = useRef<Caret>(undefined)
  const [look] = useState(lookNow)
  const [view, setView] = useState<View>(look.view ?? (wide ? 'space' : 'column'))
  const [text, setText] = useState(!!look.text)
  const [adding, setAdding] = useState<boolean>()
  const [selected, setSelected] = useState<string[]>([])
  const [hue, setHue] = useState<NoteHue | ''>(look.hue ?? 'yellow')
  const [ordering, setOrdering] = useState(false)
  const [removing, setRemoving] = useState(false)
  const [busy, setBusy] = useState(false)
  const [says, setSays] = useState('')
  /** What is dragged from the side, or over the text, and where it would go there. */
  const [drag, setDrag] = useState<{ card: TableCard; at: Point; into?: number }>()

  const cards = table ? onTable(table) : []
  const chosen = cards.filter((c) => selected.includes(c.id))
  // An empty table begins with what could go on it.
  const bare = !!table && !cards.length && !table.page.length
  const offers = adding ?? (wide && bare)
  const beside = wide && text
  const numbers = useMemo(() => beside && table && cited(table).numbers, [beside, table])

  const fail = useCallback(
    (e: unknown) => {
      if (e instanceof Refusal && e.status === 401) return onOut()
      setSays(e instanceof Refusal && e.message ? e.message : words.offline)
    },
    [onOut, words.offline],
  )
  const show = (to: View) => {
    setView(to)
    if (to !== 'text') keepLook({ view: to })
  }
  const choose = useCallback((ids: string[]) => {
    setSelected(ids)
    setSays('')
  }, [])

  async function lay(what: ToLay): Promise<boolean> {
    setBusy(true)
    try {
      await saved()
      const was = new Set(cards.map((c) => c.id))
      const r = await api.layOnTable(id, what)
      const fresh = r.cards.filter((c) => !was.has(c.id))
      const all = (off: boolean) => ({ cards: fresh.map((c) => ({ id: c.id, off })) })
      done(r.cards, r.groups, fresh.length ? { back: all(true), again: all(false) } : undefined)
      choose(r.cards.map((c) => c.id))
      if (r.cards[0]) requestAnimationFrame(() => space.current?.show(r.cards[0].id))
      return true
    } catch (e) {
      fail(e)
      return false
    } finally {
      setBusy(false)
    }
  }
  const layCard = (c: TableCard, at = space.current?.at()) =>
    lay({
      ...(c.markId ? { marks: [c.markId] } : c.itemId ? { items: [c.itemId] } : { kept: [c.keptId!] }),
      ...(at && { at: { x: Math.round(at.x), y: Math.round(at.y) } }),
    })
  async function layMarks(c: TableCard) {
    const marks = await api.layOnTable(id, { of: c.id }).then((r) => r, fail)
    if (!marks) return
    if (!marks.cards.length) return setSays(w.noMarks)
    const fresh = marks.cards.filter((x) => !cards.some((o) => o.id === x.id))
    const all = (off: boolean) => ({ cards: fresh.map((x) => ({ id: x.id, off })) })
    done(marks.cards, marks.groups, fresh.length ? { back: all(true), again: all(false) } : undefined)
    choose(marks.cards.map((x) => x.id))
    space.current?.see([c.id, ...marks.cards.map((x) => x.id)])
  }
  async function arrange(by: 'meaning' | 'links') {
    setOrdering(false)
    setBusy(true)
    const some = selected.length > 1 ? selected : undefined
    try {
      await saved()
      const r = await api.arrangeTable(id, { by, cards: some, heights: space.current?.heights() })
      const placed = new Map(r.cards.map((c) => [c.id, c]))
      space.current?.settle()
      done(
        cards.flatMap((c) => (placed.has(c.id) ? [{ ...c, ...placed.get(c.id) }] : [])),
        r.groups,
        { back: { cards: r.was }, again: { cards: r.cards } },
      )
      requestAnimationFrame(() => space.current?.see(some))
    } catch (e) {
      fail(e)
    } finally {
      setBusy(false)
    }
  }
  const back = (run?: () => void) =>
    run &&
    (() => {
      space.current?.settle()
      run()
    })
  function takeOff(ids: string[]) {
    change({ cards: ids.map((x) => ({ id: x, off: true })) })
    choose([])
  }
  function intoText(some: TableCard[], at: Caret | undefined = caret.current) {
    if (!table) return
    // In the order they are read on the table.
    const order = table.groups.flat()
    const ready = some.toSorted((a, b) => order.indexOf(a.id) - order.indexOf(b.id))
    change({ page: inserted(table.page, ready, at) })
    caret.current = undefined
    choose([])
    if (!wide) setView('text')
    else if (!text) openText(true)
  }
  function openOffers(on: boolean) {
    setAdding(on)
    if (on && text && innerWidth < ROOMY) setText(false)
    refit()
  }
  /** The table has another width: what is on it is brought into it. */
  const refit = () => wide && requestAnimationFrame(() => space.current?.see())
  function openText(on: boolean) {
    setText(on)
    keepLook({ text: on })
    if (on && innerWidth < ROOMY) setAdding(false)
    refit()
    caret.current = undefined
  }
  const open = (c: TableCard) => {
    if (c.itemId) onOpenItem(c.itemId)
    else if (c.keptId) onOpenKept(c.keptId)
    else if (c.url) window.open(c.url, '_blank', 'noreferrer')
  }

  /** The block of the text that a point of the screen is before; none when it is not over the text. */
  function blockAt(p: Point): number | undefined {
    const r = pane.current?.getBoundingClientRect()
    if (!r || p.x < r.left || p.x > r.right || p.y < r.top || p.y > r.bottom) return
    const rows = [...pane.current!.querySelectorAll<HTMLElement>('[data-block]')]
    const next = rows.find((row) => {
      const b = row.getBoundingClientRect()
      return p.y < b.top + b.height / 2
    })
    return next ? Number(next.dataset.block) : (table?.page.length ?? 0)
  }
  function dragged(ids: string[], at: Point | null, dropped = false): boolean {
    const card = at && cards.find((c) => c.id === ids[0])
    const into = at ? blockAt(at) : undefined
    setDrag(card && into !== undefined && !dropped ? { card, at, into } : undefined)
    if (!dropped || into === undefined) return false
    intoText(
      cards.filter((c) => ids.includes(c.id)),
      { block: into },
    )
    return true
  }
  /** Takes a card with the mouse from the side or from the text, to where it is let go. */
  function grab(card: TableCard, e: Press, from: 'offers' | 'text') {
    const start = { x: e.clientX, y: e.clientY }
    let moving = false
    const move = (m: PointerEvent) => {
      const at = { x: m.clientX, y: m.clientY }
      if (!moving && Math.hypot(at.x - start.x, at.y - start.y) < 5) return
      moving = true
      setDrag({ card, at, into: from === 'text' ? blockAt(at) : undefined })
    }
    const end = (u: PointerEvent) => {
      removeEventListener('pointermove', move)
      removeEventListener('pointerup', end)
      removeEventListener('pointercancel', end)
      setDrag(undefined)
      if (!moving) return
      // What was dragged is not pressed too.
      addEventListener('click', stop, { capture: true, once: true })
      setTimeout(() => removeEventListener('click', stop, { capture: true }), 50)
      if (u.type === 'pointercancel') return
      const at = { x: u.clientX, y: u.clientY }
      if (from === 'offers') {
        const to = space.current?.at(at.x, at.y)
        if (to) void layCard(card, { x: to.x - 124, y: to.y - 24 })
        return
      }
      const into = blockAt(at)
      if (into === undefined || !table) return
      const was = table.page.findIndex((b) => b.card === card.id)
      change({ page: table.page.toSpliced(was, 1).toSpliced(into > was ? into - 1 : into, 0, { card: card.id }) })
    }
    const stop = (c: MouseEvent) => {
      c.preventDefault()
      c.stopPropagation()
    }
    addEventListener('pointermove', move)
    addEventListener('pointerup', end)
    addEventListener('pointercancel', end)
  }

  useEffect(() => {
    if (!says) return
    const t = setTimeout(() => setSays(''), 8000)
    return () => clearTimeout(t)
  }, [says])

  const one = chosen.length === 1 ? chosen[0] : undefined
  const name = table?.name || w.untitled
  const acts: ListAct[] = [
    ...(wide
      ? [
          view === 'column'
            ? { icon: 'maximize' as const, label: w.asSpace, run: () => show('space') }
            : { icon: 'align-justify' as const, label: w.asColumn, run: () => show('column') },
        ]
      : []),
    {
      icon: 'copy',
      label: w.copy,
      run: () =>
        void saved()
          .then(() => api.tableText(id, lang))
          .then(copyText)
          .then(undefined, fail),
    },
    { icon: 'trash-2', label: w.remove, run: () => setRemoving(true) },
  ]

  const tools = chosen.length ? (
    <>
      {chosen.length > 1 && (
        <span role="status" className="px-2 text-meta font-medium whitespace-nowrap text-strong">
          {w.chosen(chosen.length)}
        </span>
      )}
      {one && (
        <Tool
          name={own(one) ? 'pencil' : 'book-open'}
          label={own(one) ? w.edit : w.open}
          named
          keys="Enter"
          onClick={() => (own(one) ? space.current?.edit(one.id) : open(one))}
        />
      )}
      {one?.kind === 'article' && !!one.keptId && (
        <Tool name="highlighter" label={w.marks} onClick={() => void layMarks(one)} />
      )}
      {chosen.every((c) => c.kind === 'note') && (
        <Hues
          words={words}
          value={one ? (one.hue ?? '') : undefined}
          onPick={(to) => {
            setHue(to)
            keepLook({ hue: to })
            change({ cards: chosen.map((c) => ({ id: c.id, hue: to })) })
          }}
        />
      )}
      {one && <Tool name="spline" label={w.tie} named keys="L" onClick={() => space.current?.tie(one.id)} />}
      {chosen.length > 1 && (
        <Order words={words} open={ordering} links={!!table?.links.length} onOpen={setOrdering} onPick={arrange} />
      )}
      <Tool name="file-text" label={w.intoText} named onClick={() => intoText(chosen)} />
      <Tool name="x" label={w.off} keys="Delete" onClick={() => takeOff(selected)} />
    </>
  ) : (
    <>
      {(wide || !bare || view === 'space') && (
        <Tool name="plus" label={w.add} named="always" on={offers} onClick={() => openOffers(!offers)} />
      )}
      <Tool name="sticky-note" label={w.note} named keys="N" onClick={() => space.current?.write('note')} />
      <Tool name="heading" label={w.heading} named keys="H" onClick={() => space.current?.write('heading')} />
      {cards.length > 1 && (
        <Order words={words} open={ordering} links={!!table?.links.length} onOpen={setOrdering} onPick={arrange} />
      )}
      {(undo || redo) && (
        <>
          <span aria-hidden="true" className="mx-1 h-5 w-px bg-(--ot-border)" />
          <Tool name="undo-2" label={words.undo} keys="Mod+Z" off={!undo} onClick={back(undo)} />
          <Tool name="redo-2" label={w.redo} keys="Shift+Mod+Z" off={!redo} onClick={back(redo)} />
        </>
      )}
    </>
  )

  const notice =
    trouble === 'page' ? (
      <Notice
        tone="warning"
        action={
          <span className="flex">
            <Button variant="link" size="sm" className="px-2!" onClick={() => void settle(true)}>
              {w.mine}
            </Button>
            <Button variant="link" size="sm" className="px-2!" onClick={() => void settle(false)}>
              {w.theirs}
            </Button>
          </span>
        }
      >
        {w.elsewhere}
      </Notice>
    ) : trouble === 'unsaved' ? (
      <Notice tone="warning">{w.unsaved}</Notice>
    ) : says || (typeof trouble === 'object' && table) ? (
      <Notice
        tone="warning"
        action={
          <Button
            variant="ghost"
            size="sm"
            className="ui-btn--icon"
            aria-label={words.close}
            onClick={() => {
              setSays('')
              quiet()
            }}
          >
            <Icon name="x" />
          </Button>
        }
      >
        {says || (typeof trouble === 'object' && trouble.says)}
      </Notice>
    ) : null

  const shared = {
    ref: space,
    words,
    hue: hue || undefined,
    selected,
    label: w.space,
    onSelect: choose,
    onChange: change,
    onOpen: open,
  }
  const writing = table && (
    <Writing
      ref={pane}
      table={table}
      words={words}
      lang={lang}
      dropAt={drag?.into}
      onPage={(page, of) => change({ page }, of)}
      onCaret={(at) => (caret.current = at)}
      onCard={(card) => {
        if (!wide) return
        if (cards.some((c) => c.id === card)) choose([card])
        requestAnimationFrame(() => space.current?.see([card]))
      }}
      onGrab={(card, e) => grab(card, e, 'text')}
      onProblem={fail}
    />
  )
  const list = table && (
    <Offers
      table={id}
      there={cards}
      words={words}
      onAdd={(c) => {
        if (!wide) setAdding(true)
        return layCard(c)
      }}
      onGrab={wide && view === 'space' ? (c, e) => grab(c, e, 'offers') : undefined}
      onProblem={fail}
    />
  )
  return (
    <main
      aria-label={name}
      className="flex min-w-0 flex-1 flex-col bg-surface max-lg:mb-[calc(-6.5rem-env(safe-area-inset-bottom))] max-lg:h-[calc(100dvh-var(--player-room,0px))] lg:min-h-0"
    >
      <header className="flex shrink-0 flex-wrap items-center gap-x-1 gap-y-2 border-b border-soft px-3 py-2 max-lg:px-4 max-lg:pt-[calc(0.75rem+env(safe-area-inset-top))]">
        <Button
          variant="ghost"
          size="sm"
          className="ui-btn--icon max-lg:-ms-2 max-lg:size-11"
          aria-label={w.title}
          onClick={onBack}
        >
          <Icon name="arrow-left" />
        </Button>
        {table ? (
          <>
            <Name key={table.id} name={table.name} words={words} onName={(to) => change({ name: to })} />
            <HelpLink words={words} page="tables" topic={w.one} className="max-lg:hidden" />
            <span className="flex-1 max-lg:hidden" />
          </>
        ) : (
          <span className="flex-1" />
        )}
        {table && (
          <>
            <Button
              variant="ghost"
              size="sm"
              className="max-lg:hidden"
              aria-pressed={text}
              onClick={() => openText(!text)}
            >
              <Icon name="file-text" />
              {w.text}
            </Button>
            <ListMenu words={words} title={name} acts={acts} />
          </>
        )}
        <MenuButton words={words} onMenu={onMenu} className="me-0!" />
        {table && (
          <SegmentedControl
            label={w.views}
            className="w-full *:min-h-11 lg:hidden"
            value={view}
            onChange={show}
            options={(['column', 'space', 'text'] as const).map((v) => ({ id: v, label: w.view[v] }))}
          />
        )}
      </header>
      {!table ? (
        trouble && (
          <div className="flex flex-1 flex-col items-center gap-4 px-6 pt-24 text-center">
            <p role="status" className="text-body text-muted">
              {trouble === 'gone' ? w.gone : words.offline}
            </p>
            <Button onClick={onBack}>{w.title}</Button>
          </div>
        )
      ) : (
        <div className="flex min-h-0 flex-1">
          {wide && offers && (
            <aside aria-label={w.add} className="flex w-80 shrink-0 flex-col border-e border-soft pt-3">
              {list}
            </aside>
          )}
          {!wide && view === 'text' ? (
            writing
          ) : (
            <div className="relative min-h-0 min-w-0 flex-1">
              {view === 'column' && !wide && bare && !offers ? (
                <div className="absolute inset-0 flex flex-col pt-4 pb-44">{list}</div>
              ) : view === 'column' ? (
                <Column {...shared} table={table} />
              ) : (
                <Space
                  {...shared}
                  table={table}
                  numbers={numbers || undefined}
                  away={away}
                  onRemove={takeOff}
                  onDrag={dragged}
                  onUndo={back(undo)}
                  onRedo={back(redo)}
                />
              )}
              {notice && (
                <div className="absolute inset-x-3 top-3 z-raised mx-auto max-w-md" role="status">
                  {notice}
                </div>
              )}
              <div
                role="toolbar"
                aria-label={w.one}
                aria-busy={busy}
                className="@container pointer-events-none absolute inset-x-0 bottom-4 z-raised flex justify-center px-3 max-lg:bottom-[calc(6.25rem+env(safe-area-inset-bottom))]"
              >
                {view === 'column' && (
                  <div aria-hidden="true" className="absolute inset-x-0 -top-10 -bottom-4 h-auto! bar-fade" />
                )}
                <div className="pointer-events-auto relative flex max-w-full items-center gap-0.5 rounded-surface border border-default bg-pop p-1 shadow-3">
                  {tools}
                </div>
              </div>
              {view === 'space' && cards.length > 0 && (
                <div className="absolute end-3 bottom-4 z-raised flex flex-col overflow-hidden rounded-control border border-default bg-surface shadow-2 max-lg:top-3 max-lg:bottom-auto">
                  <Near name="plus" label={words.galaxy.zoomIn} onClick={() => space.current?.zoom(1.35)} />
                  <Near name="minus" label={words.galaxy.zoomOut} onClick={() => space.current?.zoom(1 / 1.35)} />
                  <Near name="maximize" label={words.galaxy.whole} always onClick={() => space.current?.see()} />
                </div>
              )}
            </div>
          )}
          {beside && <div className="flex w-[min(26rem,40%)] shrink-0 border-s border-soft">{writing}</div>}
        </div>
      )}
      {!wide && offers && table && (
        <Dialog title={w.add} words={words} onClose={() => setAdding(false)} sheet>
          <div className="-mx-3 flex h-[68dvh] flex-col">{list}</div>
        </Dialog>
      )}
      {removing && (
        <Dialog title={w.remove} words={words} onClose={() => setRemoving(false)}>
          <p className="text-body text-default">{w.removeAsk}</p>
          <div className="flex justify-end gap-2">
            <Button onClick={() => setRemoving(false)}>{words.cancel}</Button>
            <Button
              variant="danger"
              onClick={() => {
                setRemoving(false)
                api.removeTable(id).then(onBack, fail)
              }}
            >
              {w.remove}
            </Button>
          </div>
        </Dialog>
      )}
      {drag && (
        <div
          aria-hidden="true"
          style={{ left: drag.at.x, top: drag.at.y }}
          className="pointer-events-none fixed z-overlay w-60 -translate-x-1/3 -translate-y-4 rotate-1 opacity-90"
        >
          <CardFace card={drag.card} words={words} />
        </div>
      )}
    </main>
  )
}

/** The table's name, written in its place. */
function Name({ name, words, onName }: { name: string; words: Words; onName: (to: string) => void }) {
  const [text, setText] = useState<string>()
  const w = words.tables
  return (
    <h1 className="min-w-0 max-lg:flex-1">
      <input
        value={text ?? name}
        maxLength={120}
        aria-label={w.name}
        placeholder={w.untitled}
        onFocus={() => setText(name)}
        onChange={(e) => setText(e.target.value)}
        onKeyDown={(e) => {
          if (e.key !== 'Enter' && e.key !== 'Escape') return
          if (e.key === 'Escape') e.currentTarget.value = name
          e.currentTarget.blur()
        }}
        onBlur={(e) => {
          const to = e.target.value.trim().replace(/\s+/g, ' ')
          setText(undefined)
          if (to !== name) onName(to)
        }}
        className="field-sizing-content max-w-full min-w-40 truncate rounded-control bg-transparent px-2 py-1 font-serif text-[1.25rem] leading-7 text-strong outline-none placeholder:text-faint hover:bg-hover focus:bg-sunken"
      />
    </h1>
  )
}

function Tool({
  name,
  label,
  named,
  keys,
  on,
  off,
  onClick,
}: {
  name: IconName
  label: string
  /** Its name is beside it where there is room, or always. */
  named?: boolean | 'always'
  keys?: string
  on?: boolean
  off?: boolean
  onClick?: () => void
}) {
  return (
    <Button
      variant="ghost"
      size="sm"
      className={
        named === 'always'
          ? 'max-lg:min-h-11'
          : `ui-btn--icon max-lg:size-11 ${named ? '@2xl:w-auto! @2xl:px-2.5!' : ''}`
      }
      aria-label={label}
      aria-keyshortcuts={keys}
      aria-pressed={on}
      disabled={off}
      onClick={onClick}
    >
      <Icon name={name} />
      {named && <span className={named === 'always' ? '' : 'hidden @2xl:inline'}>{label}</span>}
    </Button>
  )
}

function Near({
  name,
  label,
  always,
  onClick,
}: {
  name: IconName
  label: string
  always?: boolean
  onClick: () => void
}) {
  return (
    <button
      type="button"
      aria-label={label}
      onClick={onClick}
      className={`flex size-9 cursor-pointer items-center justify-center text-muted hover:bg-hover hover:text-strong max-lg:size-11 ${always ? '' : 'max-lg:hidden'}`}
    >
      <Icon name={name} />
    </button>
  )
}

/** The ways to put the cards in order. */
function Order({
  words,
  open,
  links,
  onOpen,
  onPick,
}: {
  words: Words
  open: boolean
  links: boolean
  onOpen: (open: boolean) => void
  onPick: (by: 'meaning' | 'links') => void
}) {
  const w = words.tables
  return (
    <span className="relative flex">
      <Tool
        name="layout-grid"
        label={w.arrange}
        named
        on={open || undefined}
        // Without links there is one way.
        onClick={() => (links ? onOpen(!open) : onPick('meaning'))}
      />
      {open && (
        <Popover onClose={() => onOpen(false)} className="top-auto! bottom-full mt-0! mb-2 w-44">
          <div role="menu" aria-label={w.arrange}>
            <MenuItem onClick={() => onPick('meaning')}>{w.byMeaning}</MenuItem>
            <MenuItem onClick={() => onPick('links')}>{w.byLinks}</MenuItem>
          </div>
        </Popover>
      )}
    </span>
  )
}

/** The colours of a note, in the bar. */
function Hues({ words, value, onPick }: { words: Words; value?: NoteHue | ''; onPick: (hue: NoteHue | '') => void }) {
  const [open, setOpen] = useState(false)
  const w = words.tables
  return (
    <span className="relative flex">
      <Button
        variant="ghost"
        size="sm"
        className="ui-btn--icon max-lg:size-11"
        aria-label={w.colours}
        aria-haspopup="menu"
        aria-expanded={open}
        onClick={() => setOpen(!open)}
      >
        <Dot hue={value ?? ''} />
      </Button>
      {open && (
        <Popover
          onClose={() => setOpen(false)}
          className="top-auto! bottom-full end-auto! left-1/2 mt-0! mb-2 w-max -translate-x-1/2 max-lg:-translate-x-2/5"
        >
          <div role="menu" aria-label={w.colours} className="flex">
            {(['', ...HUES] as const).map((h) => (
              <button
                key={h}
                type="button"
                role="menuitemradio"
                aria-checked={value === h}
                aria-label={w.hues[h || 'none']}
                onClick={() => {
                  setOpen(false)
                  onPick(h)
                }}
                className={`flex size-8 cursor-pointer items-center justify-center rounded-control hover:bg-hover max-lg:size-11 ${value === h ? 'bg-selected' : ''}`}
              >
                <Dot hue={h} />
              </button>
            ))}
          </div>
        </Popover>
      )}
    </span>
  )
}

const Dot = ({ hue }: { hue: NoteHue | '' }) => (
  <span
    aria-hidden="true"
    data-hue={hue || undefined}
    className={`note-hue size-4 rounded-full border ${hue ? 'border-transparent bg-hue-solid' : 'border-strong bg-surface'}`}
  />
)
