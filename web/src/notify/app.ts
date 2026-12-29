import { inApp, inIPhoneApp, tellApp, type NotifyWant } from '../appShell'

// Notifications in the phone apps (OpenSpec: phone-app, "The apps notify"). No push service reaches a web view, so the app
// asks the server itself, in the background, and shows what is new. The page asks the app to begin, to end or to try;
// it answers with an event on the window (mobile/README.md, "Notifications").

/** What the app answers: whether it notifies, the person's answer to the phone's question, and what became of a test. */
type Said = 'on' | 'off' | 'granted' | 'denied' | 'failed' | 'shown'

/** The event the app answers with, its answer in `detail`. */
const ANSWER = 'read-notify'

/** How long the app may take: it asks the server on the way. */
const ANSWERS = 20_000

/** Whether the app around the page can notify; the older ones do not know how. */
export const appNotifies = () => inApp() && /\bNotify\/1\b/.test(navigator.userAgent)

/** Asks the app and waits for its answer. The phone's own question waits for the person, however long they take. */
export function askApp(want: Exclude<NotifyWant, 'seen'>): Promise<Said> {
  return new Promise((done) => {
    let timer = 0
    const on = (e: Event) => {
      clearTimeout(timer)
      removeEventListener(ANSWER, on)
      done((e as CustomEvent<Said>).detail)
    }
    addEventListener(ANSWER, on)
    if (want !== 'ask') timer = window.setTimeout(() => on(new CustomEvent(ANSWER, { detail: 'failed' })), ANSWERS)
    tellApp({ v: 1, kind: 'notify', want })
  })
}

/** Which app is around the page: they ask the server at different paces. */
export type Asks = 'android' | 'iphone'
export const asksFrom = (): Asks | undefined => (!appNotifies() ? undefined : inIPhoneApp() ? 'iphone' : 'android')
