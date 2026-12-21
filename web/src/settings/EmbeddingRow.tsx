import { useEffect, useState } from 'react'
import { api, type SearchModel, type SearchUse } from '../api'
import type { Words } from '../i18n/words'
import { SettingRow } from '../ui'
import { go } from './route'

/** What each choice of the embedding model is called. */
export const namesOf = (words: Words): Record<SearchUse, string> => ({
  builtin: words.useBuiltin,
  external: words.useExternal,
  words: words.useWords,
})

/** In Settings › AI, where a person looks for it: which embedding model is in use, and the way to its page. */
export function EmbeddingRow({ words }: { words: Words }) {
  const [model, setModel] = useState<SearchModel | null>(null)
  useEffect(() => {
    api.search().then(setModel, () => {})
  }, [])
  const name = model && namesOf(words)[model.use]
  return (
    <SettingRow
      label={words.searchUse}
      description={name && (model.use === 'external' && model.model ? `${name} · ${model.model}` : name)}
      control={
        <a
          href="/settings/search"
          className="ui-btn ui-btn--secondary ui-btn--sm"
          onClick={(e) => {
            e.preventDefault()
            go({ view: 'settings', section: 'search' })
          }}
        >
          {words.chooseEmbedding}
        </a>
      }
      inline
    />
  )
}
