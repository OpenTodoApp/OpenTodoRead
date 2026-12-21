import type { Tried } from '../api'
import type { Words } from '../i18n/words'
import { Button, SettingRow } from '../ui'

// Rows the AI's and the search model's settings share.

/** Why a try failed, in words, and what the provider said. */
export function Failure({ words, t }: { words: Words; t: Tried }) {
  return (
    <>
      <span className="font-medium">{words.tryWhy(t.why)}</span> <span className="opacity-80">{t.problem}</span>
    </>
  )
}

/** A key: never shown once saved. Typing replaces it; Remove takes it away on Save. */
export function KeyRow({
  words,
  id,
  value,
  stored,
  onChange,
}: {
  words: Words
  id: string
  value?: string
  stored: boolean
  onChange: (key?: string) => void
}) {
  return (
    <SettingRow
      label={words.apiKey}
      description={stored && value === '' ? words.keyGoing : undefined}
      htmlFor={id}
      control={
        <div className="flex w-full flex-col items-start gap-1 sm:w-72 sm:items-end">
          <input
            id={id}
            className="ui-input w-full"
            type="password"
            autoComplete="off"
            value={value ?? ''}
            placeholder={stored && value === undefined ? words.keyStored : words.keyPaste}
            onChange={(e) => onChange(e.target.value || undefined)}
          />
          {stored && value === undefined && (
            <Button size="sm" variant="ghost" onClick={() => onChange('')}>
              {words.removeKey}
            </Button>
          )}
        </div>
      }
    />
  )
}

/** Tries the values on screen, saved or not, and says what happened right there. */
export function TryRow({
  words,
  disabled,
  trying,
  onTry,
  result,
}: {
  words: Words
  disabled: boolean
  trying: boolean
  onTry: () => void
  result: React.ReactNode
}) {
  return (
    <div className="flex flex-col gap-3 py-4">
      <div className="flex flex-wrap items-center gap-2">
        <Button size="sm" disabled={disabled || trying} onClick={onTry}>
          {trying ? words.trying : words.testAI}
        </Button>
        {disabled && <span className="text-meta text-muted">{words.needModel}</span>}
      </div>
      {result}
    </div>
  )
}
