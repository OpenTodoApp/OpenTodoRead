import { useCallback, useEffect, useState } from 'react'
import { api, type CareSummary, type Fetching, type Source } from '../api'
import { AddSource } from '../sources/AddSource'
import { Care } from '../sources/Care'
import { Button, Icon, Select, SettingRow, SettingsSection } from '../ui'
import type { PageProps } from './page'

/** The sources at a glance, with care (Care), then how often they are fetched, then OPML. */
export function Sources({ words, demo, onNote, onFail }: PageProps) {
  const [sources, setSources] = useState<Source[] | null>(null)
  const [care, setCare] = useState<CareSummary | null>(null)
  const [adding, setAdding] = useState(false)
  const [fetching, setFetching] = useState<Fetching | null>(null)
  const [busy, setBusy] = useState(false)
  const changed = useCallback((r: { sources: Source[]; care?: CareSummary }) => {
    setSources(r.sources)
    if (r.care) setCare(r.care)
  }, [])
  const load = useCallback(() => {
    api.sources().then(changed, onFail)
    api.fetching().then(setFetching, onFail)
  }, [onFail, changed])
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
  const folders = [...new Set((sources ?? []).map((s) => s.folder))].filter(Boolean)
  return (
    <>
      {sources?.length === 0 && <p className="py-4 text-meta text-muted">{words.noSourcesBody}</p>}
      {sources && care && (
        <Care
          words={words}
          demo={demo}
          sources={sources}
          care={care}
          fetching={fetching}
          onChanged={(r) => (r ? changed(r) : load())}
          onNote={onNote}
          onFail={onFail}
          onAdd={() => setAdding(true)}
        />
      )}
      {adding && (
        <AddSource
          words={words}
          folders={folders}
          onClose={() => setAdding(false)}
          onAdded={(s) => {
            setAdding(false)
            onNote(words.nowFollowing(s.name))
            load()
          }}
        />
      )}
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
    </>
  )
}
