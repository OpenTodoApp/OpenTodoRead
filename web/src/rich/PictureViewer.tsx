import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import type { Words } from '../i18n/words'
import { Icon } from '../ui'
import { useModal } from '../ui/useModal'
import { held, thrown, WHOLE, zoomed, type Picture, type View } from './pictures'

/** The pictures of a text, one at a time over everything, on black in every theme as what is around a picture changes its
 * colours. The arrows or a swipe go through them; the wheel, two fingers or two taps bring one closer, a drag moves it. Escape, a
 * swipe up or down or a press beside it goes back to the text, at the picture last seen. */
export function PictureViewer({
  words,
  pictures,
  start,
  onClose,
}: {
  words: Words
  pictures: Picture[]
  start: number
  onClose: (last: number) => void
}) {
  const ref = useModal()
  const [at, setAt] = useState(start)
  const [quiet, setQuiet] = useState(false)
  const stage = useRef<HTMLDivElement>(null)
  const view = useRef<View>(WHOLE)
  const now = pictures[at]
  // The larger copy takes the place of the other once it is here, if it ever is.
  const [larger, setLarger] = useState<string>()
  useEffect(() => {
    if (!now.large) return
    const img = new Image()
    img.onload = () => setLarger(now.large)
    img.src = now.large
    return () => {
      img.onload = null
    }
  }, [now])
  // The one after and the one before, so that they are there when asked for.
  useEffect(() => {
    for (const p of [pictures[at + 1], pictures[at - 1]]) if (p) new Image().src = p.src
  }, [pictures, at])

  const img = () => stage.current!.querySelector('img')!
  function show(v: View, smooth = false) {
    const el = img()
    const box = stage.current!
    view.current = held(v, { w: el.offsetWidth, h: el.offsetHeight }, { w: box.clientWidth, h: box.clientHeight })
    move(view.current, smooth)
  }
  function move({ zoom, x, y }: View, smooth: boolean) {
    const el = img()
    el.style.transition = smooth ? 'transform var(--duration-ui) ease-out' : 'none'
    el.style.transform = `translate(${x}px, ${y}px) scale(${zoom})`
    stage.current!.dataset.close = zoom > 1 ? '' : 'no'
  }
  useLayoutEffect(() => {
    view.current = WHOLE
    move(WHOLE, false)
  }, [at])

  const go = (by: number) => {
    const to = at + by
    if (!pictures[to]) return show(WHOLE, true)
    setLarger(undefined)
    setAt(to)
  }
  const middle = (e: { clientX: number; clientY: number }) => {
    const r = stage.current!.getBoundingClientRect()
    return { x: e.clientX - r.left - r.width / 2, y: e.clientY - r.top - r.height / 2 }
  }

  // React hears the wheel passively: the page under it would zoom.
  const latest = useRef(show)
  useEffect(() => {
    latest.current = show
  })
  useEffect(() => {
    const box = stage.current!
    const wheel = (e: WheelEvent) => {
      e.preventDefault()
      const v = view.current
      // Two fingers on a trackpad move a picture that is close; the wheel and a pinch bring it closer.
      if (v.zoom > 1 && !e.ctrlKey && Math.abs(e.deltaX) > 0)
        return latest.current({ ...v, x: v.x - e.deltaX, y: v.y - e.deltaY })
      const r = box.getBoundingClientRect()
      const to = { x: e.clientX - r.left - r.width / 2, y: e.clientY - r.top - r.height / 2 }
      latest.current(zoomed(v, v.zoom * Math.exp(-e.deltaY * (e.ctrlKey ? 0.01 : 0.002)), to))
    }
    box.addEventListener('wheel', wheel, { passive: false })
    return () => box.removeEventListener('wheel', wheel)
  }, [])

  const fingers = useRef(new Map<number, { x: number; y: number }>())
  const drag = useRef<{ x: number; y: number; view: View; at: number; moved: boolean; gap?: number }>(undefined)
  const tapped = useRef({ at: 0, timer: 0 })
  useEffect(() => () => clearTimeout(tapped.current.timer), [])

  function begin() {
    const all = [...fingers.current.values()]
    if (!all.length) return
    const x = all.reduce((n, p) => n + p.x, 0) / all.length
    const y = all.reduce((n, p) => n + p.y, 0) / all.length
    const gap = all.length > 1 ? Math.hypot(all[0].x - all[1].x, all[0].y - all[1].y) : undefined
    drag.current = { x, y, view: view.current, at: Date.now(), moved: !!drag.current?.moved || !!gap, gap }
  }
  function down(e: React.PointerEvent) {
    if (e.button !== 0) return
    e.currentTarget.setPointerCapture?.(e.pointerId)
    if (!fingers.current.size) drag.current = undefined
    fingers.current.set(e.pointerId, middle(e))
    begin()
  }
  function moving(e: React.PointerEvent) {
    const d = drag.current
    if (!d || !fingers.current.has(e.pointerId)) return
    fingers.current.set(e.pointerId, middle(e))
    const all = [...fingers.current.values()]
    const x = all.reduce((n, p) => n + p.x, 0) / all.length
    const y = all.reduce((n, p) => n + p.y, 0) / all.length
    if (Math.hypot(x - d.x, y - d.y) > 6) d.moved = true
    const moved = { ...d.view, x: d.view.x + x - d.x, y: d.view.y + y - d.y }
    if (d.gap) {
      const gap = Math.hypot(all[0].x - all[1].x, all[0].y - all[1].y)
      return show(zoomed(moved, (d.view.zoom * gap) / d.gap, { x, y }))
    }
    if (!d.moved) return
    if (d.view.zoom > 1) return show(moved)
    // A whole picture follows the finger one way: to the next, or out.
    const aside = Math.abs(x - d.x) > Math.abs(y - d.y)
    move({ zoom: 1, x: aside ? x - d.x : 0, y: aside ? 0 : y - d.y }, false)
  }
  function up(e: React.PointerEvent) {
    const d = drag.current
    const last = fingers.current.get(e.pointerId)
    fingers.current.delete(e.pointerId)
    if (!d || !last) return
    if (fingers.current.size) return begin()
    drag.current = undefined
    if (e.type === 'pointercancel') return show(view.current, true)
    if (d.moved) {
      if (d.gap || d.view.zoom > 1) return
      const does = thrown(last.x - d.x, last.y - d.y, Date.now() - d.at)
      if (does === 'close') return onClose(at)
      return does ? go(does === 'next' ? 1 : -1) : show(WHOLE, true)
    }
    // Two taps bring the picture closer there, or whole again. One hides the tools, or beside the picture closes.
    clearTimeout(tapped.current.timer)
    if (Date.now() - tapped.current.at < 280) {
      tapped.current.at = 0
      return show(view.current.zoom > 1 ? WHOLE : zoomed(WHOLE, 2.5, last), true)
    }
    tapped.current.at = Date.now()
    const r = img().getBoundingClientRect()
    const on = e.clientX >= r.left && e.clientX <= r.right && e.clientY >= r.top && e.clientY <= r.bottom
    tapped.current.timer = window.setTimeout(() => (on ? setQuiet((q) => !q) : onClose(at)), 280)
  }
  function key(e: React.KeyboardEvent) {
    // The keys of the article under it wait.
    e.stopPropagation()
    if (e.ctrlKey || e.metaKey || e.altKey) return
    const v = view.current
    const does: Record<string, () => void> = {
      ArrowRight: () => go(1),
      ArrowLeft: () => go(-1),
      '+': () => show(zoomed(v, v.zoom * 1.5, { x: 0, y: 0 }), true),
      '=': () => show(zoomed(v, v.zoom * 1.5, { x: 0, y: 0 }), true),
      '-': () => show(zoomed(v, v.zoom / 1.5, { x: 0, y: 0 }), true),
      '0': () => show(WHOLE, true),
    }
    if (!does[e.key]) return
    e.preventDefault()
    does[e.key]()
  }

  const w = words.pictures
  const many = pictures.length > 1
  const bars = `transition-opacity duration-(--duration-ui) ${quiet ? 'pointer-events-none opacity-0' : ''}`
  const said = now.caption || now.alt
  return (
    <dialog
      ref={ref}
      aria-label={w.one}
      onKeyDown={key}
      // What the article does with a swipe, a tap or the wheel is not for a picture over it.
      onPointerDown={(e) => e.stopPropagation()}
      onPointerUp={(e) => e.stopPropagation()}
      onClick={(e) => e.stopPropagation()}
      onWheel={(e) => e.stopPropagation()}
      onClose={() => onClose(at)}
      className="picture-viewer m-0 h-dvh max-h-none w-dvw max-w-none overflow-hidden select-none"
    >
      <div
        ref={stage}
        className="absolute inset-0 grid touch-none place-items-center overflow-hidden data-[close='']:cursor-grab"
        onPointerDown={down}
        onPointerMove={moving}
        onPointerUp={up}
        onPointerCancel={up}
      >
        <img
          key={now.src}
          src={larger ?? now.src}
          alt={now.alt}
          draggable={false}
          className="max-h-dvh max-w-full object-contain"
        />
      </div>
      <div
        className={`absolute inset-x-0 top-0 flex picture-above items-center gap-1 p-2 pt-[calc(0.5rem+env(safe-area-inset-top))] pb-8 ${bars} pointer-events-none`}
      >
        <p className="px-3 text-meta tabular-nums" aria-live="polite">
          {many && (
            <>
              <span className="sr-only">{w.at(at + 1, pictures.length)}</span>
              <span aria-hidden="true">
                {at + 1} / {pictures.length}
              </span>
            </>
          )}
        </p>
        <span className="flex-1" />
        {now.link && (
          <a
            href={now.link}
            target="_blank"
            rel="noreferrer noopener"
            aria-label={w.link}
            className="picture-tool pointer-events-auto"
          >
            <Icon name="external-link" />
          </a>
        )}
        <button
          type="button"
          data-focus
          aria-label={words.close}
          className="picture-tool pointer-events-auto"
          onClick={() => onClose(at)}
        >
          <Icon name="x" size="lg" />
        </button>
      </div>
      {many && (
        <div className={`max-lg:hidden ${bars}`}>
          <button
            type="button"
            aria-label={w.previous}
            disabled={at === 0}
            className="picture-tool absolute top-1/2 left-3 -translate-y-1/2"
            onClick={() => go(-1)}
          >
            <Icon name="chevron-left" size="lg" />
          </button>
          <button
            type="button"
            aria-label={w.next}
            disabled={at === pictures.length - 1}
            className="picture-tool absolute top-1/2 right-3 -translate-y-1/2"
            onClick={() => go(1)}
          >
            <Icon name="chevron-right" size="lg" />
          </button>
        </div>
      )}
      {said && (
        <div
          className={`pointer-events-none absolute inset-x-0 bottom-0 flex justify-center picture-below px-5 pt-12 pb-[calc(1.25rem+env(safe-area-inset-bottom))] ${bars}`}
        >
          <p className="line-clamp-4 max-w-[44rem] text-center text-body text-balance">{said}</p>
        </div>
      )}
    </dialog>
  )
}
