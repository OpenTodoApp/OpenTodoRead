// Every key of the reader, once: what runs it (press.ts), the list that ? opens (KeySheet) and the keys beside a list
// (reader/Keys) read this table, so they never disagree. What each does is in words.ts, by its id. As OpenTodo's
// registry, only as large as Read needs.

/** Where a key works. A list and an article are never in use at the same time; everywhere is under both. */
export type Scope = 'everywhere' | 'list' | 'article'
/** Under which title it is shown: its scope, but the keys that go to a place have a title of their own. */
export type Section = Scope | 'go'

interface Declared {
  id: string
  /** As a person reads them; any of them does it. "g t" is one key after the other. */
  keys: readonly string[]
  section: Section
}

export const shortcuts = [
  // Mod is ⌘ on a Mac and Ctrl elsewhere. The only one that works while the person writes.
  { id: 'commands', keys: ['Mod+K'], section: 'everywhere' },
  { id: 'search', keys: ['/'], section: 'everywhere' },
  { id: 'sidebar', keys: ['['], section: 'everywhere' },
  { id: 'columns', keys: [']'], section: 'everywhere' },
  { id: 'undo', keys: ['z'], section: 'everywhere' },
  { id: 'help', keys: ['?'], section: 'everywhere' },

  { id: 'goToday', keys: ['g t'], section: 'go' },
  { id: 'goPodcasts', keys: ['g h'], section: 'go' },
  { id: 'goLibrary', keys: ['g l'], section: 'go' },
  { id: 'goKept', keys: ['g m'], section: 'go' },
  { id: 'goCollections', keys: ['g c'], section: 'go' },
  { id: 'goGalaxy', keys: ['g g'], section: 'go' },
  { id: 'goTables', keys: ['g b'], section: 'go' },
  { id: 'goAtlas', keys: ['g a'], section: 'go' },
  { id: 'goExplore', keys: ['g e'], section: 'go' },
  { id: 'goTime', keys: ['g i'], section: 'go' },
  { id: 'goSettings', keys: ['g s'], section: 'go' },

  { id: 'next', keys: ['j', '↓'], section: 'list' },
  { id: 'previous', keys: ['k', '↑'], section: 'list' },
  { id: 'open', keys: ['Enter', '→'], section: 'list' },
  { id: 'readNext', keys: ['Ctrl+↓'], section: 'list' },
  { id: 'unreadNext', keys: ['Shift+↓'], section: 'list' },
  { id: 'readRow', keys: ['m'], section: 'list' },
  { id: 'later', keys: ['d'], section: 'list' },
  { id: 'skip', keys: ['x'], section: 'list' },
  { id: 'file', keys: ['c'], section: 'list' },
  { id: 'select', keys: ['v'], section: 'list' },
  { id: 'leave', keys: ['Esc'], section: 'list' },

  // The arrows scroll the text, or turn its pages (reader/Pages.tsx).
  { id: 'pageNext', keys: ['→', 'Space'], section: 'article' },
  { id: 'pageBack', keys: ['←', 'Shift+Space'], section: 'article' },
  { id: 'paragraphNext', keys: ['.'], section: 'article' },
  { id: 'paragraphBack', keys: [','], section: 'article' },
  { id: 'highlight', keys: ['h'], section: 'article' },
  { id: 'note', keys: ['a'], section: 'article' },
  { id: 'nextArticle', keys: ['j'], section: 'article' },
  { id: 'previousArticle', keys: ['k'], section: 'article' },
  { id: 'markRead', keys: ['m'], section: 'article' },
  { id: 'readOn', keys: ['n'], section: 'article' },
  { id: 'unreadOn', keys: ['u'], section: 'article' },
  { id: 'whole', keys: ['f'], section: 'article' },
  { id: 'keep', keys: ['s'], section: 'article' },
  { id: 'fileIt', keys: ['c'], section: 'article' },
  { id: 'original', keys: ['v'], section: 'article' },
  { id: 'close', keys: ['Esc'], section: 'article' },
] as const satisfies readonly Declared[]

export type ShortcutId = (typeof shortcuts)[number]['id']
export type Shortcut = Declared & { id: ShortcutId }

/** The shortcuts a person changed, each with its keys: none turns it off. The server keeps them (Settings › Keyboard). */
export type OwnKeys = Partial<Record<string, readonly string[]>>

/** The arrows for everything: up and down also between articles, right opens and left goes back. The letters stay. */
export const ARROWS: OwnKeys = {
  pageBack: ['Shift+Space'],
  nextArticle: ['j', '↓'],
  previousArticle: ['k', '↑'],
  readOn: ['n', 'Ctrl+↓'],
  unreadOn: ['u', 'Shift+↓'],
  close: ['Esc', '←'],
}

/** Every shortcut with the keys it has for this person. The command bar's is fixed: it works while one writes. */
export function shortcutsWith(own: OwnKeys = {}): Shortcut[] {
  // A key the person gave to something stays there, also when the app later has a use of its own for it.
  const taken = (s: Shortcut, key: string) =>
    shortcuts.some((o) => o.id !== s.id && own[o.id]?.includes(key) && together(scopeOf(o), scopeOf(s)))
  return shortcuts.map((s) => ({
    ...s,
    keys: s.id === 'commands' ? s.keys : (own[s.id] ?? s.keys.filter((k) => !taken(s, k))),
  }))
}

/** Whether two shortcuts can be asked for at the same moment, so that one key cannot mean both. */
const together = (a: Scope, b: Scope) => a === b || a === 'everywhere' || b === 'everywhere'

/** The changes with `keys` given to a shortcut. A key means one thing: it leaves the shortcut that had it. What is as
 * the app has it is not kept. */
export function give(own: OwnKeys, id: ShortcutId, keys: readonly string[]): OwnKeys {
  const all: Shortcut[] = shortcuts.map((s) => ({ ...s, keys: own[s.id] ?? s.keys }))
  const scope = scopeOf(all.find((s) => s.id === id)!)
  const next = all.map((s) =>
    s.id === id
      ? { ...s, keys }
      : together(scopeOf(s), scope)
        ? { ...s, keys: s.keys.filter((k) => !keys.includes(k)) }
        : s,
  )
  return Object.fromEntries(
    next
      .filter((s, i) => s.keys.join(' ') !== shortcuts[i].keys.join(' ') || s.keys.length !== shortcuts[i].keys.length)
      .map((s) => [s.id, s.keys]),
  )
}

/** The shortcut that already has a key where `id` works. */
export function holder(own: OwnKeys, id: ShortcutId, key: string): Shortcut | undefined {
  const all = shortcutsWith(own)
  const scope = scopeOf(all.find((s) => s.id === id)!)
  return all.find((s) => s.id !== id && together(scopeOf(s), scope) && s.keys.includes(key))
}

export function scopeOf(s: Pick<Shortcut, 'section'>): Scope {
  return s.section === 'go' ? 'everywhere' : s.section
}

/** The key held for a command of the app. */
export const MOD: { label: string; held: 'metaKey' | 'ctrlKey' } = /Mac|iPhone|iPad/.test(navigator.platform)
  ? { label: '⌘', held: 'metaKey' }
  : { label: 'Ctrl', held: 'ctrlKey' }

/** The sections in the order a person needs them: where they are, what works everywhere, then the rest. */
export function sectionsFrom(here?: Scope): Section[] {
  const all: Section[] = ['everywhere', 'go', 'list', 'article']
  return here && here !== 'everywhere' ? [here, ...all.filter((s) => s !== here)] : all
}
