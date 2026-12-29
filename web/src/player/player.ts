import type { Heard, Item } from '../api'
import { isEpisode } from '../reader/episodes'
import { holdSound, placeAt, secondOf, soundOf } from '../offline/sounds'
import type { Sound, Speech } from './speech'

// The one player of the app: a sound element outside every page, so an episode goes on while the person reads something
// else, and the device's voice beside it, which says an article (speech.ts). The screens draw what it says (usePlayer) and ask it for things; it alone tells the server where the person is.

export type State = 'paused' | 'loading' | 'playing' | 'failed'
/** What is in the player: where it is and how long it lasts, in seconds (0: not known yet). Of an article also the place
 * of the sentence being said, as a character of its plain text, and the voice that says it among those that could. */
export type Now = { item: Item; state: State; at: number; length: number; place?: number; voice?: Voice }
export type Voice = { uri: string; all: { uri: string; name: string }[] }
/** plays: what this device can play, episodes (not on the demo) and articles (with a voice of its own). */
export type Shown = { now: Now | null; speed: number; plays: { episodes: boolean; articles: boolean } }
/** Where the person got: a second of an episode, or a place of an article. */
export type Got = Heard | { place: number; finished?: boolean }

export type Player = {
  shown: () => Shown
  /** Calls fn at every change; gives what stops it. */
  watch: (fn: () => void) => () => void
  /** Calls fn each time the person's place in an episode changes for the server too. */
  onHeard: (fn: (id: number, got: Got) => void) => () => void
  /** Calls fn with what was just heard to its end, once the player let it go. */
  onOver: (fn: (item: Item) => void) => () => void
  /** Plays an episode from where the person stopped, or from a second of it. */
  play: (item: Item, at?: number) => void
  /** Says an article from a place of it. */
  say: (item: Item, place: number) => void
  /** The article being said has another text now, as when the whole of it came. */
  text: (item: Item) => void
  /** The person read on in the text of an episode: it goes on from there when they hear it. */
  readTo: (item: Item, at: number, over: boolean) => void
  setVoice: (uri: string) => void
  pause: () => void
  /** Goes to a second of the episode in the player. */
  seek: (at: number) => void
  setSpeed: (speed: number) => void
  /** Takes the episode out of the player, keeping the place. */
  close: () => void
  /** Tells the server the place now, as before the page goes away. */
  tell: () => void
  /** Picks up where the person is by the server: another device may have gone on. */
  resume: () => void
  /** Stops and lets go of everything, when the person signs out. */
  end: () => void
}

/** What the player needs from the server. */
export type Server = {
  hear: (id: number, heard: Heard) => Promise<unknown>
  /** Where the person got in an article they hear; it is read once heard to the end. */
  place: (id: number, place: number, finished: boolean) => Promise<unknown>
  /** The episodes half heard. */
  half: () => Promise<Item[]>
  /** One episode as the server has it. */
  item: (id: number) => Promise<Item>
}

export const back = 15
export const ahead = 30
export const speeds = [0.8, 1, 1.2, 1.5, 1.75, 2]

/** How far apart, in seconds of the episode, the player tells the server where the person is. */
const every = 15
/** An episode left longer ago than this does not come back by itself. */
const recent = 7 * 24 * 3600_000
const speedKey = 'otr.speed'
const closedKey = 'otr.playerClosed'

function savedSpeed(): number {
  const n = Number(localStorage.getItem(speedKey))
  return speeds.includes(n) ? n : 1
}

/** Without audio (the demo) it plays no episode, without speech it says no article. */
export function createPlayer(audio: HTMLAudioElement | null, server: Server, speech: Speech | null = null): Player {
  let el: Sound | null = audio
  let shown: Shown = { now: null, speed: savedSpeed(), plays: { episodes: !!audio, articles: false } }
  const watchers = new Set<() => void>()
  const listeners = new Set<(id: number, got: Got) => void>()
  const ends = new Set<(item: Item) => void>()
  // The second last told; null until something played, as what was not heard has no place to keep.
  let told: number | null = null
  // The last word that did not reach the server, said again when there is a network.
  let lost: { id: number; heard: Heard } | null = null

  function set(change: Partial<Now>) {
    if (!shown.now) return
    const now = { ...shown.now, ...change }
    if (Object.keys(change).every((k) => now[k as keyof Now] === shown.now?.[k as keyof Now])) return
    shown = { ...shown, now }
    watchers.forEach((fn) => fn())
  }
  function setNow(now: Now | null) {
    shown = { ...shown, now }
    watchers.forEach((fn) => fn())
  }

  function send(id: number, heard: Heard) {
    lost = null
    listeners.forEach((fn) => fn(id, heard))
    server.hear(id, heard).catch(() => (lost = { id, heard }))
  }
  /** The same for an article, whose place waits on the device by itself without a network. */
  function sendPlace(id: number, place: number, finished = false) {
    listeners.forEach((fn) => fn(id, { place, ...(finished && { finished }) }))
    server.place(id, place, finished).catch(() => {})
  }
  function tell() {
    const now = shown.now
    if (!now || !el || told === null) return
    const at = Math.floor(el.currentTime)
    if (told === at) return
    told = at
    if (!isEpisode(now.item)) return sendPlace(now.item.id, placeOf(now.item))
    send(now.item.id, { position: at, ...(now.length > 0 && { duration: now.length }) })
  }

  /** Whether what is in the player is an article, said by the voice. */
  const saying = () => el !== null && el === speech
  /** Where an article is, as a character of its text: by the voice, or by the times of the sound made of it. */
  const placeOf = (item: Item) => (saying() ? speech!.place() : placeAt(item, el!.currentTime))
  const voice = (): Voice | undefined => {
    const by = speech?.voice()
    return (
      by && {
        uri: by.voiceURI,
        all: speech!.voices(speech!.lang()).map((v) => ({ uri: v.voiceURI, name: short(v.name) })),
      }
    )
  }

  /** Lets go of what is in the player, keeping its place. */
  function drop() {
    tell()
    told = null
    el?.pause()
    if (saying()) speech!.close()
    else if (audio?.hasAttribute('src')) {
      audio.removeAttribute('src')
      audio.load()
    }
  }

  /** Puts an episode in the player, still, or an article that has a sound. */
  function load(item: Item, at: number) {
    if (!audio) return
    if (saying()) drop()
    else tell()
    told = null
    el = audio
    audio.src = soundOf(item)
    const spoken = !isEpisode(item) && item.spoken
    const length = spoken ? spoken.seconds : (item.duration ?? 0)
    setNow({ item, state: 'paused', at, length, ...(spoken && { place: placeAt(item, at) }) })
    onScreen(item)
  }
  /** Goes to a second; before the sound is there, it is where it will start. */
  function move(at: number) {
    const to = Math.max(0, Math.min(at, shown.now?.length || at))
    set({ at: to })
    if (el && el.readyState > 0) el.currentTime = to
  }
  function pacing() {
    if (audio) audio.defaultPlaybackRate = audio.playbackRate = shown.speed
    if (speech) speech.playbackRate = shown.speed
  }
  function start() {
    if (!el) return
    set({ state: 'loading' })
    pacing()
    el.play().catch((err: unknown) => {
      // The browser waits for a press before it plays. What the sound itself has wrong comes as an error of its own.
      if (err instanceof DOMException && err.name === 'NotAllowedError') set({ state: 'paused' })
    })
  }

  const player: Player = {
    shown: () => shown,
    watch(fn) {
      watchers.add(fn)
      return () => watchers.delete(fn)
    },
    onHeard(fn) {
      listeners.add(fn)
      return () => listeners.delete(fn)
    },
    onOver(fn) {
      ends.add(fn)
      return () => ends.delete(fn)
    },
    play(item, at) {
      const now = shown.now
      const same = now?.item.id === item.id
      if (!same && !isEpisode(item)) return player.say(item, item.place ?? 0)
      // Its sound was made while the device's voice was saying it.
      if (same && item.spoken && saying()) return player.say(item, now.place ?? 0)
      if (!same) load(item, at ?? item.position ?? 0)
      // After a failure the sound is asked for again, from the same place.
      else if (shown.now?.state === 'failed') el?.load()
      if (same && at !== undefined) move(at)
      start()
    },
    say(item, place) {
      if (item.spoken && audio) {
        const at = secondOf(item, place)
        if (shown.now?.item.id === item.id && !saying()) move(at)
        else load(item, at)
        holdSound(item, true).catch(() => {}) // to hear it again without a network
        return start()
      }
      if (!speech) return
      drop()
      el = speech
      speech.open(item)
      speech.goTo(place)
      setNow({
        item,
        state: 'paused',
        at: Math.floor(speech.currentTime),
        length: speech.duration,
        place: speech.place(),
        voice: voice(),
      })
      onScreen(item)
      start()
    },
    text(item) {
      const now = shown.now
      if (!speech || !saying() || now?.item.id !== item.id || now.item.content === item.content) return
      speech.open(item)
      set({ item, at: Math.floor(speech.currentTime), length: speech.duration, place: speech.place(), voice: voice() })
    },
    readTo(item, at, over) {
      const now = shown.now
      if (now?.item.id === item.id) {
        if (now.state === 'playing' || now.state === 'loading') return
        if (told !== null) told = at // the text tells the server
        move(at)
      }
      listeners.forEach((fn) => fn(item.id, { position: at, ...(over && { finished: true }) }))
    },
    setVoice(uri) {
      speech?.setVoice(uri)
      set({ voice: voice() })
    },
    pause: () => el?.pause(),
    seek: move,
    setSpeed(speed) {
      localStorage.setItem(speedKey, String(speed))
      shown = { ...shown, speed }
      pacing()
      watchers.forEach((fn) => fn())
      place()
    },
    close() {
      localStorage.setItem(closedKey, String(Date.now()))
      clear()
    },
    resume() {
      if (lost) return send(lost.id, lost.heard)
      const now = shown.now
      if (!now) return void bringBack()
      if (now.state !== 'paused' || !isEpisode(now.item)) return
      server.item(now.item.id).then(
        (item) => {
          if (shown.now !== now || (item.position ?? 0) === Math.floor(now.at)) return
          if (told !== null) told = item.position ?? 0
          move(item.position ?? 0)
        },
        () => {},
      )
    },
    tell,
    end: () => clear(),
  }

  /** The episode the person was at lately, still, unless they closed the player on this device after it. */
  async function bringBack() {
    if (!audio) return
    const list = await server.half().catch(() => [])
    const time = (i: Item) => Date.parse(i.listenedAt ?? '') || 0
    const last = list.sort((a, b) => time(b) - time(a))[0]
    // Closing tells the server the place too, a moment later: a minute covers it, and clocks that differ a little.
    const closed = Number(localStorage.getItem(closedKey)) + 60_000
    if (last && !shown.now && time(last) > Math.max(closed, Date.now() - recent)) load(last, last.position ?? 0)
  }

  function clear() {
    if (!shown.now) return
    drop()
    setNow(null)
    if (session) {
      session.metadata = null
      session.playbackState = 'none'
    }
  }

  // What the phone shows on its lock screen, with its buttons, and the keys of a keyboard or of headphones.
  const session = 'mediaSession' in navigator ? navigator.mediaSession : null
  function onScreen(item: Item) {
    if (!session) return
    session.metadata = new MediaMetadata({
      title: item.title,
      artist: item.source,
      artwork: [{ src: '/icon-512.png', sizes: '512x512', type: 'image/png' }],
    })
  }
  function place() {
    const now = shown.now
    if (!session?.setPositionState || !now || !now.length) return
    session.setPositionState({
      duration: now.length,
      position: Math.min(now.at, now.length),
      playbackRate: shown.speed,
    })
  }
  const by = (seconds: number) => shown.now && move(shown.now.at + seconds)
  const keys: [MediaSessionAction, MediaSessionActionHandler][] = [
    ['play', () => shown.now && player.play(shown.now.item)],
    ['pause', () => player.pause()],
    ['stop', () => player.pause()],
    ['seekbackward', (d) => by(-(d.seekOffset || back))],
    ['seekforward', (d) => by(d.seekOffset || ahead)],
    ['seekto', (d) => d.seekTime !== undefined && d.seekTime !== null && move(d.seekTime)],
  ]
  for (const [name, run] of keys) {
    try {
      session?.setActionHandler(name, run)
    } catch {
      // A browser without this one has the others.
    }
  }

  /** Listens to what is in the player: the other one may still have a word to say. */
  const on = (name: string, fn: (el: Sound) => void) => {
    for (const s of [audio, speech]) s?.addEventListener(name, () => s === el && fn(s))
  }
  on('loadedmetadata', (el) => {
    const now = shown.now
    if (!now) return
    if (now.at) el.currentTime = now.at
    if (Number.isFinite(el.duration)) set({ length: el.duration })
    place()
  })
  on('playing', (el) => {
    // Hearing an article is reading it: its place counts from the first word.
    told ??= shown.now && !isEpisode(shown.now.item) ? -1 : Math.floor(el.currentTime)
    set({ state: 'playing' })
    if (session) session.playbackState = 'playing'
    place()
  })
  on('waiting', () => set({ state: 'loading' }))
  on('timeupdate', (el) => {
    const now = shown.now
    if (told === null || !now) return
    set({ at: Math.floor(el.currentTime), ...(!isEpisode(now.item) && { place: placeOf(now.item) }) })
    if (Math.abs(el.currentTime - told) >= every) tell()
  })
  on('pause', (el) => {
    if (el.ended) return
    if (shown.now?.state !== 'failed') set({ state: 'paused' })
    if (session && shown.now) session.playbackState = 'paused'
    tell()
  })
  on('seeked', () => {
    // The voice goes to the start of a sentence.
    if (shown.now && !isEpisode(shown.now.item))
      set({ at: Math.floor(el!.currentTime), place: placeOf(shown.now.item) })
    tell()
    place()
  })
  on('ended', (el) => {
    const now = shown.now
    if (!now) return
    told = null
    if (!isEpisode(now.item)) sendPlace(now.item.id, 0, true)
    else send(now.item.id, { position: Math.floor(el.currentTime), finished: true })
    player.close()
    ends.forEach((fn) => fn(now.item))
  })
  on('error', () => (saying() || audio?.hasAttribute('src')) && set({ state: 'failed' }))

  // A browser finds the voices of the device a moment after the page.
  const heardOf = () => {
    const articles = !!speech?.any()
    if (articles === shown.plays.articles) return
    shown = { ...shown, plays: { ...shown.plays, articles } }
    watchers.forEach((fn) => fn())
  }
  speech?.addEventListener('voices', heardOf)
  heardOf()
  return player
}

/** The name of a voice without its maker and language, which Windows adds: Elsa for Microsoft Elsa - Italian (Italy). */
const short = (name: string) => name.replace(/^Microsoft /, '').replace(/ - .*/, '')
