// The pictures of an article as one looks at them: one after the other, each large, with its words.

export type Picture = {
  /** As it is in the article, there at once. */
  src: string
  /** A larger copy, when the page has one. */
  large?: string
  alt: string
  caption: string
  /** Where the page took who pressed it, when that is not the picture itself. */
  link?: string
}

/** What is a picture to look at: not a sign among the words, a formula, or the still of a video. */
export function isPicture(img: HTMLImageElement): boolean {
  if (img.closest('.video-still, .tex, [data-beside]') || img.classList.contains('broken')) return false
  const wide = img.naturalWidth || Number(img.getAttribute('width')) || img.clientWidth
  const high = img.naturalHeight || Number(img.getAttribute('height')) || img.clientHeight
  // One that is not loaded yet, without a size: it is one.
  return (!wide && !high) || (Math.max(wide, high) >= 120 && Math.min(wide, high) >= 48)
}

export const picturesIn = (root: HTMLElement) => [...root.querySelectorAll('img')].filter(isPicture)

const words = (s?: string | null) => (s ?? '').replace(/\s+/g, ' ').trim()

export function pictureOf(img: HTMLImageElement): Picture {
  const large = img.dataset.large
  const href = img.closest('a')?.getAttribute('href') ?? undefined
  const file = !!href && /\.(jpe?g|png|webp|gif|avif)(\?|$)/i.test(href) && !href.includes('/wiki/')
  const caption = words(img.closest('figure')?.querySelector('figcaption')?.textContent)
  return {
    src: img.currentSrc || img.src,
    large,
    alt: words(img.alt),
    caption: caption || words(img.title),
    link: file || href?.startsWith('#') ? undefined : href,
  }
}

/** How a picture stands in the window: how much larger than whole, and how far from the middle. */
export type View = { zoom: number; x: number; y: number }
export const WHOLE: View = { zoom: 1, x: 0, y: 0 }
export const CLOSEST = 8

/** A view that zooms around a point, given from the middle of the window, so that what is under the finger stays there. */
export function zoomed(v: View, zoom: number, at: { x: number; y: number }): View {
  const z = Math.min(CLOSEST, Math.max(1, zoom))
  const by = z / v.zoom
  return { zoom: z, x: at.x - (at.x - v.x) * by, y: at.y - (at.y - v.y) * by }
}

const within = (at: number, room: number) => (room ? Math.min(room, Math.max(-room, at)) : 0)

/** A view whose picture does not leave the window: its edges come to the window's, no further. */
export function held(v: View, picture: { w: number; h: number }, box: { w: number; h: number }): View {
  const room = (size: number, of: number) => Math.max(0, (size * v.zoom - of) / 2)
  const [rx, ry] = [room(picture.w, box.w), room(picture.h, box.h)]
  return { zoom: v.zoom, x: within(v.x, rx), y: within(v.y, ry) }
}

/** What letting go of a whole picture does, from how far and how fast it was moved: the next one, the one before, back to
 * the text, or nothing. */
export function thrown(x: number, y: number, ms: number): 'next' | 'previous' | 'close' | undefined {
  const fast = ms < 300 ? 40 : 110
  if (Math.abs(x) > Math.abs(y)) return Math.abs(x) < fast ? undefined : x < 0 ? 'next' : 'previous'
  return Math.abs(y) < fast ? undefined : 'close'
}
