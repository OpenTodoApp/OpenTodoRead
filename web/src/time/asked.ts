import { TIMES } from './choose'

// What the person last said they had, on this device: the next time begins from there.
export type Asked = { minutes: number; what: 'read' | 'listen' | 'both' }

const key = 'otr.time'

export function lastAsked(): Asked {
  try {
    const was: Partial<Asked> = JSON.parse(localStorage.getItem(key) ?? '{}')
    return {
      minutes: TIMES.includes(was.minutes!) ? was.minutes! : 15,
      what: was.what === 'read' || was.what === 'listen' ? was.what : 'both',
    }
  } catch {
    return { minutes: 15, what: 'both' }
  }
}

export const keepAsked = (asked: Asked) => localStorage.setItem(key, JSON.stringify(asked))
