import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'

/** A note of a text, beside its number on a computer and at the foot of a phone, so that reading goes on from the same
 * line. Escape, a press elsewhere or its button closes it. */
export function NoteCard({
  words,
  note,
  link,
  hovered,
  onGo,
  onClose,
}: {
  words: Words
  /** A copy of the note as it is in the text, sanitised with it. */
  note: HTMLElement
  /** The number it is of. */
  link: HTMLElement
  /** The pointer only stands on the number: the note leaves with it, and the keyboard stays where it is. */
  hovered?: boolean
  /** Goes to the note in the text. */
  onGo: () => void
  onClose: () => void
}) {
  const box = useRef<HTMLDivElement>(null)
  const body = useRef<HTMLDivElement>(null)
  const [at, setAt] = useState<{ left: number; top?: number; bottom?: number; width?: number }>()
  const close = useRef(onClose)
  useEffect(() => {
    close.current = onClose
  })

  useLayoutEffect(() => {
    body.current!.replaceChildren(...note.cloneNode(true).childNodes)
    if (!window.matchMedia?.('(min-width: 1024px)').matches) return
    const r = link.getClientRects()[0] ?? link.getBoundingClientRect()
    // Beside the text where its margin has room, at the height of its number; if not, over or under it.
    const page = link.closest('.article')!.getBoundingClientRect()
    const room = (link.closest('article')?.getBoundingClientRect().right ?? innerWidth) - page.right - 48
    if (room >= 256 && !link.closest('[data-pages]')) {
      box.current!.style.width = `${Math.min(room, 336)}px`
      const top = Math.max(64, Math.min(r.top - 14, innerHeight - box.current!.offsetHeight - 16))
      // oxlint-disable-next-line react/set-state-in-effect
      return setAt({ left: page.right + 24, top, width: Math.min(room, 336) })
    }
    const { offsetWidth: w, offsetHeight: h } = box.current!
    const left = Math.max(12, Math.min(r.left + r.width / 2 - w / 2, innerWidth - w - 12))
    const over = r.top - h - 8 > 56
    // oxlint-disable-next-line react/set-state-in-effect
    setAt(over ? { left, bottom: innerHeight - r.top + 8 } : { left, top: r.bottom + 8 })
  }, [note, link])

  useEffect(() => {
    if (!hovered) box.current?.focus({ preventScroll: true })
  }, [hovered])

  useEffect(() => {
    const inside = (e: Event) =>
      e.target instanceof Node && (box.current?.contains(e.target) || link.contains(e.target))
    const away = (e: Event) => !inside(e) && close.current()
    const key = (e: KeyboardEvent) => {
      if (e.key !== 'Escape') return
      e.stopPropagation()
      e.preventDefault()
      close.current()
      if (!hovered) link.focus({ preventScroll: true })
    }
    document.addEventListener('pointerdown', away)
    document.addEventListener('scroll', away, { capture: true, passive: true })
    document.addEventListener('keydown', key, true)
    return () => {
      document.removeEventListener('pointerdown', away)
      document.removeEventListener('scroll', away, { capture: true })
      document.removeEventListener('keydown', key, true)
    }
  }, [link, hovered])

  useEffect(() => {
    if (!hovered) return
    let leaving = 0
    const over = (e: PointerEvent) => {
      const on = e.target as Node
      clearTimeout(leaving)
      if (!box.current?.contains(on) && !link.contains(on)) leaving = window.setTimeout(() => close.current(), 500)
    }
    document.addEventListener('pointerover', over)
    return () => {
      clearTimeout(leaving)
      document.removeEventListener('pointerover', over)
    }
  }, [link, hovered])

  return (
    <div
      ref={box}
      role="dialog"
      aria-label={words.theNote}
      tabIndex={-1}
      style={at}
      className="note-card fixed z-overlay flex max-h-[min(24rem,45dvh)] flex-col rounded-card border border-default bg-pop shadow-3 outline-none max-lg:inset-x-3 max-lg:bottom-[calc(0.75rem+env(safe-area-inset-bottom))] lg:w-96"
    >
      <div ref={body} className="article min-h-0 flex-1 overflow-y-auto overscroll-contain px-4 pt-3.5 pb-2" />
      <div className="flex items-center justify-between pr-2 pb-1.5 pl-4">
        <Button variant="link" size="sm" className="pointer-coarse:min-h-11" onClick={onGo}>
          {words.goToNote}
        </Button>
        <Button
          variant="ghost"
          size="sm"
          className="ui-btn--icon pointer-coarse:size-11"
          aria-label={words.close}
          onClick={onClose}
        >
          <Icon name="x" />
        </Button>
      </div>
    </div>
  )
}
