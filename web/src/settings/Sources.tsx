import { api } from '../api'
import { SettingRow, SettingsSection } from '../ui'
import type { PageProps } from './page'

export function Sources({ words, demo, onNote, onFail }: PageProps) {
  async function importFile(file: File) {
    try {
      const r = await api.importOPML(await file.text())
      onNote(words.imported(r.added))
    } catch (e) {
      onFail(e)
    }
  }
  const button = 'ui-btn ui-btn--secondary ui-btn--sm cursor-pointer'
  return (
    <SettingsSection title={words.opml} description={words.importBody}>
      {!demo && (
        <SettingRow
          label={words.importFile}
          description={words.importLine}
          control={
            <label className={button}>
              {words.importFile}
              <input
                type="file"
                accept=".opml,.xml,text/xml,text/x-opml"
                className="sr-only"
                onChange={(e) => e.target.files?.[0] && void importFile(e.target.files[0])}
              />
            </label>
          }
          inline
        />
      )}
      <SettingRow
        label={words.exportFile}
        description={words.exportLine}
        control={
          <a href="/api/v1/opml" download className={button}>
            {words.exportFile}
          </a>
        }
        inline
      />
    </SettingsSection>
  )
}
