import type { SelectHTMLAttributes } from 'react'
import type { Words } from '../i18n/words'
import { Select } from '../ui'
import { languageNames, type SummaryChoice } from './languages'

/** The languages of a summary or a translation: beside it, and in the settings for where each starts from. */
export function LanguageSelect<T extends SummaryChoice>({
  words,
  choices,
  onChoose,
  ...rest
}: { words: Words; value: T; choices: readonly T[]; onChoose: (choice: T) => void } & Omit<
  SelectHTMLAttributes<HTMLSelectElement>,
  'value' | 'onChange'
>) {
  return (
    <Select {...rest} onChange={(e) => onChoose(e.target.value as T)}>
      {choices.map((c) => (
        <option key={c} value={c} lang={c in languageNames ? c : undefined}>
          {c === 'interface'
            ? words.appLanguage
            : c === 'original'
              ? words.articleLanguage
              : languageNames[c as keyof typeof languageNames]}
        </option>
      ))}
    </Select>
  )
}
