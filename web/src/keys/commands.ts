import type { IconName } from '../ui'
import type { ShortcutId } from './shortcuts'

/** Under which title a command is listed. */
export type CommandGroup = 'go' | 'follow' | 'do'

/** One thing the bar can do: go to a place, or run something. */
export interface Command {
  id: string
  label: string
  /** What it is, beside its name: a folder, a collection. */
  kind?: string
  icon: IconName
  group: CommandGroup
  /** The key that does the same, shown beside it. */
  shortcut?: ShortcutId
  /** Found by its name only: a person may follow hundreds of sources. */
  typed?: boolean
  run: () => void
}

/** At most this many are listed. */
export const LIMIT = 50

const plain = (s: string) => s.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase()

/** How well a name answers what was typed, 0 the best; undefined when a word is missing. */
function rank(name: string, typed: string): number | undefined {
  const words = typed.split(/\s+/)
  if (!words.every((w) => name.includes(w))) return
  if (name.startsWith(typed)) return name === typed ? 0 : 1
  const starts = name.split(/[^\p{L}\p{N}]+/u)
  return words.every((w) => starts.some((s) => s.startsWith(w))) ? 2 : 3
}

/** The commands that answer what was typed, the best first, each group together. With nothing typed, those always at
 * hand. */
export function find(commands: Command[], typed: string): Command[] {
  const q = plain(typed.trim())
  if (!q) return commands.filter((c) => !c.typed)
  const found = commands
    .map((command) => ({ command, rank: rank(plain(command.label), q) }))
    .filter((f): f is { command: Command; rank: number } => f.rank !== undefined)
    .sort((a, b) => a.rank - b.rank)
    .slice(0, LIMIT)
    .map((f) => f.command)
  // A group stands where its best is.
  const groups = [...new Set(found.map((c) => c.group))]
  return groups.flatMap((g) => found.filter((c) => c.group === g))
}
