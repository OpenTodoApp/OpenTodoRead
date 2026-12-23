import type { Look } from './derive'
import type { ThemeDocument } from './kit/theme-kit.js'

const looks = new Map<string, Promise<Look>>()
const waiting = new Map<number, { done: (l: Look) => void; failed: (e: Error) => void }>()
let worker: Worker | undefined
let count = 0

/** What a theme looks like, worked out once, away from the page. */
export function measure(doc: ThemeDocument): Promise<Look> {
  const key = JSON.stringify(doc)
  const known = looks.get(key)
  if (known) return known
  const look = typeof Worker === 'undefined' ? import('./derive').then((m) => m.derive(doc)) : ask(doc)
  looks.set(key, look)
  look.catch(() => looks.delete(key)) // such as no network for the code: the next ask tries again
  return look
}

function ask(doc: ThemeDocument): Promise<Look> {
  if (!worker) {
    const mine = new Worker(new URL('./worker.ts', import.meta.url), { type: 'module' })
    mine.addEventListener('message', (e: MessageEvent<{ n: number; look?: Look }>) => {
      const one = waiting.get(e.data.n)
      waiting.delete(e.data.n)
      if (e.data.look) one?.done(e.data.look)
      else one?.failed(new Error('theme'))
    })
    mine.addEventListener('error', () => {
      mine.terminate()
      worker = undefined
      for (const one of waiting.values()) one.failed(new Error('worker'))
      waiting.clear()
    })
    worker = mine
  }
  const n = ++count
  return new Promise((done, failed) => {
    waiting.set(n, { done, failed })
    worker!.postMessage({ n, doc })
  })
}
