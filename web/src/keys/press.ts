import { MOD, scopeOf, shortcuts, type Scope, type ShortcutId } from './shortcuts'

/** What each key does now. One that answers false did nothing, and the key keeps its use in the browser. */
export type Handlers = Partial<Record<ShortcutId, () => boolean | void>>

/** How long g waits for the letter after it, as in OpenTodo. */
const WAIT = 800

const named: Record<string, string> = { ArrowDown: '↓', ArrowUp: '↑', Escape: 'Esc' }
/** Where a key is a letter of a text, or belongs to the dialog. */
const TYPING = 'input, textarea, select, dialog, [contenteditable]'
/** What moves with the arrows by itself. */
const OWN_ARROWS =
  'video, audio, [role=menu], [role=listbox], [role=radiogroup], [role=tablist], [role=slider], [role=separator]'

/** The key as the table writes it, or undefined when it is held with a key that makes it something else. */
function keyOf(e: KeyboardEvent): string | undefined {
  if (e.metaKey) return
  // Many keyboards write [ and ] with AltGr (Ctrl and Alt, for Windows) or Option, and ? with Shift: a sign is let
  // through.
  const sign = e.key.length === 1 && !/[\p{L}\p{N}]/u.test(e.key)
  if (sign ? e.ctrlKey && !e.altKey : e.ctrlKey || e.altKey || e.shiftKey) return
  return named[e.key] ?? e.key
}

/** Whether a letter is pressed with ⌘ on a Mac, or with Ctrl elsewhere, and nothing else. */
function isMod(e: KeyboardEvent, letter: string): boolean {
  const other = MOD.held === 'metaKey' ? e.ctrlKey : e.metaKey
  return e[MOD.held] && !other && !e.altKey && !e.shiftKey && e.key.toLowerCase() === letter
}

/** Runs what a key does, in the scope a person is in and then everywhere. It remembers a g that waits for its letter. */
export function keyPresses() {
  let since: number | undefined
  return (e: KeyboardEvent, here: Scope, handlers: Handlers) => {
    const waiting = since !== undefined && e.timeStamp - since < WAIT
    if (['Shift', 'Control', 'Alt', 'Meta', 'AltGraph'].includes(e.key)) return
    since = undefined
    const at = e.target instanceof Element ? e.target : null
    // A key a control has used, or one that writes a character with an input method, is not ours.
    if (e.defaultPrevented || e.isComposing) return
    if (isMod(e, 'k')) {
      if (document.querySelector('dialog[open]') || !handlers.commands || handlers.commands() === false) return
      return e.preventDefault()
    }
    if (at?.closest(TYPING) || document.querySelector('dialog[open]')) return
    const key = keyOf(e)
    if (!key) return
    if (named[e.key] && key !== 'Esc' && at?.closest(OWN_ARROWS)) return
    // Enter on a button or a link presses it.
    if (key === 'Enter' && at?.closest('button, a[href], summary')) return
    const pressed = waiting ? `g ${key}` : key
    const does = (scope: Scope) =>
      shortcuts.find((s) => scopeOf(s) === scope && (s.keys as readonly string[]).includes(pressed))
    for (const s of [does(here), here === 'everywhere' ? undefined : does('everywhere')]) {
      const run = s && handlers[s.id]
      if (!run || run() === false) continue
      e.preventDefault()
      return
    }
    // The letter after g is spent, also when it leads nowhere: g then x skips nothing.
    if (waiting) e.preventDefault()
    else if (key === 'g') since = e.timeStamp
  }
}
