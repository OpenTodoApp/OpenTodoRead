import { useEffect, useId, useRef, type KeyboardEvent, type PointerEvent } from 'react'
import type { Words } from '../i18n/words'
import { draw, MOST_ZOOM, SIDE, within, type View } from './crop'

const steps: Record<string, [number, number]> = {
  ArrowLeft: [-1, 0],
  ArrowRight: [1, 0],
  ArrowUp: [0, -1],
  ArrowDown: [0, 1],
}

/** A photo behind a round window: it is dragged, or moved with the arrows, and made larger under it. */
export function PhotoCrop({
  words,
  photo,
  view,
  onView,
}: {
  words: Words
  photo: ImageBitmap
  view: View
  onView: (v: View) => void
}) {
  const canvas = useRef<HTMLCanvasElement>(null)
  const zoomId = useId()
  useEffect(() => {
    if (canvas.current) draw(canvas.current, photo, view)
  }, [photo, view])

  /** Moves the photo by a part of the window's side. */
  const move = (dx: number, dy: number) => {
    const part = Math.min(photo.width, photo.height) / view.zoom
    onView(within(photo, { ...view, x: view.x - (dx * part) / photo.width, y: view.y - (dy * part) / photo.height }))
  }
  const drag = (e: PointerEvent<HTMLElement>) => {
    if (!e.currentTarget.hasPointerCapture(e.pointerId)) return
    const side = e.currentTarget.clientWidth
    move(e.movementX / side, e.movementY / side)
  }
  const press = (e: KeyboardEvent) => {
    const by = steps[e.key]
    if (!by) return
    e.preventDefault()
    move(by[0] * 0.05, by[1] * 0.05)
  }

  return (
    <div className="flex w-full max-w-64 flex-col gap-3">
      <div
        role="group"
        tabIndex={0}
        aria-label={words.photoMove}
        onPointerDown={(e) => e.currentTarget.setPointerCapture(e.pointerId)}
        onPointerMove={drag}
        onKeyDown={press}
        className="relative aspect-square cursor-grab touch-none overflow-hidden rounded-card outline-none select-none focus-visible:ring-2 focus-visible:ring-focus active:cursor-grabbing"
      >
        <canvas ref={canvas} width={2 * SIDE} height={2 * SIDE} className="size-full" />
        <span className="photo-window pointer-events-none absolute inset-0 rounded-full" />
      </div>
      <div className="flex items-center gap-3 text-meta text-muted">
        <label htmlFor={zoomId}>{words.zoom}</label>
        <input
          id={zoomId}
          type="range"
          min={1}
          max={MOST_ZOOM}
          step={0.01}
          value={view.zoom}
          onChange={(e) => onView(within(photo, { ...view, zoom: Number(e.target.value) }))}
          className="min-h-8 min-w-0 flex-1 accent-(--ot-accent)"
        />
      </div>
    </div>
  )
}
