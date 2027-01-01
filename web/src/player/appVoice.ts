import { inIPhoneApp, tellApp } from '../appShell'

// The voice of the iPhone app in place of the browser's (mobile/README.md, "The voice"). WebKit speaks in a sound session
// that the silent switch silences; the app speaks in the one of what is listened to. To speech.ts it looks like the
// browser's own, so an article is read aloud by the same code everywhere.

/** The event the app answers with: its voices, or where a sentence is. */
const ANSWER = 'read-voice'

type Said = {
  voices?: { uri: string; name: string; lang: string; default: boolean }[]
  id?: number
  said?: 'start' | 'word' | 'end' | 'cancel'
  at?: number
}

/** Whether the app around the page can speak; the older ones do not know how. */
export const appSpeaks = () => inIPhoneApp() && / Voice\/1\b/.test(navigator.userAgent)

/** The little of a browser's speech that reading aloud needs (speech.ts). */
export type Voices = Pick<SpeechSynthesis, 'getVoices' | 'speak' | 'cancel' | 'speaking'> & {
  addEventListener?: (name: 'voiceschanged', fn: () => void) => void
}

export function createAppVoice(): Voices {
  let voices: SpeechSynthesisVoice[] = []
  let saying: { id: number; u: SpeechSynthesisUtterance } | null = null
  let last = 0
  const changed = new Set<() => void>()
  addEventListener(ANSWER, (e) => {
    const { voices: list, id, said, at = 0 } = (e as CustomEvent<Said>).detail
    if (list) {
      voices = list.map((v) => ({ ...v, voiceURI: v.uri, localService: true }))
      for (const fn of changed) fn()
    }
    if (!saying || saying.id !== id) return
    const { u } = saying
    if (said === 'end' || said === 'cancel') saying = null
    const event = { charIndex: at, error: 'interrupted' } as SpeechSynthesisEvent & SpeechSynthesisErrorEvent
    if (said === 'start') u.onstart?.(event)
    else if (said === 'word') u.onboundary?.(event)
    else if (said === 'end') u.onend?.(event)
    else if (said === 'cancel') u.onerror?.(event)
  })
  tellApp({ v: 1, kind: 'voice', want: 'voices' })
  return {
    getVoices: () => voices,
    get speaking() {
      return saying !== null
    },
    speak(u) {
      saying = { id: ++last, u }
      tellApp({
        v: 1,
        kind: 'voice',
        want: 'say',
        id: last,
        text: u.text,
        voice: u.voice?.voiceURI ?? '',
        rate: u.rate,
      })
    },
    cancel() {
      saying = null
      tellApp({ v: 1, kind: 'voice', want: 'stop' })
    },
    addEventListener: (_, fn) => void changed.add(fn),
  }
}
