import type { PDFDocumentProxy, RenderTask } from 'pdfjs-dist'
import { useEffect, useLayoutEffect, useRef, useState, type FormEvent } from 'react'
import type { Words } from '../i18n/words'
import { Button, Icon, Problem } from '../ui'

/** How much larger than the text's column a page can be drawn. */
const ZOOMS = [1, 1.5, 2, 3]
/** The most a canvas holds on a phone (Safari's limit), in pixels. */
const CANVAS = 16_000_000
/** The tools above the article, and a little air: a page put at the top starts below them. */
const TOP = 'scroll-mt-14'
/** A4, until the first page says how tall it is. */
const PAPER = 297 / 210

/** The pages of a PDF as they are, one under the other, as wide as the text would be. Only those close to the screen are
 * drawn, so that a book of a thousand is as light as a letter. */
export function PdfPages({
  words,
  url,
  page,
  away,
  onPage,
  onEnd,
}: {
  words: Words
  url: string
  /** The page one is on: the first time, the one to start from. */
  page: number
  /** The person reads on: the page number and the zoom leave with the tools above. */
  away: boolean
  onPage: (n: number) => void
  /** The end of the last page came into view. */
  onEnd: () => void
}) {
  const [doc, setDoc] = useState<PDFDocumentProxy>()
  const [failed, setFailed] = useState(false)
  const [paper, setPaper] = useState(PAPER)
  const [zoom, setZoom] = useState(1)
  /** Of the text's column, and of the window around it that larger pages can take. */
  const [{ width, room }, setSize] = useState({ width: 0, room: 0 })
  /** The pages on the screen, first and last. */
  const [seen, setSeen] = useState<[number, number]>([page, page])
  const box = useRef<HTMLDivElement>(null)
  const pages = useRef<HTMLDivElement>(null)
  const told = useRef({ onPage, onEnd })
  useEffect(() => {
    told.current = { onPage, onEnd }
  })

  useEffect(() => {
    let left = false
    let close = () => {}
    const open = async () => {
      const task = (await import('./pdf')).openPDF(url)
      close = () => void task.destroy().catch(() => {})
      if (left) return close()
      const doc = await task.promise
      const { width, height } = (await doc.getPage(1)).getViewport({ scale: 1 })
      if (left) return
      setPaper(height / width)
      setDoc(doc)
    }
    open().catch(() => !left && setFailed(true))
    return () => {
      left = true
      close()
    }
  }, [url])

  useLayoutEffect(() => {
    const pane = box.current!.closest('article')
    const measure = () => {
      if (!box.current) return
      const width = box.current.clientWidth
      const r = box.current.getBoundingClientRect()
      const left = pane?.getBoundingClientRect().left ?? r.left
      const beside = Math.min(r.left - left, left + (pane?.clientWidth ?? 0) - r.right)
      setSize({ width, room: width + 2 * Math.max(0, beside) })
    }
    measure()
    if (typeof ResizeObserver === 'undefined') return
    const o = new ResizeObserver(measure)
    o.observe(box.current!)
    if (pane) o.observe(pane)
    return () => o.disconnect()
  }, [])

  const go = (n: number) => pages.current?.children[n - 1]?.scrollIntoView()

  const start = useRef(page)
  useLayoutEffect(() => {
    if (doc && start.current > 1) go(start.current)
  }, [doc])

  useEffect(() => {
    if (!doc) return
    let frame = 0
    let still = 0
    const look = () => {
      frame = 0
      const all = [...(pages.current?.children ?? [])].map((p) => p.getBoundingClientRect())
      const first = all.findIndex((r) => r.bottom > 0)
      if (first < 0) return
      const below = all.findIndex((r) => r.top >= window.innerHeight)
      const last = Math.max(first, (below < 0 ? all.length : below) - 1)
      setSeen((was) => (was[0] === first + 1 && was[1] === last + 1 ? was : [first + 1, last + 1]))
      // The page one is on is the one that crosses the middle of the screen.
      const middle = all.findIndex((r) => r.bottom > window.innerHeight / 2)
      told.current.onPage(middle < 0 ? all.length : middle + 1)
    }
    const ended = () => {
      const last = pages.current?.lastElementChild
      if (last && last.getBoundingClientRect().bottom <= window.innerHeight) told.current.onEnd()
    }
    const moved = () => {
      frame ||= requestAnimationFrame(look)
      clearTimeout(still)
      still = window.setTimeout(ended, 300)
    }
    look()
    document.addEventListener('scroll', moved, { capture: true, passive: true })
    window.addEventListener('resize', moved)
    return () => {
      document.removeEventListener('scroll', moved, { capture: true })
      window.removeEventListener('resize', moved)
      cancelAnimationFrame(frame)
      clearTimeout(still)
    }
  }, [doc, zoom, width])

  /** What is in the middle of the screen when the size changes: the page, how far down it, and how far across. */
  const held = useRef<{ n: number; at: number; across: number } | undefined>(undefined)
  /** A new size moves the page: the zoom stays under the finger until the person moves it. */
  const [sizing, setSizing] = useState(false)
  useEffect(() => {
    if (!sizing) return
    const moves = () => setSizing(false)
    window.addEventListener('touchmove', moves, { passive: true })
    window.addEventListener('wheel', moves, { passive: true })
    return () => {
      window.removeEventListener('touchmove', moves)
      window.removeEventListener('wheel', moves)
    }
  }, [sizing])
  const resize = (to: number) => {
    setSizing(true)
    const r = pages.current!.children[page - 1].getBoundingClientRect()
    const wide = pages.current!.parentElement!
    held.current = {
      n: page,
      at: (window.innerHeight / 2 - r.top) / r.height,
      // From the whole page one starts at the left, where its lines do.
      across: wide.scrollWidth > wide.clientWidth ? (wide.scrollLeft + wide.clientWidth / 2) / wide.scrollWidth : 0,
    }
    setZoom(to)
  }
  useLayoutEffect(() => {
    const was = held.current
    const all = pages.current
    if (!was || !all) return
    held.current = undefined
    const wide = all.parentElement!
    wide.scrollLeft = was.across * wide.scrollWidth - wide.clientWidth / 2
    // Above the first page, the title stays where it is.
    if (was.at < 0) return
    const r = all.children[was.n - 1].getBoundingClientRect()
    // The article's own pane scrolls on a computer, the page on a phone.
    const pane = all.closest('article')
    const scroller = pane && pane.scrollHeight > pane.clientHeight ? pane : document.scrollingElement
    if (scroller) scroller.scrollTop += r.top + was.at * r.height - window.innerHeight / 2
  }, [zoom])

  const step = ZOOMS.indexOf(zoom)
  const hidden = away && !sizing
  const shown = Math.min(width * zoom, room)
  return (
    <div ref={box} className="max-lg:-mx-5">
      {failed ? (
        <div className="max-lg:px-5">
          <Problem>{words.filePagesFailed}</Problem>
        </div>
      ) : !doc ? (
        <p role="status" aria-busy className="text-meta text-muted max-lg:px-5">
          {words.filePagesOpening}
        </p>
      ) : (
        <>
          <div
            className={`pointer-events-none sticky top-14 z-10 mb-3 flex justify-end max-lg:px-5 transition-opacity duration-(--duration-emphasis) ease-calm focus-within:opacity-100 max-lg:top-[calc(3.5rem+env(safe-area-inset-top))] motion-reduce:transition-none ${hidden ? 'opacity-0' : ''}`}
          >
            <div
              className={`flex items-center gap-1 rounded-full border border-soft bg-pop p-1 text-meta text-muted shadow-2 max-lg:text-prose focus-within:pointer-events-auto ${hidden ? '' : 'pointer-events-auto'}`}
            >
              <GoTo words={words} at={page} all={doc.numPages} onGo={go} />
              <span aria-hidden className="h-4 border-l border-soft" />
              <Zoom label={words.galaxy.zoomOut} icon="minus" to={ZOOMS[step - 1]} onZoom={resize} />
              <button
                type="button"
                aria-label={words.zoomReset(zoom * 100)}
                disabled={step === 0}
                onClick={() => resize(1)}
                className="min-w-11 cursor-pointer rounded-control text-center tabular-nums hover:text-strong disabled:cursor-default disabled:hover:text-muted max-lg:min-h-11"
              >
                {zoom * 100}%
              </button>
              <Zoom label={words.galaxy.zoomIn} icon="plus" to={ZOOMS[step + 1]} onZoom={resize} />
            </div>
          </div>
          {/* Larger pages take the window around the column, and move sideways once it is full. */}
          <div
            className="touch-auto overflow-x-auto bg-sunken"
            style={{ width: shown, marginLeft: (width - shown) / 2 }}
          >
            <div ref={pages} className="flex w-max flex-col gap-3">
              {Array.from({ length: doc.numPages }, (_, i) => (
                <Page
                  key={i}
                  doc={doc}
                  n={i + 1}
                  label={words.filePage(i + 1, doc.numPages)}
                  paper={paper}
                  width={width * zoom}
                  near={i + 1 >= seen[0] - 1 && i + 1 <= seen[1] + 1}
                />
              ))}
            </div>
          </div>
        </>
      )}
    </div>
  )
}

function Zoom({
  label,
  icon,
  to,
  onZoom,
}: {
  label: string
  icon: 'plus' | 'minus'
  to?: number
  onZoom: (to: number) => void
}) {
  return (
    <Button
      variant="ghost"
      size="sm"
      className="ui-btn--icon"
      aria-label={label}
      data-tip={label}
      disabled={!to}
      onClick={() => to && onZoom(to)}
    >
      <Icon name={icon} />
    </Button>
  )
}

/** The page in view, of how many: another number written in it goes there. */
function GoTo({ words, at, all, onGo }: { words: Words; at: number; all: number; onGo: (n: number) => void }) {
  const [typed, setTyped] = useState<string>()
  const field = useRef<HTMLInputElement>(null)
  const submit = (e: FormEvent) => {
    e.preventDefault()
    const n = Math.round(Number(typed))
    if (typed && n >= 1) onGo(Math.min(n, all))
    setTyped(undefined)
    // The page is what one looks at now: the tools can leave.
    field.current?.blur()
  }
  return (
    <form onSubmit={submit} className="flex items-center gap-1 pr-2 pl-1 tabular-nums">
      <input
        ref={field}
        value={typed ?? at}
        onChange={(e) => setTyped(e.target.value)}
        onFocus={(e) => e.target.select()}
        onBlur={() => setTyped(undefined)}
        aria-label={words.filePageGo(all)}
        inputMode="numeric"
        maxLength={5}
        style={{ width: `${Math.max(2, String(all).length) + 1.5}ch` }}
        className="rounded-full bg-transparent px-1 text-right text-strong outline-none hover:bg-hover focus-visible:ring-2 focus-visible:ring-focus focus-visible:ring-inset max-lg:min-h-11"
      />
      <span aria-hidden>/ {all}</span>
    </form>
  )
}

/** One page: as tall as it will be from the start, and drawn while it is near the screen. */
function Page({
  doc,
  n,
  label,
  paper,
  width,
  near,
}: {
  doc: PDFDocumentProxy
  n: number
  label: string
  /** The height of the first page for its width: most pages have the same. */
  paper: number
  width: number
  near: boolean
}) {
  const box = useRef<HTMLDivElement>(null)
  const [own, setOwn] = useState<number>()
  /** Drawn, or as much of it as can be. */
  const [done, setDone] = useState(false)
  useEffect(() => {
    if (!near || !width) return
    let left = false
    let task: RenderTask | undefined
    const draw = async () => {
      const page = await doc.getPage(n)
      if (left) return
      const flat = page.getViewport({ scale: 1 })
      setOwn(flat.height / flat.width)
      const fits = Math.sqrt(CANVAS / (flat.width * flat.height))
      const viewport = page.getViewport({
        scale: Math.min((width / flat.width) * (window.devicePixelRatio || 1), fits),
      })
      const canvas = document.createElement('canvas')
      canvas.width = Math.floor(viewport.width)
      canvas.height = Math.floor(viewport.height)
      canvas.className = 'block size-full'
      task = page.render({ canvas, viewport })
      await task.promise
      // What was drawn at another size stays until this one is ready.
      if (!left) box.current?.replaceChildren(canvas)
    }
    draw()
      .catch(() => {}) // left before it was done, or a page that is broken: the others go on
      .finally(() => !left && setDone(true))
    return () => {
      left = true
      task?.cancel()
    }
  }, [doc, n, width, near])
  useEffect(() => {
    if (!near) box.current?.replaceChildren()
  }, [near])
  return (
    <div
      ref={box}
      role="img"
      aria-label={label}
      aria-busy={near && !done}
      className={`${TOP} border border-soft bg-paper`}
      style={{ width, height: width * (own ?? paper) }}
    />
  )
}
