import { useState } from 'react'
import type { Price, StatsUse } from '../api'
import type { Words } from '../i18n/words'
import { Dialog } from '../reader/Dialog'
import { Button, Field, Problem } from '../ui'

/** The price of a million tokens of each model used, written by the person: Read never looks prices up. */
export function Prices({
  words,
  models,
  prices,
  onSave,
  onClose,
}: {
  words: Words
  models: StatsUse[]
  prices: Record<string, Price>
  onSave: (prices: Record<string, Price>) => Promise<void>
  onClose: () => void
}) {
  const w = words.stats
  const names = [...new Set([...models.map((m) => m.name), ...Object.keys(prices)])]
  const [draft, setDraft] = useState(() =>
    Object.fromEntries(names.map((n) => [n, { in: String(prices[n]?.in ?? ''), out: String(prices[n]?.out ?? '') }])),
  )
  const [problem, setProblem] = useState('')
  const [saving, setSaving] = useState(false)

  async function save() {
    setSaving(true)
    const number = (s: string) => Number(s.replace(',', '.')) || 0
    const kept = Object.entries(draft).filter(([, p]) => p.in.trim() || p.out.trim())
    try {
      await onSave(Object.fromEntries(kept.map(([n, p]) => [n, { in: number(p.in), out: number(p.out) }])))
      onClose()
    } catch (e) {
      setProblem(e instanceof Error && e.message ? e.message : words.offline)
      setSaving(false)
    }
  }

  return (
    <Dialog title={w.prices} words={words} onClose={onClose}>
      <form
        className="flex flex-col gap-4"
        onSubmit={(e) => {
          e.preventDefault()
          void save()
        }}
      >
        <p className="text-body text-muted">{w.pricesLead}</p>
        {names.map((n) => (
          <fieldset key={n} className="flex flex-col gap-2">
            <legend className="mb-2 text-body font-medium break-all text-strong">{n}</legend>
            <div className="grid grid-cols-2 gap-3">
              {(['in', 'out'] as const).map((k) => (
                <Field
                  key={k}
                  label={k === 'in' ? w.priceIn : w.priceOut}
                  inputMode="decimal"
                  value={draft[n][k]}
                  onChange={(e) => setDraft({ ...draft, [n]: { ...draft[n], [k]: e.target.value } })}
                />
              ))}
            </div>
          </fieldset>
        ))}
        <Problem>{problem}</Problem>
        <Button type="submit" variant="primary" className="self-end" disabled={saving}>
          {words.save}
        </Button>
      </form>
    </Dialog>
  )
}
