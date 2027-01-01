import { useEffect } from 'react'
import type { Item, Today } from './api'

// The phone apps (mobile/README.md) around this web app. They hold no reading logic: the page tells them what only an
// app can show: today's five for the home-screen widget, that the person signed out, so the widget empties, and the
// colour of the page, so the system bars sit on it.
// Android listens as `window.ReadApp` (a web message listener that only this server's own page reaches); iOS as the
// `readApp` script message handler. In a browser neither exists and nothing is sent.

/** What the page tells the app: version 1 of the bridge, one message per kind. */
export type ShellMessage =
  | { v: 1; kind: 'today'; picks: { id: number; title: string; source: string; minutes?: number; read: boolean }[] }
  | { v: 1; kind: 'signed-out' }
  // Sent by public/appearance.js, the one place a theme is applied: the canvas's colour, for the system bars' room.
  | { v: 1; kind: 'bars'; color: `#${string}` }
  // A small feedback under the finger, as OpenTodo's apps give it (phone-look).
  | { v: 1; kind: 'haptic'; feel: Feel }
  // Notifications, which the app asks the server for (notify/app.ts); seen takes away the one with that tag.
  | { v: 1; kind: 'notify'; want: Exclude<NotifyWant, 'seen'> }
  | { v: 1; kind: 'notify'; want: 'seen'; tag: string }
  // An article read aloud by the iPhone itself (player/appVoice.ts).
  | { v: 1; kind: 'voice'; want: 'voices' | 'stop' }
  | { v: 1; kind: 'voice'; want: 'say'; id: number; text: string; voice: string; rate: number }
  // The person wants another server: the app goes back to its first page.
  | { v: 1; kind: 'server' }

/** What the page wants of the app's notifications: how they stand, the phone's own question, to begin, to end, a test. */
export type NotifyWant = 'state' | 'ask' | 'on' | 'off' | 'test' | 'seen'

/** The feedback a gesture gives: a tick (a card put off, skipped or held, a pull far enough), a success (kept), a
 * selection (a place chosen in the tab bar). */
export type Feel = 'tick' | 'success' | 'selection'

type Shell = { postMessage(message: string | object): void }
declare global {
  interface Window {
    ReadApp?: Shell
    webkit?: { messageHandlers?: { readApp?: Shell } }
  }
}

/** True inside one of the phone apps. */
export const inApp = () => !!(window.ReadApp || window.webkit?.messageHandlers?.readApp)

/** True inside the iPhone and iPad app, whose store has rules of its own. */
export const inIPhoneApp = () => !window.ReadApp && !!window.webkit?.messageHandlers?.readApp

/** Whether the app around the page can go to another server when asked; the older ones cannot. */
export const canChangeServer = () => inApp() && / Server\/1\b/.test(navigator.userAgent)

export function tellApp(message: ShellMessage) {
  try {
    if (window.ReadApp) window.ReadApp.postMessage(JSON.stringify(message))
    else window.webkit?.messageHandlers?.readApp?.postMessage(message)
  } catch {
    // An app that went away (the page outlived its frame) is not the reader's problem.
  }
}

/** The five of today with what is read of them, sent to the app whenever either changes. */
export function todayForApp(today: Today | null, items: Item[]): ShellMessage | null {
  if (!today) return null
  const read = new Map(items.map((i) => [i.id, i.read]))
  return {
    v: 1,
    kind: 'today',
    picks: today.picks.map((p) => ({
      id: p.id,
      title: p.title,
      source: p.source,
      ...(p.minutes ? { minutes: p.minutes } : {}),
      read: read.get(p.id) ?? p.read,
    })),
  }
}

/** Keeps the app's widget on today's five. */
export function useTodayForApp(today: Today | null, items: Item[]) {
  const message = inApp() ? todayForApp(today, items) : null
  const key = message ? JSON.stringify(message) : ''
  useEffect(() => {
    if (key) tellApp(JSON.parse(key) as ShellMessage)
  }, [key])
}

/** Plays a feel: the app's own haptics inside one of the apps, a short vibration in a browser that has one (Android), and
 * nothing elsewhere. */
export function feel(f: Feel) {
  if (inApp()) tellApp({ v: 1, kind: 'haptic', feel: f })
  else if (typeof navigator !== 'undefined' && typeof navigator.vibrate === 'function')
    navigator.vibrate(f === 'success' ? 14 : 8)
}
