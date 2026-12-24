import type { Words } from '../i18n/words'
import accents from './accents.json'

/** The accent of every theme: its own, or one of OpenTodo's nine. One set elsewhere (the API, `otr`) is there too. */
export function Accents({
  words,
  value,
  onChange,
}: {
  words: Words
  value: string
  onChange: (accent: string) => void
}) {
  const all = value && !accents.includes(value) ? [...accents, value] : accents
  const radio = (accent: string) => (
    <input
      type="radio"
      name="accent"
      aria-label={accent ? (words.accentNames[accents.indexOf(accent)] ?? accent) : undefined}
      checked={value === accent}
      onChange={() => onChange(accent)}
      className="peer sr-only"
    />
  )
  const ring =
    'cursor-pointer outline-offset-2 outline-focus peer-focus-visible:outline-2 peer-focus-visible:outline-solid'
  return (
    <fieldset>
      <legend className="text-body font-medium text-strong">{words.accent}</legend>
      <div className="mt-3 flex flex-wrap items-center gap-2">
        <label className="relative flex max-lg:min-h-11 max-lg:items-center">
          {radio('')}
          <span
            className={`flex min-h-8 items-center rounded-full border border-default px-3 text-meta text-default peer-checked:border-accent peer-checked:font-medium peer-checked:text-strong peer-checked:ring-1 peer-checked:ring-accent hover:border-strong ${ring}`}
          >
            {words.accentOfTheme}
          </span>
        </label>
        {all.map((accent) => (
          <label
            key={accent}
            data-tip={words.accentNames[accents.indexOf(accent)] ?? accent}
            className="relative grid size-9 place-items-center max-lg:size-11"
          >
            {radio(accent)}
            <span
              style={{ background: accent }}
              className={`size-6 rounded-full ring-offset-2 ring-offset-canvas peer-checked:ring-2 peer-checked:ring-accent ${ring}`}
            />
          </label>
        ))}
      </div>
    </fieldset>
  )
}
