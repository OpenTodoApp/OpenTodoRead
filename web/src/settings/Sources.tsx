import { useCallback, useEffect, useState } from 'react'
import { api, type Fetching } from '../api'
import { CopySection } from '../offline/CopySection'
import { Button, Icon, Select, SettingRow, SettingsSection } from '../ui'
import type { PageProps } from './page'

/** A link to the sources page, then how often sources are fetched, what is on this device, then OPML. */
export function Sources({ words, demo, onNote, onFail }: PageProps) {
  const [fetching, setFetching] = useState<Fetching | null>(null)
  const [busy, setBusy] = useState(false)
  const load = useCallback(() => {
    api.fetching().then(setFetching, onFail)
  }, [onFail])
  // oxlint-disable-next-line react/set-state-in-effect
  useEffect(load, [load])

  async function importFile(file: File) {
    try {
      const r = await api.importOPML(await file.text())
      onNote(words.imported(r.added))
      load()
    } catch (e) {
      onFail(e)
    }
  }
  async function act(work: () => Promise<void>) {
    setBusy(true)
    try {
      await work()
    } catch (e) {
      onFail(e)
    } finally {
      setBusy(false)
    }
  }
  const button = 'ui-btn ui-btn--secondary ui-btn--sm cursor-pointer'
  return (
    <>
      <SettingsSection title={words.yourSources}>
        <SettingRow
          label={words.openSourcesPage}
          description={words.openSourcesPageLine}
          control={
            <a
              href="/sources"
              className="ui-btn ui-btn--secondary ui-btn--sm"
              onClick={(e) => {
                e.preventDefault()
                history.pushState(null, '', '/sources')
                dispatchEvent(new PopStateEvent('popstate'))
              }}
            >
              <Icon name="rss" size="sm" />
              {words.sources}
            </a>
          }
          inline
        />
      </SettingsSection>
      <SettingsSection title={words.fetching} description={words.fetchingLine}>
        {fetching && !demo && (
          <SettingRow
            label={words.fetchEvery}
            description={words.fetchEveryLine}
            control={
              <Select
                aria-label={words.fetchEvery}
                className="w-full sm:w-56"
                value={fetching.every}
                disabled={busy}
                onChange={(e) => {
                  const every = Number(e.target.value)
                  void act(async () => {
                    setFetching(await api.setFetching(every))
                    onNote(words.every(every))
                  })
                }}
              >
                {fetching.choices.map((m) => (
                  <option key={m} value={m}>
                    {words.every(m)}
                  </option>
                ))}
              </Select>
            }
          />
        )}
        <SettingRow
          label={words.fetchAll}
          description={words.fetchAllLine}
          control={
            <Button
              size="sm"
              disabled={busy}
              onClick={() =>
                void act(async () => {
                  onNote(words.fetchingAll((await api.refreshAll()).due))
                  window.setTimeout(load, 35_000)
                })
              }
            >
              <Icon name="rotate-ccw" />
              {words.fetchAllButton}
            </Button>
          }
          inline
        />
      </SettingsSection>
      <CopySection words={words} />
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
                  accept=".opml,.xml,.csv,text/xml,text/x-opml,text/csv"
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
      <SettingsSection title={words.memoryOut} description={words.memoryOutBody}>
        {(
          [
            ['markdown', words.memoryMarkdown, words.memoryMarkdownLine],
            ['json', words.memoryJson, words.memoryJsonLine],
          ] as const
        ).map(([format, label, line]) => (
          <SettingRow
            key={format}
            label={label}
            description={line}
            control={
              <a
                href={`/api/v1/memory/export?format=${format}`}
                download
                className={button}
                aria-label={`${words.exportIt}: ${label}`}
              >
                {words.exportIt}
              </a>
            }
            inline
          />
        ))}
      </SettingsSection>
    </>
  )
}
