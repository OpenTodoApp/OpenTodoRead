import type { SelectHTMLAttributes } from 'react'
import type { Words } from '../i18n/words'
import { Select } from '../ui'
import { languageNames, summaryChoices, type SummaryChoice } from './summaryLanguage'

/** The languages a summary can be in: beside a summary, and in the settings for where each starts from. */
export function SummaryLanguageSelect({
  words,
  onChoose,
  ...rest
}: { words: Words; value: SummaryChoice; onChoose: (choice: SummaryChoice) => void } & Omit<
  SelectHTMLAttributes<HTMLSelectElement>,
  'value' | 'onChange'
>) {
  return (
    <Select {...rest} onChange={(e) => onChoose(e.target.value as SummaryChoice)}>
      {summaryChoices.map((c) => (
        <option key={c} value={c} lang={c in languageNames ? c : undefined}>
          {c === 'interface' ? words.appLanguage : c === 'original' ? words.articleLanguage : languageNames[c]}
        </option>
      ))}
    </Select>
  )
}
