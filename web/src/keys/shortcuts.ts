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
  { id: 'help', keys: ['?'], section: 'everywhere' },

  { id: 'goToday', keys: ['g t'], section: 'go' },
  { id: 'goPodcasts', keys: ['g h'], section: 'go' },
  { id: 'goLibrary', keys: ['g l'], section: 'go' },
  { id: 'goKept', keys: ['g m'], section: 'go' },
  { id: 'goExplore', keys: ['g e'], section: 'go' },
  { id: 'goSettings', keys: ['g s'], section: 'go' },

  { id: 'next', keys: ['j', '↓'], section: 'list' },
  { id: 'previous', keys: ['k', '↑'], section: 'list' },
  { id: 'open', keys: ['Enter'], section: 'list' },
  { id: 'later', keys: ['d'], section: 'list' },
  { id: 'skip', keys: ['x'], section: 'list' },
  { id: 'leave', keys: ['Esc'], section: 'list' },

  // The arrows scroll the text.
  { id: 'nextArticle', keys: ['j'], section: 'article' },
  { id: 'previousArticle', keys: ['k'], section: 'article' },
  { id: 'markRead', keys: ['m'], section: 'article' },
  { id: 'keep', keys: ['s'], section: 'article' },
  { id: 'original', keys: ['v'], section: 'article' },
  { id: 'close', keys: ['Esc'], section: 'article' },
] as const satisfies readonly Declared[]

export type Shortcut = (typeof shortcuts)[number]
export type ShortcutId = Shortcut['id']

export function scopeOf(s: Shortcut): Scope {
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
