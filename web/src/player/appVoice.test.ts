import { afterEach, expect, test, vi } from 'vitest'
import { appSpeaks, createAppVoice } from './appVoice'

const answer = (detail: object) => dispatchEvent(new CustomEvent('read-voice', { detail }))

afterEach(() => {
  delete window.webkit
  vi.unstubAllGlobals()
})

test('the iPhone app speaks only when it says that it can', () => {
  expect(appSpeaks()).toBe(false)
  window.webkit = { messageHandlers: { readApp: { postMessage: () => {} } } }
  expect(appSpeaks()).toBe(false)
  vi.stubGlobal('navigator', { userAgent: 'OpenTodoRead-iOS/0.14.0 SignIn/1 Notify/1 Voice/1 Server/1' })
  expect(appSpeaks()).toBe(true)
})

test('a sentence is said by the app, which tells where it is', () => {
  const told: Record<string, unknown>[] = []
  window.webkit = { messageHandlers: { readApp: { postMessage: (m) => void told.push(m as Record<string, unknown>) } } }
  const voice = createAppVoice()
  const changed = vi.fn()
  voice.addEventListener?.('voiceschanged', changed)
  expect(told).toEqual([{ v: 1, kind: 'voice', want: 'voices' }])
  answer({ voices: [{ uri: 'alice', name: 'Alice', lang: 'it-IT', default: true }] })
  expect(changed).toHaveBeenCalledOnce()
  const [alice] = voice.getVoices()
  expect(alice).toMatchObject({ voiceURI: 'alice', lang: 'it-IT', localService: true })

  const u = { text: 'Ciao.', voice: alice, rate: 1.5, onstart: vi.fn(), onboundary: vi.fn(), onend: vi.fn() }
  voice.speak(u as unknown as SpeechSynthesisUtterance)
  expect(told.at(-1)).toEqual({ v: 1, kind: 'voice', want: 'say', id: 1, text: 'Ciao.', voice: 'alice', rate: 1.5 })
  answer({ id: 1, said: 'start' })
  answer({ id: 1, said: 'word', at: 3 })
  expect(u.onstart).toHaveBeenCalledOnce()
  expect(u.onboundary.mock.calls[0][0].charIndex).toBe(3)
  answer({ id: 1, said: 'end' })
  expect(u.onend).toHaveBeenCalledOnce()
  expect(voice.speaking).toBe(false)

  // What a stopped one still tells is not heard.
  voice.speak(u as unknown as SpeechSynthesisUtterance)
  voice.cancel()
  answer({ id: 2, said: 'end' })
  expect(u.onend).toHaveBeenCalledOnce()
  expect(told.at(-1)).toEqual({ v: 1, kind: 'voice', want: 'stop' })
})
