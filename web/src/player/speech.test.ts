import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Item } from '../api'
import { createPlayer, type Got } from './player'
import { createSpeech, unitsOf } from './speech'

const article = {
  id: 3,
  title: 'The bridge',
  source: 'City',
  content:
    '<p>The bridge is old. It was closed for the winter.</p><pre>x = 1</pre><h2>What is next</h2><p>* * *</p><ul><li>The council will vote</li><li>and that is that.</li></ul>',
} as Item

type Said = { text: string; rate: number; voice: { voiceURI: string }; [on: string]: unknown }

const voiceOf = (voiceURI: string, lang: string, over = {}) =>
  ({ voiceURI, name: voiceURI, lang, localService: true, default: false, ...over }) as SpeechSynthesisVoice

/** A device whose voice says a sentence when told so. */
function device(list = [voiceOf('anna', 'en-GB'), voiceOf('luca', 'it-IT')]) {
  const said: Said[] = []
  const call = (name: string, e = {}) => (said.at(-1)![name] as ((e: object) => void) | undefined)?.(e)
  const synth = Object.assign(new EventTarget(), {
    getVoices: () => list,
    speak: (u: Said) => {
      said.push(u)
      call('onstart')
    },
    cancel: vi.fn(),
    speaking: true,
  })
  const got: [number, Got][] = []
  const server = {
    hear: vi.fn(async () => {}),
    place: vi.fn(async () => {}),
    half: async () => [],
    item: async () => article,
  }
  const player = createPlayer(null, server, createSpeech(synth as unknown as SpeechSynthesis))
  player.onHeard((id, g) => got.push([id, g]))
  return { synth, said, call, player, server, got, now: () => player.shown().now, last: () => said.at(-1)!.text }
}

beforeEach(() => {
  vi.stubGlobal(
    'SpeechSynthesisUtterance',
    class {
      text: string
      constructor(text: string) {
        this.text = text
      }
    },
  )
})
afterEach(() => {
  vi.unstubAllGlobals()
  localStorage.clear()
})

describe('what is said of an article', () => {
  it('is its title and each sentence, without code and signs, each with its place', () => {
    const units = unitsOf(article, 'en')
    expect(units.map((u) => u.text)).toEqual([
      'The bridge',
      'The bridge is old.',
      'It was closed for the winter.',
      'What is next',
      'The council will vote',
      'and that is that.',
    ])
    expect(units[2].place).toBe('The bridge is old. '.length)
    expect(units[2].at).toBeGreaterThan(units[1].at)
  })

  it('cuts a long sentence where one would breathe, and loses nothing', () => {
    const long = `${'one two three, '.repeat(40)}end.`
    const units = unitsOf({ ...article, title: '', content: `<p>${long}</p>` }, 'en')
    expect(Math.max(...units.map((u) => u.text.length))).toBeLessThanOrEqual(180)
    expect(units.map((u) => u.text).join(' ')).toBe(long)
    for (const u of units) expect(long.slice(u.place, u.place + u.text.length)).toBe(u.text)
  })
})

describe('hearing an article', () => {
  it('says one sentence after the other with a voice of its language, and tells the place', () => {
    const { player, said, call, last, now, server } = device()
    player.say(article, 0)
    expect(last()).toBe('The bridge')
    expect(said[0].voice.voiceURI).toBe('anna')
    expect(now()?.state).toBe('playing')
    call('onend')
    call('onend')
    expect(last()).toBe('It was closed for the winter.')
    expect(now()?.place).toBe(19)
    player.pause()
    expect(now()?.state).toBe('paused')
    expect(server.place).toHaveBeenLastCalledWith(3, 19, false)
    player.play(article)
    expect(last()).toBe('It was closed for the winter.')
  })

  it('starts from a place, skips, and changes speed where it is', () => {
    const { player, last, said } = device()
    player.say(article, 18)
    expect(last()).toBe('It was closed for the winter.')
    player.say(article, 25)
    expect(last()).toBe('It was closed for the winter.')
    player.seek(0)
    expect(last()).toBe('The bridge')
    player.setSpeed(1.5)
    expect(said.at(-1)).toMatchObject({ text: 'The bridge', rate: 1.5 })
  })

  it('is read once heard to the end, and starts over', () => {
    const { player, call, got, now, server } = device()
    player.say(article, 0)
    for (let n = 0; n < 6; n++) call('onend')
    expect(got.at(-1)).toEqual([3, { place: 0, finished: true }])
    expect(server.place).toHaveBeenLastCalledWith(3, 0, true)
    expect(now()).toBeNull()
    expect(server.hear).not.toHaveBeenCalled()
  })

  it('goes on from the same sentence when the whole text comes', () => {
    const { player, call, last, now } = device()
    player.say(article, 0)
    call('onend')
    player.text({ ...article, content: `<p>By a reporter.</p>${article.content}<p>More.</p>` })
    expect(last()).toBe('The bridge is old.')
    expect(now()?.place).toBe('By a reporter. '.length)
  })

  it('never uses a voice that sends the text away, and says when none is left', () => {
    const only = device([voiceOf('cloud', 'en-US', { localService: false, default: true }), voiceOf('luca', 'it-IT')])
    only.player.say(article, 0)
    expect(only.said).toEqual([])
    expect(only.now()?.state).toBe('failed')
    expect(device([voiceOf('cloud', 'en-US', { localService: false })]).player.shown().plays.articles).toBe(false)
  })

  it('takes the good voices first and keeps the one chosen', () => {
    const list = [
      voiceOf('com.apple.speech.synthesis.voice.Albert', 'en-US'),
      voiceOf('plain', 'en-GB', { name: 'Microsoft Hazel - English (United Kingdom)' }),
      voiceOf('Ava (Premium)', 'en-US'),
    ]
    const first = device(list)
    first.player.say(article, 0)
    expect(first.now()?.voice?.all.map((v) => v.uri)).toEqual([list[2], list[1], list[0]].map((v) => v.voiceURI))
    expect(first.now()?.voice?.all[1].name).toBe('Hazel')
    expect(first.now()?.voice?.uri).toBe('Ava (Premium)')
    first.player.setVoice('plain')
    expect(first.said.at(-1)?.voice.voiceURI).toBe('plain')
    const again = device(list)
    again.player.say(article, 0)
    expect(again.now()?.voice?.uri).toBe('plain')
  })

  it('learns of the voices when the browser finds them', () => {
    const list: SpeechSynthesisVoice[] = []
    const { player, synth } = device(list)
    expect(player.shown().plays).toEqual({ episodes: false, articles: false })
    list.push(voiceOf('anna', 'en-GB'))
    synth.dispatchEvent(new Event('voiceschanged'))
    expect(player.shown().plays.articles).toBe(true)
  })
})
