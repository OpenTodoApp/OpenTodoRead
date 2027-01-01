import { MOD, scopeOf, shortcutsWith, type Scope, type Shortcut, type ShortcutId } from './shortcuts'

/** What each key does now. One that answers false did nothing, and the key keeps its use in the browser. */
export type Handlers = Partial<Record<ShortcutId, (e: KeyboardEvent) => boolean | void>>

/** How long g waits for the letter after it, as in OpenTodo. */
const WAIT = 800

const named: Record<string, string> = {
  ArrowDown: '↓',
  ArrowUp: '↑',
  ArrowLeft: '←',
  ArrowRight: '→',
  Escape: 'Esc',
  ' ': 'Space',
}
/** Where a key is a letter of a text, or belongs to the dialog. */
export const TYPING = 'input, textarea, select, dialog, [contenteditable]'
/** What moves with the arrows by itself. */
const OWN_ARROWS =
  'video, audio, [role=menu], [role=listbox], [role=radiogroup], [role=tablist], [role=slider], [role=separator]'

/** Pressed only to change what another key says. */
const HELD = ['Shift', 'Control', 'Alt', 'Meta', 'AltGraph']

/** The key as the table writes it, with what is held (Shift+↓), or undefined when it is not one for the app: ⌘ is the
 * system's. */
export function keyOf(e: KeyboardEvent): string | undefined {
  if (e.metaKey || HELD.includes(e.key) || ['Dead', 'Process', 'Unidentified', 'Tab'].includes(e.key)) return
  // Many keyboards write [ and ] with AltGr (Ctrl and Alt, for Windows) or Option, and ? with Shift: a sign is let
  // through.
  const sign = e.key.length === 1 && !/[\p{L}\p{N} ]/u.test(e.key)
  if (sign) return e.ctrlKey && !e.altKey ? undefined : e.key
  const held = `${e.ctrlKey ? 'Ctrl+' : ''}${e.altKey ? 'Alt+' : ''}${e.shiftKey ? 'Shift+' : ''}`
  return held + (named[e.key] ?? (e.key.length === 1 ? e.key.toLowerCase() : e.key))
}

/** Whether a letter is pressed with ⌘ on a Mac, or with Ctrl elsewhere, and nothing else. */
function isMod(e: KeyboardEvent, letter: string): boolean {
  const other = MOD.held === 'metaKey' ? e.ctrlKey : e.metaKey
  return e[MOD.held] && !other && !e.altKey && !e.shiftKey && e.key.toLowerCase() === letter
}

/** Runs what a key does, in the scope a person is in and then everywhere. It remembers a g that waits for its letter. */
export function keyPresses() {
  let since: number | undefined
  return (e: KeyboardEvent, here: Scope, handlers: Handlers, shortcuts: Shortcut[] = shortcutsWith()) => {
    const waiting = since !== undefined && e.timeStamp - since < WAIT
    if (HELD.includes(e.key)) return
    since = undefined
    const at = e.target instanceof Element ? e.target : null
    // A key a control has used, or one that writes a character with an input method, is not ours.
    if (e.defaultPrevented || e.isComposing) return
    if (isMod(e, 'k')) {
      if (document.querySelector('dialog[open]') || !handlers.commands || handlers.commands(e) === false) return
      return e.preventDefault()
    }
    if (at?.closest(TYPING) || document.querySelector('dialog[open]')) return
    const key = keyOf(e)
    if (!key) return
    if (named[e.key] && key !== 'Esc' && at?.closest(OWN_ARROWS)) return
    // Enter on a button or a link presses it, and so does the space bar on a button.
    if (key === 'Enter' && at?.closest('button, a[href], summary')) return
    if (e.key === ' ' && at?.closest('button, summary')) return
    const pressed = waiting ? `g ${key}` : key
    const does = (scope: Scope) => shortcuts.find((s) => scopeOf(s) === scope && s.keys.includes(pressed))
    for (const s of [does(here), here === 'everywhere' ? undefined : does('everywhere')]) {
      const run = s && handlers[s.id]
      if (!run || run(e) === false) continue
      e.preventDefault()
      return
    }
    const goes = shortcuts.some((s) => handlers[s.id] && s.keys.some((k) => k.startsWith('g ')))
    // The letter after g is spent, also when it leads nowhere: g then x skips nothing. Who has no places to go (a page's
    // own keys) lets it through to who has.
    if (waiting && !/^(Ctrl|Alt)\+/.test(key)) return void (goes && e.preventDefault())
    if (key === 'g') since = e.timeStamp
  }
}
