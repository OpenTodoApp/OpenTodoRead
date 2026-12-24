/** The side of the photo the server keeps, in pixels. */
export const SIDE = 256

/** Where a photo is seen from: how much larger than the square it covers, and its middle, from 0 to 1. */
export type View = { zoom: number; x: number; y: number }
export const CENTRE: View = { zoom: 1, x: 0.5, y: 0.5 }
export const MOST_ZOOM = 4

type Size = { width: number; height: number }

/** The view nearest to one asked for in which the photo still covers the whole square. */
export function within({ width, height }: Size, { zoom, x, y }: View): View {
  const z = Math.min(MOST_ZOOM, Math.max(1, zoom))
  const part = Math.min(width, height) / z
  const keep = (at: number, side: number) => {
    const half = part / side / 2
    return Math.min(1 - half, Math.max(half, at))
  }
  return { zoom: z, x: keep(x, width), y: keep(y, height) }
}

/** The square of the photo a view shows, in the photo's pixels. */
export function square({ width, height }: Size, { zoom, x, y }: View) {
  const side = Math.min(width, height) / zoom
  return { left: x * width - side / 2, top: y * height - side / 2, side }
}

/** Draws what a view shows on the whole of a canvas; what is transparent is white. */
export function draw(canvas: HTMLCanvasElement, photo: ImageBitmap, view: View) {
  const c = canvas.getContext('2d')
  if (!c) return
  const { left, top, side } = square(photo, view)
  c.imageSmoothingQuality = 'high'
  c.fillStyle = 'white'
  c.fillRect(0, 0, canvas.width, canvas.height)
  c.drawImage(photo, left, top, side, side, 0, 0, canvas.width, canvas.height)
}

/** The JPEG the server takes. Drawing it leaves behind what else was in the file, such as where it was taken. */
export function toJpeg(photo: ImageBitmap, view: View): Promise<Blob> {
  const canvas = document.createElement('canvas')
  canvas.width = canvas.height = SIDE
  draw(canvas, photo, view)
  return new Promise((done, fail) =>
    canvas.toBlob((b) => (b ? done(b) : fail(new Error('no image'))), 'image/jpeg', 0.92),
  )
}
