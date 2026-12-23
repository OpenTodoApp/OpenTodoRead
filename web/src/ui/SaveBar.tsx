// The save bar and draft, as OpenTodo's (ui/patterns/SaveBar.tsx): a form of fields that belong together keeps a draft
// of the saved value; while the draft differs, a bar at the bottom of the column offers Discard and Save. A single
// control never uses it: it saves when it changes.
import { useCallback, useState, type ReactNode } from 'react'
import { Button } from './Button'

function same(a: unknown, b: unknown): boolean {
  return JSON.stringify(a) === JSON.stringify(b)
}

export type Draft<T> = {
  draft: T
  /** Replaces some fields of the draft. */
  set: (patch: Partial<T>) => void
  dirty: boolean
  /** Back to the saved value. */
  reset: () => void
}

/** A draft of saved. When saved changes (a save), a clean draft follows it; a dirty one keeps the person's edits. */
export function useDraft<T extends object>(saved: T): Draft<T> {
  const [base, setBase] = useState(saved)
  const [draft, setDraft] = useState(saved)
  if (!same(base, saved)) {
    // React's "adjust state while rendering": follow a new saved value.
    setBase(saved)
    if (same(draft, base)) setDraft(saved)
  }
  const set = useCallback((patch: Partial<T>) => setDraft((d) => ({ ...d, ...patch })), [])
  const reset = useCallback(() => setDraft(saved), [saved])
  return { draft, set, dirty: !same(draft, saved), reset }
}

/** Shown only while there are unsaved changes, sticky at the bottom of the settings column. */
export function SaveBar({
  dirty,
  busy,
  error,
  words,
  onSave,
  onDiscard,
}: {
  dirty: boolean
  busy?: boolean
  /** The last save's failure, shown in the bar until the next attempt. */
  error?: ReactNode
  words: { unsaved: string; discard: string; save: string }
  onSave: () => void
  onDiscard: () => void
}) {
  if (!dirty) return null
  return (
    <div
      role="region"
      data-holds-notice
      aria-label={words.unsaved}
      className="sticky bottom-3 z-10 mt-4 flex flex-wrap items-center gap-3 rounded-card border border-default bg-raised px-4 py-2.5 shadow-2"
    >
      <p className="min-w-0 flex-1 text-meta" aria-live="polite">
        {error ? <span className="text-danger">{error}</span> : <span className="text-default">{words.unsaved}</span>}
      </p>
      <Button variant="ghost" size="sm" onClick={onDiscard} disabled={busy}>
        {words.discard}
      </Button>
      <Button variant="primary" size="sm" onClick={onSave} disabled={busy}>
        {words.save}
      </Button>
    </div>
  )
}
