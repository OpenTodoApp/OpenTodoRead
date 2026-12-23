import { derive } from './derive'
import type { ThemeDocument } from './kit/theme-kit.js'

addEventListener('message', (e: MessageEvent<{ n: number; doc: ThemeDocument }>) => {
  try {
    postMessage({ n: e.data.n, look: derive(e.data.doc) })
  } catch {
    postMessage({ n: e.data.n })
  }
})
