import { useState, type FormEvent } from 'react'
import type { Bond } from '../api'
import type { Words } from '../i18n/words'
import { Button, SegmentedControl, type Hue } from '../ui'

export const bondHue: Record<Bond, Hue> = { supports: 'green', deepens: 'blue', contradicts: 'orange' }

/** How an article bears on a question. */
export function BondChoice({ words, bond, onBond }: { words: Words; bond?: Bond; onBond: (b: Bond) => void }) {
  return (
    <SegmentedControl<Bond | ''>
      label={words.bearing}
      value={bond ?? ''}
      onChange={(b) => b && onBond(b)}
      className="w-full"
      options={(['supports', 'deepens', 'contradicts'] as const).map((b) => ({ id: b, label: words[b] }))}
    />
  )
}

/** Adds an article to a question or changes how it bears on it: which way, and why. */
export function StepForm({
  words,
  bond: was,
  text: before = '',
  action,
  onSave,
  onCancel,
  onRemove,
}: {
  words: Words
  bond?: Bond
  text?: string
  /** What the main button says. */
  action: string
  onSave: (s: { bond?: Bond; text: string }) => void
  onCancel: () => void
  onRemove?: () => void
}) {
  const [bond, setBond] = useState(was || undefined)
  const [text, setText] = useState(before)
  function save(e: FormEvent) {
    e.preventDefault()
    onSave({ bond, text: text.trim() })
  }
  return (
    <form onSubmit={save} className="mt-3 flex max-w-[28rem] flex-col gap-3">
      <BondChoice words={words} bond={bond} onBond={setBond} />
      <textarea
        value={text}
        onChange={(e) => setText(e.target.value)}
        aria-label={words.whyHint}
        placeholder={words.whyHint}
        maxLength={4000}
        rows={2}
        className="ui-input h-auto w-full resize-none py-2"
      />
      <div className="flex items-center gap-2">
        <Button variant="primary" type="submit" className="max-lg:min-h-11">
          {action}
        </Button>
        <Button variant="ghost" onClick={onCancel} className="max-lg:min-h-11">
          {words.cancel}
        </Button>
        {onRemove && (
          <Button variant="ghost" onClick={onRemove} className="ml-auto max-lg:min-h-11">
            {words.takeOut}
          </Button>
        )}
      </div>
    </form>
  )
}
