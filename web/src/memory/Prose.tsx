import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import type { ItemName, Mark } from '../api'
import type { Words } from '../i18n/words'
import { Button, copyText, Icon } from '../ui'
import { showNames } from '../atlas/quietNames'
import { bring, pagesOf } from '../reader/places'
import { useLayOn } from '../tables/laying'
import { AskPassage, type AskAbout } from './AskPassage'
import type { From } from './out'
import { QuotePicture } from './QuotePicture'
import { NoteCard } from '../rich/NoteCard'
import { colourCode } from '../rich/code'
import { copied as sayCopied, dress, missing, playHere } from '../rich/dress'
import { noteOf, placeOf } from '../rich/notes'
import { PictureViewer } from '../rich/PictureViewer'
import { isPicture, pictureOf, picturesIn, type Picture } from '../rich/pictures'
import { loadDrawer } from '../rich/tex'
import { useHand } from './useHand'
import { layBeside, paint, selected, unpaint, writeBeside } from './marks'

/** Where something stands over the text: from the corner of its box, or of the window when the text is in pages, whose box
 * is cut in columns. */
type Place = { x: number; y: number; fixed: boolean }
type Bar = Place & { quote: string; at: number; under?: boolean; mode?: 'note' | 'ask' }

/** How tall the note of a highlight is: in pages it stays above the foot of the window. */
const NOTE = 190

/** The highest a bar may start in the window: under the tools of the article, with its own height. */
const BAR = 112

/** The text of an article, sanitised by the server, with the person's highlights painted in it. Selecting words shows
 * a small bar: highlight, highlight with a note, copy as a quote, ask the AI. A highlight, clicked, shows its note to change or the
 * way to take it away. Without onMark the text is only shown. */
export function Prose({
  words,
  html,
  marks = [],
  quotes = false,
  cite,
  from,
  address,
  names,
  onName,
  onMark,
  onNote,
  onUnmark,
  onAsk,
}: {
  words: Words
  html: string
  marks?: Mark[]
  /** The text is only quotes, a paragraph each: they are shown as such, not painted over. */
  quotes?: boolean
  /** How a copied quote names where it is from. */
  cite: string
  /** What a picture of a highlight says under it; absent, there are no pictures. */
  from?: From
  /** Where the text is on the web: a link there to a place of it stays in the text. */
  address?: string
  /** The names in it that lead to other articles, and opening one. */
  names?: ItemName[]
  onName?: (e: ItemName) => void
  onMark?: (quote: string, at: number, note: string) => void
  onNote?: (id: number, note: string) => void
  onUnmark?: (id: number) => void
  /** Asks the person's AI about the words selected; absent without one. */
  onAsk?: AskAbout
}) {
  const layOn = useLayOn()
  const text = useRef<HTMLDivElement>(null)
  const box = useRef<HTMLDivElement>(null)
  const [bar, setBar] = useState<Bar | null>(null)
  const [note, setNote] = useState('')
  const [open, setOpen] = useState<(Place & { mark: Mark }) | null>(null)
  const [picture, setPicture] = useState('')
  /** A note of the text, shown where its number is. */
  const [aside, setAside] = useState<{ note: HTMLElement; link: HTMLElement; to: HTMLElement; hovered?: boolean }>()
  /** Where one was before a link took them elsewhere in the text. */
  const [left, setLeft] = useState<HTMLElement>()
  const [drawn, setDrawn] = useState(0)
  /** The pictures being looked at, and the first of them. */
  const [looked, setLooked] = useState<{ all: Picture[]; at: number }>()
  const [copied, setCopied] = useState(false)

  useLayoutEffect(() => {
    const root = text.current
    if (!root) return
    unpaint(root)
    let here = true
    if (!dress(root, words))
      loadDrawer().then(
        () => here && setDrawn((n) => n + 1),
        () => {}, // without a network the formulas stay as they were written
      )
    paint(root, marks)
    writeBeside(root, marks, words.note)
    const unnamed = names ? showNames(root, names) : undefined
    const plain = colourCode(root)
    const leave = () => {
      here = false
      plain()
      unnamed?.()
    }
    if (!root.querySelector('[data-beside]')) return leave
    layBeside(root)
    if (typeof ResizeObserver === 'undefined') return leave
    // Images that arrive, another size of text, a window made narrower: the words move, and their notes with them.
    const watch = new ResizeObserver(() => layBeside(root))
    watch.observe(root)
    const page = root.closest('article')
    if (page) watch.observe(page)
    return () => {
      leave()
      watch.disconnect()
    }
  }, [html, marks, words, drawn, names])

  // Another text has other notes.
  const [of, setOf] = useState(html)
  if (of !== html) {
    setOf(html)
    setAside(undefined)
    setLeft(undefined)
  }

  // A picture that does not come says so once, and an error does not go up to what holds it.
  useEffect(() => {
    const root = text.current!
    const gone = (e: Event) => e.target instanceof HTMLImageElement && missing(e.target)
    root.addEventListener('error', gone, true)
    for (const img of root.querySelectorAll('img')) if (img.complete && img.src && !img.naturalWidth) missing(img)
    return () => root.removeEventListener('error', gone, true)
  }, [html])

  // A selection that ends inside the text shows the bar near it; any other click hides it.
  useEffect(() => {
    if (!onMark) return
    const show = () => {
      const root = text.current
      const at = root && selected(root)
      if (!at || !box.current) {
        setBar((b) => (b?.mode ? b : null))
        return
      }
      const r = window.getSelection()!.getRangeAt(0).getBoundingClientRect()
      // Of a long selection the first line may be out of view: the bar stays in it, under the tools of the article.
      setBar({ ...at, ...over(r, Math.max(r.top, BAR)) })
      setNote('')
      setCopied(false)
    }
    document.addEventListener('selectionchange', show)
    return () => document.removeEventListener('selectionchange', show)
  }, [onMark])

  function click(e: React.MouseEvent) {
    const on = e.target as HTMLElement
    const copy = on.closest<HTMLElement>('.code-copy')
    if (copy)
      return void copyText(copy.parentElement!.querySelector('pre')!.textContent ?? '').then(
        (done) => done && sayCopied(copy, words.copied),
      )
    const link = on.closest<HTMLElement>('a[href]')
    // A link around a picture, pressed or with the keyboard, is the picture's: the viewer has the way to where it led.
    const img = on instanceof HTMLImageElement ? on : on === link ? pictureAlone(link) : undefined
    if (img && !e.ctrlKey && !e.metaKey && !e.shiftKey && isPicture(img)) {
      e.preventDefault()
      return look(img)
    }
    if (!link) {
      const named = on.closest<HTMLElement>('[data-name]')
      const name = named && names?.find((n) => String(n.id) === named.dataset.name)
      // Words being selected are not a name being pressed.
      if (name && window.getSelection()?.isCollapsed !== false) return onName?.(name)
      return clickMark(e)
    }
    // With a key held a link is for the browser: another tab, another window.
    if (e.ctrlKey || e.metaKey || e.shiftKey) return
    if (link.classList.contains('video-still') && playHere(link)) return e.preventDefault()
    const to = text.current && placeOf(text.current, link, address)
    if (!to) return link.getAttribute('href')!.startsWith('#') ? e.preventDefault() : undefined
    // A place in this same text: a chapter from the contents, a note and back. The address of the app stays.
    e.preventDefault()
    const note = noteOf(link, to)
    if (note) return setAside({ note, link, to })
    jump(link, to)
  }

  function look(img: HTMLImageElement) {
    const all = picturesIn(text.current!)
    setLooked({ all: all.map(pictureOf), at: all.indexOf(img) })
  }

  function jump(from: HTMLElement, to: HTMLElement) {
    setAside(undefined)
    goTo(to)
    setLeft(from)
  }

  // On a computer the pointer that stands on a number is enough.
  const standing = useRef(0)
  useEffect(() => () => clearTimeout(standing.current), [])
  function stand(e: React.PointerEvent) {
    clearTimeout(standing.current)
    const link = (e.target as HTMLElement).closest<HTMLElement>('a[href*="#"]')
    if (!link || e.pointerType !== 'mouse' || e.buttons || aside) return
    standing.current = window.setTimeout(() => {
      const to = text.current && link.isConnected && placeOf(text.current, link, address)
      const note = to && noteOf(link, to)
      if (note && link.matches(':hover')) setAside({ note, link, to, hovered: true })
    }, 250)
  }

  function clickMark(e: React.MouseEvent) {
    const el = (e.target as HTMLElement).closest('mark[data-mark], [data-beside]') as HTMLElement | null
    const m = el && marks.find((x) => String(x.id) === (el.dataset.mark ?? el.dataset.beside))
    if (m) openNote(m, el)
  }

  function openNote(m: Mark, el: Element) {
    const r = el.getBoundingClientRect()
    setBar(null)
    setOpen({ mark: m, ...over(r, pagesOf(el) ? Math.min(r.bottom, window.innerHeight - NOTE) : r.bottom) })
    setNote(m.note ?? '')
  }

  function mark(withNote: string) {
    if (!bar || !onMark) return
    onMark(bar.quote, bar.at, withNote.trim())
    setBar(null)
    window.getSelection()?.removeAllRanges()
  }

  async function copy() {
    if (!bar) return
    setCopied(await copyText(`“${bar.quote}” — ${cite}`))
  }

  /** Where something of these words stands over the text. */
  function over(r: DOMRect, y: number): Place {
    const fixed = !!pagesOf(box.current)
    const o = fixed ? { left: 0, top: 0 } : box.current!.getBoundingClientRect()
    return { x: r.left - o.left + r.width / 2, y: y - o.top, fixed }
  }

  useHand({
    text,
    marks,
    on: !!onMark,
    busy: !!bar || !!open,
    onMark: (quote, at) => onMark?.(quote, at, ''),
    onUnmark,
    onNote: (chosen, r) => {
      setNote('')
      setOpen(null)
      setBar({ ...chosen, ...over(r, Math.min(r.bottom, window.innerHeight - NOTE)), mode: 'note', under: true })
    },
    onOpen: (m, p) => openNote(m, p),
    onLeave: () => {
      setBar(null)
      setOpen(null)
      window.getSelection()?.removeAllRanges()
    },
  })

  const below = (x: number, y: number) => ({ left: `clamp(0px, ${x}px - 9rem, 100% - 18rem)`, top: y + 6 })

  return (
    <div ref={box} className="relative">
      {/* Sanitised by the server (internal/content); the content policy blocks any script besides. */}
      <div
        ref={text}
        className={`article relative text-default ${quotes ? 'article--quotes' : ''}`}
        onClick={click}
        onPointerOver={stand}
        onKeyDown={(e) => {
          if (!(e.target instanceof HTMLImageElement) || (e.key !== 'Enter' && e.key !== ' ')) return
          e.preventDefault()
          e.stopPropagation()
          look(e.target)
        }}
        dangerouslySetInnerHTML={{ __html: html }}
      />
      {bar && (
        <div
          role="toolbar"
          aria-label={words.selection}
          style={{ '--x': `${bar.x}px`, '--y': `${bar.y}px` } as React.CSSProperties}
          className={`fixed inset-x-4 bottom-6 z-overlay flex flex-col gap-2 rounded-control border border-default bg-surface p-1 shadow-2 ${bar.under ? `${bar.fixed ? '' : 'lg:absolute'} lg:top-[calc(var(--y)_+_6px)] lg:bottom-auto` : bar.fixed ? 'lg:bottom-[calc(100vh_-_var(--y)_+_6px)]' : 'lg:absolute lg:bottom-[calc(100%_-_var(--y)_+_6px)]'} lg:right-auto lg:left-[clamp(0px,calc(var(--x)_-_9rem),calc(100%_-_18rem))] lg:w-[18rem]`}
        >
          {bar.mode === 'ask' && onAsk ? (
            <AskPassage
              key={`${bar.at} ${bar.quote}`}
              words={words}
              quote={bar.quote}
              onAsk={onAsk}
              onKeep={(answer) => mark(answer.slice(0, 4000))}
              onClose={() => setBar(null)}
            />
          ) : bar.mode === 'note' ? (
            <form
              className="flex flex-col gap-2 p-1"
              onSubmit={(e) => {
                e.preventDefault()
                mark(note)
              }}
            >
              <textarea
                autoFocus
                value={note}
                onChange={(e) => setNote(e.target.value)}
                aria-label={words.note}
                placeholder={words.notePlaceholder}
                maxLength={4000}
                rows={3}
                className="w-full resize-none rounded-control bg-sunken px-2 py-1.5 text-body outline-none"
              />
              <div className="flex justify-end gap-1">
                <Button size="sm" variant="ghost" onClick={() => setBar(null)}>
                  {words.cancel}
                </Button>
                <Button size="sm" variant="primary" type="submit">
                  {words.save}
                </Button>
              </div>
            </form>
          ) : (
            <div className="flex items-center justify-center gap-0.5">
              <Button size="sm" variant="ghost" onClick={() => mark('')}>
                <Icon name="highlighter" size="sm" /> {words.highlight}
              </Button>
              <Button size="sm" variant="ghost" onClick={() => setBar({ ...bar, mode: 'note' })}>
                <Icon name="pencil" size="sm" /> {words.note}
              </Button>
              <Button
                size="sm"
                variant="ghost"
                className="ui-btn--icon"
                aria-label={copied ? words.quoteCopied : words.copyQuote}

                onClick={() => void copy()}
              >
                <Icon name={copied ? 'check' : 'text-quote'} />
              </Button>
              {onAsk && (
                <Button
                  size="sm"
                  variant="ghost"
                  className="ui-btn--icon"
                  aria-label={words.askSelection}
                  onClick={() => setBar({ ...bar, mode: 'ask' })}
                >
                  <Icon name="sparkles" />
                </Button>
              )}
            </div>
          )}
        </div>
      )}
      {open && (
        <form
          aria-label={words.highlightNote}
          style={below(open.x, open.y)}
          className={`${open.fixed ? 'fixed' : 'absolute'} z-overlay flex w-[18rem] flex-col gap-2 rounded-control border border-default bg-surface p-2 shadow-2`}
          onSubmit={(e) => {
            e.preventDefault()
            onNote?.(open.mark.id, note.trim())
            setOpen(null)
          }}
        >
          <textarea
            autoFocus
            value={note}
            onChange={(e) => setNote(e.target.value)}
            aria-label={words.note}
            placeholder={words.notePlaceholder}
            maxLength={4000}
            rows={3}
            className="w-full resize-none rounded-control bg-sunken px-2 py-1.5 text-body outline-none"
          />
          <div className="flex items-center gap-1">
            <Button
              size="sm"
              variant="ghost"
              onClick={() => {
                onUnmark?.(open.mark.id)
                setOpen(null)
              }}
            >
              {words.unhighlight}
            </Button>
            {layOn && (
              <Button
                size="sm"
                variant="ghost"
                className="ui-btn--icon"
                aria-label={words.tables.lay}
                onClick={() => {
                  layOn({ what: { marks: [open.mark.id] } })
                  setOpen(null)
                }}
              >
                <Icon name="lamp-desk" />
              </Button>
            )}
            {from && (
              <Button
                size="sm"
                variant="ghost"
                className="ui-btn--icon"
                aria-label={words.quotePicture}
                onClick={() => {
                  setPicture(open.mark.quote)
                  setOpen(null)
                }}
              >
                <Icon name="image" />
              </Button>
            )}
            <span className="flex-1" />
            <Button size="sm" variant="ghost" onClick={() => setOpen(null)}>
              {words.cancel}
            </Button>
            <Button size="sm" variant="primary" type="submit">
              {words.save}
            </Button>
          </div>
        </form>
      )}
      {looked && (
        <PictureViewer
          words={words}
          pictures={looked.all}
          start={looked.at}
          onClose={(last) => {
            setLooked(undefined)
            const img = text.current && picturesIn(text.current)[last]
            if (!img) return
            if (last !== looked.at) bring(img, { block: 'center' })
            ;(img.closest('a') ?? img).focus({ preventScroll: true })
          }}
        />
      )}
      {aside && (
        <NoteCard
          words={words}
          note={aside.note}
          link={aside.link}
          hovered={aside.hovered}
          onGo={() => jump(aside.link, aside.to)}
          onClose={() => setAside(undefined)}
        />
      )}
      {left && !aside && (
        <WayBack
          words={words}
          onBack={() => {
            goTo(left)
            setLeft(undefined)
          }}
          onClose={() => setLeft(undefined)}
        />
      )}
      {from && picture && <QuotePicture words={words} quote={picture} from={from} onClose={() => setPicture('')} />}
    </div>
  )
}

/** After a link that led elsewhere in the text, the way back to the words it was on; it goes once one reads on there. */
export function WayBack({ words, onBack, onClose }: { words: Words; onBack: () => void; onClose: () => void }) {
  const close = useRef(onClose)
  useEffect(() => {
    close.current = onClose
  })
  useEffect(() => {
    const t = setTimeout(() => close.current(), 20_000)
    return () => clearTimeout(t)
  }, [])
  return (
    <div className="pointer-events-none fixed inset-x-0 bottom-[calc(6.5rem+var(--player-room,0px)+env(safe-area-inset-bottom))] z-20 flex justify-center lg:bottom-[calc(2rem+var(--player-room,0px))]">
      <Button className="pointer-events-auto rounded-full shadow-3 pointer-coarse:min-h-11" onClick={onBack}>
        <Icon name="rotate-ccw" /> {words.backToWords}
      </Button>
    </div>
  )
}

/** The picture a link holds, when it holds nothing else. */
const pictureAlone = (link: HTMLElement) =>
  link.textContent?.trim() ? undefined : (link.querySelector('img') ?? undefined)

/** Goes to an element of a text, and the keyboard and what reads the screen with it. */
function goTo(to: HTMLElement) {
  bring(to, { block: amid(to) ? 'center' : 'start' })
  if (!to.matches('a[href]')) to.tabIndex = -1
  to.focus({ preventScroll: true })
  if (!to.matches('h1, h2, h3, h4, h5, h6')) light(to)
}

/** Lights the place one went to for a moment: in a list of notes it is one of many. */
function light(el: HTMLElement) {
  el.classList.remove('landed')
  void el.offsetWidth // from the start, also for the same place again
  el.classList.add('landed')
  el.addEventListener('animationend', () => el.classList.remove('landed'), { once: true })
}

/** Whether an element is amid the words of a paragraph, as the number of a note is: going back to it shows its sentence too. */
function amid(el: HTMLElement) {
  const block = el.closest('p, li, dd, td')
  if (!block || block === el) return false
  const before = document.createRange()
  before.setStart(block, 0)
  before.setEndBefore(el)
  return before.toString().trim() !== ''
}
