import { Fragment, useId, useState, type KeyboardEvent } from 'react'
import type { Words } from '../../i18n/words'
import { Icon } from '../../ui'

/** Words as chips: Enter or a comma, outside quotes, ends one; Backspace in an empty field takes the last back. */
export function WordsField({
  words,
  label,
  placeholder,
  hint,
  list,
  or,
  out = false,
  max = 20,
  length = 100,
  options,
  autoFocus,
  onChange,
}: {
  words: Words
  label: string
  placeholder: string
  /** How to write them, under the field. It does not come and go: what is under it would move as it is pressed. */
  hint?: string
  list: string[]
  /** Said between two words. */
  or?: string
  /** Words to leave out: they do not look like those looked for. */
  out?: boolean
  max?: number
  length?: number
  /** Names to choose from while typing. */
  options?: string[]
  autoFocus?: boolean
  onChange: (list: string[]) => void
}) {
  const id = useId()
  const [typed, setTyped] = useState('')

  function add(text: string) {
    const all = [...list]
    for (const part of text.match(/(?:["“„«][^"“”»]*["“”»]?|[^,])+/g) ?? []) {
      const w = part.trim()
      if (w && !all.some((x) => x.toLowerCase() === w.toLowerCase())) all.push(w)
    }
    if (all.length > list.length) onChange(all.slice(0, max))
    setTyped('')
  }

  function change(text: string) {
    const quoted = (text.match(/["“”„«»]/g) ?? []).length % 2 === 1
    if ((text.endsWith(',') && !quoted) || options?.includes(text)) add(text)
    else setTyped(text)
  }

  function key(e: KeyboardEvent<HTMLInputElement>) {
    if (e.key === 'Enter') {
      e.preventDefault()
      if (typed.trim()) add(typed)
    } else if (e.key === 'Backspace' && !typed && list.length) onChange(list.slice(0, -1))
  }

  return (
    <div>
      <div className="flex min-h-10 flex-wrap items-center gap-1.5 rounded-control border border-input bg-surface px-2 py-1.5 focus-within:border-focus focus-within:ring-2 focus-within:ring-focus/30 max-md:min-h-11">
        {list.map((w, i) => (
          <Fragment key={w}>
            {or && i > 0 && <span className="text-meta text-muted">{or}</span>}
            <Removable
              className={out ? 'bg-sunken text-default' : 'bg-accent-soft text-on-accent-soft'}
              label={words.removeWord(w)}
              onRemove={() => onChange(list.filter((x) => x !== w))}
            >
              {w}
            </Removable>
          </Fragment>
        ))}
        <input
          aria-label={label}
          aria-describedby={hint ? id + 'h' : undefined}
          value={typed}
          autoFocus={autoFocus}
          onChange={(e) => change(e.target.value)}
          onKeyDown={key}
          onBlur={() => typed.trim() && add(typed)}
          placeholder={placeholder}
          maxLength={length}
          list={options ? id : undefined}
          className="min-w-32 flex-1 bg-transparent px-1 py-0.5 text-body text-default outline-none placeholder:text-muted"
        />
        {options && (
          <datalist id={id}>
            {options.map((o) => (
              <option key={o} value={o} />
            ))}
          </datalist>
        )}
      </div>
      {hint && (
        <p id={id + 'h'} className="mt-1.5 text-meta text-muted">
          {hint}
        </p>
      )}
    </div>
  )
}

/** A chosen thing with a cross that takes it away; on a phone the cross's area is larger than it looks. */
export function Removable({
  children,
  label,
  className,
  hue,
  onRemove,
}: {
  children: string
  label: string
  className?: string
  hue?: string
  onRemove: () => void
}) {
  return (
    <span
      data-hue={hue}
      className={`inline-flex max-w-full items-center gap-1 rounded-chip py-0.5 ps-2 pe-1 text-meta font-medium ${hue ? 'bg-hue-soft text-hue' : (className ?? '')}`}
    >
      <span className="truncate">{children}</span>
      <button
        type="button"
        aria-label={label}
        className="shrink-0 cursor-pointer rounded-full p-0.5 hover:bg-hover max-md:-mx-3 max-md:-my-3 max-md:p-4"
        onClick={onRemove}
      >
        <Icon name="x" size="xs" />
      </button>
    </span>
  )
}
