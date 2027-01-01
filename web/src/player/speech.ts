import type { Item } from '../api'
import { textMap } from '../memory/marks'
import { languageOf } from './language'
import type { Voices } from './appVoice'

// An article said aloud by the device's own voice. It looks to the player like a sound element, so an article is
// heard with the same player as an episode. Its seconds are a guess from the length of the text, at speed 1.

/** What the player asks of what sounds: a sound element has it, and so does a voice. */
export type Sound = Pick<
  HTMLMediaElement,
  'currentTime' | 'duration' | 'readyState' | 'ended' | 'playbackRate' | 'play' | 'pause' | 'load'
> & { addEventListener: (name: string, fn: () => void) => void }

export type Speech = Sound & {
  /** Whether the device has a voice of its own; a 'voices' event says when that changes. */
  any: () => boolean
  /** The voices of the device, by the language they speak. None sends the text anywhere. */
  voices: (lang: string) => SpeechSynthesisVoice[]
  /** Takes an article, or its new text, going on from the sentence it was at. */
  open: (item: Item) => void
  close: () => void
  /** The language of the article, as en. */
  lang: () => string
  voice: () => SpeechSynthesisVoice | undefined
  setVoice: (uri: string) => void
  /** Where the sentence being said starts in the plain text; and going to the one that has a place. */
  place: () => number
  goTo: (place: number) => void
}

/** A sentence, or a piece of a long one: where it is in the plain text, and its second. */
export type Unit = { text: string; place: number; at: number }

const voiceKey = (lang: string) => `otr.voice.${lang}`
/** Some browsers cut what lasts longer than about 15 seconds. */
const LONGEST = 180

export function createSpeech(synth: Voices = window.speechSynthesis): Speech {
  const events = new EventTarget()
  const fire = (name: string) => events.dispatchEvent(new Event(name))
  let units: Unit[] = []
  let lang = 'en'
  let length = 0
  let i = 0
  let at = 0
  let rate = 1
  let ended = false
  // What is being said. Kept here also because some browsers forget one nobody holds, and never say that it ended.
  let saying: SpeechSynthesisUtterance | null = null

  // One that is not local sends the text to who made it: left out, as are the hundred disguises (+Adam) that Linux gives
  // each voice.
  const own = () => synth.getVoices().filter((v) => v.localService && !v.name.includes('+'))
  synth.addEventListener?.('voiceschanged', () => fire('voices'))
  const voices = (of: string) =>
    own()
      .filter((v) => main(v.lang) === of)
      .sort((a, b) => rank(b) - rank(a))
  const voice = () => {
    const all = voices(lang)
    const chosen = localStorage.getItem(voiceKey(lang))
    return all.find((v) => v.voiceURI === chosen) ?? all[0]
  }

  function stop() {
    if (!saying) return
    saying = null
    synth.cancel()
  }
  function say() {
    stop()
    const unit = units[i]
    const by = voice()
    if (!unit || !by) return void fire('error')
    const u = new SpeechSynthesisUtterance(unit.text)
    u.voice = by
    u.lang = by.lang
    u.rate = rate
    u.onstart = () => saying === u && fire('playing')
    u.onboundary = (e) => {
      if (saying !== u) return
      at = unit.at + e.charIndex / pace(lang)
      fire('timeupdate')
    }
    u.onend = () => {
      if (saying !== u) return
      saying = null
      if (i + 1 < units.length) {
        go(i + 1)
        fire('timeupdate')
        return say()
      }
      at = length
      ended = true
      fire('ended')
    }
    u.onerror = (e) => {
      if (saying !== u) return
      saying = null
      // The browser waits for a press, or something else took the voice: still, not broken.
      fire(['not-allowed', 'interrupted', 'canceled'].includes(e.error) ? 'pause' : 'error')
    }
    saying = u
    synth.speak(u)
  }
  function go(n: number) {
    i = Math.max(0, n)
    at = units[i]?.at ?? 0
    ended = false
  }
  /** Goes to a sentence, and goes on saying if it was. */
  function jump(n: number) {
    const on = !!saying
    go(n)
    if (on) say()
    fire('seeked')
  }

  // A phone that locks its screen can silence the voice without a word.
  document.addEventListener('visibilitychange', () => {
    if (document.visibilityState === 'visible' && saying && !synth.speaking) speech.pause()
  })

  const speech: Speech = {
    get currentTime() {
      return at
    },
    set currentTime(second) {
      jump(units.findLastIndex((u) => u.at <= second))
    },
    get duration() {
      return length
    },
    get readyState() {
      return units.length ? 4 : 0
    },
    get ended() {
      return ended
    },
    get playbackRate() {
      return rate
    },
    set playbackRate(r) {
      if (r === rate) return
      rate = r
      if (saying) say()
    },
    async play() {
      go(i)
      say()
    },
    pause() {
      if (!saying) return
      stop()
      fire('pause')
    },
    load() {},
    addEventListener: (name, fn) => events.addEventListener(name, fn),
    any: () => own().length > 0,
    voices,
    open(item) {
      const was = units[i]
      lang = languageOf(`${item.title}. ${plain(item.content ?? '').slice(0, 4000)}`)
      units = unitsOf(item, lang)
      const last = units.at(-1)
      length = last ? last.at + last.text.length / pace(lang) : 0
      go(was ? units.findIndex((u) => u.text === was.text) : 0)
      if (saying) say()
    },
    close() {
      stop()
      units = []
      length = 0
      go(0)
    },
    lang: () => lang,
    voice,
    setVoice(uri) {
      localStorage.setItem(voiceKey(lang), uri)
      if (saying) say()
    },
    place: () => units[i]?.place ?? 0,
    // A paragraph's place may be the space before it.
    goTo: (place) => jump(place > 0 ? units.findIndex((u) => u.place + u.text.length > place) : 0),
  }
  return speech
}

/** en for en-US, and for en_US as Android writes it. */
const main = (lang: string) => lang.toLowerCase().split(/[-_]/)[0]

/** The better voices first: the device's own choice, then those said to be good, the person's region, and the joke and
 * old ones of Apple's systems last. */
function rank(v: SpeechSynthesisVoice): number {
  const region = navigator.languages?.includes(v.lang.replace('_', '-')) ? 1 : 0
  const good = /premium|enhanced|natural|siri/i.test(v.name + v.voiceURI) ? 2 : 0
  const old = /eloquence|speech\.synthesis\.voice/i.test(v.voiceURI) ? -8 : 0
  return (v.default ? 4 : 0) + good + region + old
}

/** Characters a voice says in a second: fewer where one is a syllable or a word. */
const pace = (lang: string) => (['ja', 'zh', 'ko'].includes(lang) ? 5 : 15)

const page = (html: string) => new DOMParser().parseFromString(html, 'text/html').body
const plain = (html: string) => textMap(page(html)).text

/** What is said of an article: its title, then each sentence of its text. Code is left out. */
export function unitsOf(item: Item, lang: string): Unit[] {
  const { text, points } = textMap(page(item.content ?? ''))
  const units: Unit[] = []
  let at = 0
  const put = (s: string, place: number) => {
    // Nothing to say in a line of stars, nor of a title that the text repeats.
    if (!/[\p{L}\p{N}]/u.test(s) || (units.length === 1 && s === item.title)) return
    units.push({ text: s, place, at })
    at += s.length / pace(lang)
  }
  put(item.title, 0)
  const block = (n?: Text) =>
    n?.parentElement?.closest('p, li, h1, h2, h3, h4, h5, h6, blockquote, pre, figcaption, td, th')
  let from = 0
  let node = points[0]?.node
  let now = block(node)
  for (let n = 0; n <= text.length; n++) {
    if (n < text.length && points[n].node === node) continue
    node = points[n]?.node
    const next = block(node)
    if (n < text.length && next === now) continue
    if (now?.tagName !== 'PRE') for (const s of sentences(text.slice(from, n), lang)) put(s.text, from + s.place)
    from = n
    now = next
  }
  return units
}

function sentences(text: string, lang: string): { text: string; place: number }[] {
  const all =
    'Segmenter' in Intl
      ? [...new Intl.Segmenter(lang, { granularity: 'sentence' }).segment(text)].map((s) => s.segment)
      : (text.match(/.+?(?:[.!?…。！？]+\s+|$)/gs) ?? [])
  let place = 0
  return all.flatMap(pieces).map((s) => {
    const start = place + (s.length - s.trimStart().length)
    place += s.length
    return { text: s.trim(), place: start }
  })
}

/** A long sentence in pieces, cut where a person would breathe. */
function pieces(s: string): string[] {
  if (s.length <= LONGEST) return [s]
  const head = s.slice(0, LONGEST)
  const comma = Math.max(...[...head.matchAll(/[,;:、，)–—]\s*/g)].map((m) => m.index + m[0].length), 0)
  const cut = comma > LONGEST / 3 ? comma : head.lastIndexOf(' ') + 1 || LONGEST
  return [s.slice(0, cut), ...pieces(s.slice(cut))]
}
