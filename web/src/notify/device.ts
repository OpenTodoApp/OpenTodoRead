import { useCallback, useEffect, useState } from 'react'
import { api, Refusal, type Device } from '../api'
import { inApp, tellApp } from '../appShell'
import type { Words } from '../i18n/words'
import { appNotifies, askApp } from './app'

// Notifications on this device, with the browser's own Web Push (OpenSpec: watchers, "Allowing a device").
// The browser asks the person, gives an address at its maker's push service, and the server keeps it with the sign-in.
// The service worker (public/sw.js) shows what comes. In the phone apps the app does it all (app.ts).

/** What keeps this device from being notified: an app from the stores too old to do it, an iPhone where Read is not on the
 * home screen, a page without https, or a browser without Web Push. */
export type Hurdle = 'app' | 'install' | 'https' | 'browser'

/** The address this browser was last allowed at, to notice when the browser changes it. */
const AT = 'otr.push'
const remember = (endpoint: string) => {
  try {
    if (endpoint) localStorage.setItem(AT, endpoint)
    else localStorage.removeItem(AT)
  } catch {
    // Without storage the service worker alone follows a change.
  }
}

const apple = () =>
  /iPhone|iPad/.test(navigator.userAgent) || (/Mac/.test(navigator.userAgent) && navigator.maxTouchPoints > 1)

export function hurdle(): Hurdle | null {
  if (inApp()) return appNotifies() ? null : 'app'
  if ('PushManager' in window && 'Notification' in window && 'serviceWorker' in navigator) return null
  if (!window.isSecureContext) return 'https'
  return apple() ? 'install' : 'browser'
}

/** The person, or the browser for them, said no. */
export class Blocked extends Error {}

const bytes = (base64url: string) =>
  Uint8Array.from(atob(base64url.replace(/-/g, '+').replace(/_/g, '/')), (c) => c.charCodeAt(0))

const same = (a: ArrayBuffer | null | undefined, b: Uint8Array) => {
  const have = new Uint8Array(a ?? new ArrayBuffer(0))
  return have.length === b.length && have.every((x, i) => x === b[i])
}

/** Asks the browser and tells the server where to notify it. Call it from a click: browsers ask only then. */
export async function allowHere(): Promise<Device> {
  if (inApp()) return allowApp()
  if ((await Notification.requestPermission()) !== 'granted') throw new Blocked()
  const [{ key }, registration] = await Promise.all([api.push(), navigator.serviceWorker.ready])
  const want = bytes(key)
  let sub = await registration.pushManager.getSubscription()
  if (sub && !same(sub.options.applicationServerKey, want)) {
    await sub.unsubscribe() // made for another server's key
    sub = null
  }
  sub ??= await registration.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: want })
  const { keys } = sub.toJSON()
  const { device } = await api.allowDevice({
    endpoint: sub.endpoint,
    p256dh: keys?.p256dh ?? '',
    auth: keys?.auth ?? '',
  })
  remember(sub.endpoint)
  return device
}

/** Has the app notify: the phone's question, the server's list of devices, then the app, which starts from now. */
async function allowApp(): Promise<Device> {
  if ((await askApp('ask')) !== 'granted') throw new Blocked()
  const { device } = await api.allowDevice({ app: true })
  if ((await askApp('on')) === 'on') return device
  await api.removeDevice(device.id)
  throw new Error('the app cannot ask the server')
}

/** For something just set to notify: allows this device too, when it can be. Call it from a click. It gives back what to
 * tell the person when this device will not notify them, or nothing. */
export async function allowToo(words: Words): Promise<string> {
  const stop = hurdle()
  try {
    if (!stop) await allowHere()
    else if ((await api.push()).devices.length === 0) return words.notifyHurdle(stop)
    return ''
  } catch (e) {
    return whyNot(e, words)
  }
}

/** Why this device was not allowed, in words. */
export const whyNot = (e: unknown, words: Words) =>
  inApp()
    ? e instanceof Blocked
      ? words.notifyBlockedApp
      : words.notifyFailedApp
    : e instanceof Blocked
      ? words.notifyBlocked
      : words.notifyFailed

/** What became of a test: this browser showed it, its service took it and nothing came, or the service refused it. */
export type Tried = 'arrived' | 'lost' | 'refused'

/** How long a test may take to arrive: usually it is a second. */
const ARRIVES = 10_000

/** Sends this browser a test and waits for it: a service that takes a notification has not delivered it. When it does not
 * come, the address may be an old one the browser no longer listens at, so it is tried once more with a new one. */
export async function tryHere(): Promise<Tried> {
  if (inApp()) {
    const said = await askApp('test')
    if (said === 'denied') throw new Blocked()
    return said === 'shown' ? 'arrived' : 'refused'
  }
  const registration = await navigator.serviceWorker.ready
  await registration.update().catch(() => {}) // an older worker does not say that it came
  let tried = await tryOnce()
  if (tried !== 'arrived') {
    await (await registration.pushManager.getSubscription())?.unsubscribe()
    await allowHere()
    tried = await tryOnce()
  }
  return tried
}

async function tryOnce(): Promise<Tried> {
  const worker = navigator.serviceWorker
  let came = () => {}
  const arrived = new Promise<void>((done) => (came = done))
  const on = (e: MessageEvent) => {
    if (e.data === 'tried') came()
  }
  worker.addEventListener('message', on)
  try {
    await api.testDevice()
    let timer = 0
    const late = new Promise<Tried>((done) => (timer = window.setTimeout(() => done('lost'), ARRIVES)))
    return await Promise.race([arrived.then((): Tried => 'arrived'), late]).finally(() => clearTimeout(timer))
  } catch (e) {
    if (e instanceof Refusal && (e.code === 'not_sent' || e.code === 'no_device')) return 'refused'
    throw e
  } finally {
    worker.removeEventListener('message', on)
  }
}

/** Ends this browser's own side; the server's goes with the device or the sign-in. */
export async function forgetHere() {
  remember('')
  if (inApp()) return tellApp({ v: 1, kind: 'notify', want: 'off' })
  if (hurdle()) return
  const registration = await navigator.serviceWorker.getRegistration()
  await (await registration?.pushManager.getSubscription())?.unsubscribe()
}

/** Tells the server when the browser changed the address it is notified at while nobody looked. */
export async function keepAllowed() {
  const at = localStorage.getItem(AT)
  if (!at || inApp() || hurdle() || Notification.permission !== 'granted') return
  const sub = await (await navigator.serviceWorker.ready).pushManager.getSubscription()
  if (sub?.endpoint !== at) await allowHere()
}

/** Takes away the notification of what the person is looking at: a watcher by its id, an article by articleTag. */
export async function clearShown(tag: string) {
  if (appNotifies()) return tellApp({ v: 1, kind: 'notify', want: 'seen', tag })
  const registration = await navigator.serviceWorker?.getRegistration()
  for (const n of (await registration?.getNotifications?.({ tag })) ?? []) n.close()
}

/** The name under which an article's notification is shown, as the server gives it. */
export const articleTag = (id: number) => `item-${id}`

/** The devices allowed, and turning this one on and off; null until the server answers. */
export function useDevices() {
  const [devices, setDevices] = useState<Device[] | null>(null)
  const [stop] = useState(hurdle)
  // In an app, whether it asks the server: the phone may have taken its permission back, or it was put there anew.
  const [app, setApp] = useState(() => !inApp())
  useEffect(() => {
    api.push().then(
      (r) => setDevices(r.devices),
      () => {},
    )
    if (appNotifies()) void askApp('state').then((s) => setApp(s === 'on'))
  }, [])
  // Forbidden in the browser's own settings since: the server cannot know.
  const off = stop || !app || (!inApp() && Notification.permission === 'denied')
  const here = off ? undefined : devices?.find((d) => d.here)

  const allow = useCallback(async () => {
    const d = await allowHere()
    setApp(true)
    setDevices((list) => [...(list ?? []).filter((x) => !x.here), d])
  }, [])
  const remove = useCallback(async (d: Device) => {
    await api.removeDevice(d.id)
    if (d.here) await forgetHere()
    setDevices((list) => (list ?? []).filter((x) => x.id !== d.id))
  }, [])
  const reload = useCallback(async () => setDevices((await api.push()).devices), [])
  return { devices, here, hurdle: stop, allow, remove, reload }
}
