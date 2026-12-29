import { useId, useState } from 'react'
import { api, Refusal, type RuleDraft } from '../../api'
import type { Words } from '../../i18n/words'
import { Button, Icon, Notice } from '../../ui'

/** A rule in the person's own words, only where there is an AI: one sentence, which becomes blocks to look at, change
 * and save. Nothing is saved here. */
export function Say({
  words,
  said = '',
  onDraft,
}: {
  words: Words
  /** The sentence the rule on the page was made from. */
  said?: string
  onDraft: (draft: RuleDraft, said: string) => void
}) {
  const id = useId()
  const [text, setText] = useState(said)
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')
  // The sentence the rule was just made from is done with, until it changes.
  const ready = !busy && !!text.trim() && text.trim() !== said

  async function send() {
    if (!ready) return
    setBusy(true)
    setProblem('')
    try {
      onDraft(await api.draftRule(text.trim()), text.trim())
    } catch (e) {
      setProblem(e instanceof Refusal && e.message ? e.message : words.offline)
    } finally {
      setBusy(false)
    }
  }

  return (
    <form
      onSubmit={(e) => {
        e.preventDefault()
        void send()
      }}
    >
      <label htmlFor={id} className={said ? 'sr-only' : 'mb-2 block text-body font-medium text-strong'}>
        {words.ruleSayLabel}
      </label>
      <div className="flex items-center gap-2 rounded-card border border-input bg-surface p-1.5 ps-3 transition-colors focus-within:border-focus focus-within:ring-2 focus-within:ring-focus/30 max-lg:rounded-phone-card">
        <Icon name="sparkles" className="shrink-0 text-accent" />
        <textarea
          id={id}
          rows={1}
          value={text}
          maxLength={500}
          readOnly={busy}
          placeholder={words.ruleSayPlaceholder}
          onChange={(e) => setText(e.target.value.replace(/\n/g, ' '))}
          onKeyDown={(e) => {
            // Enter also ends a word being composed, as in Japanese.
            if (e.key !== 'Enter' || e.nativeEvent.isComposing) return
            e.preventDefault()
            void send()
          }}
          className="field-sizing-content max-h-40 min-w-0 flex-1 resize-none bg-transparent py-1.5 text-body text-default outline-none placeholder:text-muted"
        />
        <Button
          type="submit"
          variant="primary"
          className="ui-btn--icon shrink-0 max-lg:min-h-11 max-lg:min-w-11"
          aria-label={words.ruleSaySend}
          disabled={!ready}
        >
          <Icon name="arrow-up" />
        </Button>
      </div>
      <p role="status" className={busy ? 'mt-2 text-meta text-muted' : 'sr-only'}>
        {busy && words.ruleSaying}
      </p>
      {problem && (
        <div className="mt-2">
          <Notice tone="danger">{problem}</Notice>
        </div>
      )}
    </form>
  )
}
