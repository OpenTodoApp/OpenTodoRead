import { useCallback, useEffect, useId, useState, type FormEvent } from 'react'
import { api, type Fetching, type Source } from '../api'
import { Button, hueOf, Icon, Select, SettingRow, SettingsSection } from '../ui'
import type { PageProps } from './page'

/** How often sources are fetched; the sources, each with its folder and how its last fetch went, to fetch now, rename,
 * move, fetch more or less often or unfollow; then OPML. */
export function Sources({ words, demo, onNote, onFail }: PageProps) {
  const [sources, setSources] = useState<Source[] | null>(null)
  const [fetching, setFetching] = useState<Fetching | null>(null)
  const [busy, setBusy] = useState(false)
  const load = useCallback(() => {
    api.sources().then((r) => setSources(r.sources), onFail)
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
  const folders = [...new Set((sources ?? []).map((s) => s.folder))].filter(Boolean)
  return (
    <>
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
      <SettingsSection title={words.yourSources} description={words.yourSourcesLine}>
        {sources?.length === 0 && <p className="py-4 text-meta text-muted">{words.noSourcesBody}</p>}
        {sources?.map((s) => (
          <SourceRow
            key={s.id}
            source={s}
            folders={folders}
            fetching={demo ? null : fetching}
            words={words}
            onChanged={(list) => (list ? setSources(list) : load())}
            onFail={onFail}
          />
        ))}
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

function SourceRow({
  source: s,
  folders,
  fetching,
  words,
  onChanged,
  onFail,
}: {
  source: Source
  folders: string[]
  /** The choices of how often, or null where they cannot be changed (the demo). */
  fetching: Fetching | null
  words: PageProps['words']
  /** With the new list when the server gave one, or to load it again. */
  onChanged: (list?: Source[]) => void
  onFail: (e: unknown) => void
}) {
  const lang = document.documentElement.lang || 'en'
  const [editing, setEditing] = useState(false)
  const [sure, setSure] = useState(false)
  const [busy, setBusy] = useState(false)
  const [name, setName] = useState(s.name)
  const [folder, setFolder] = useState(s.folder)
  const [every, setEvery] = useState(s.every)
  const id = useId()

  async function run(work: () => Promise<Source[] | void>) {
    setBusy(true)
    try {
      onChanged((await work()) ?? undefined)
    } catch (e) {
      onFail(e)
    } finally {
      setBusy(false)
    }
  }

  function save(e: FormEvent) {
    e.preventDefault()
    void run(async () => {
      await api.renameSource(s.id, name.trim() || s.name, folder.trim())
      if (every !== s.every) await api.chooseEvery(s.id, every)
      setEditing(false)
    })
  }

  const fetched = s.lastFetch
    ? words.fetchedAt(new Date(s.lastFetch).toLocaleString(lang, { dateStyle: 'medium', timeStyle: 'short' }))
    : words.notFetched
  const next =
    s.nextFetch && !s.error
      ? ` · ${words.nextAt(new Date(s.nextFetch).toLocaleTimeString(lang, { hour: '2-digit', minute: '2-digit' }))}`
      : ''
  // One line: a fetch error can be long, and is whole in the tooltip.
  const line = (
    <span className="block truncate" title={s.error ? `${words.sourceError}: ${s.error}` : undefined}>
      {s.folder && `${s.folder} · `}
      {s.error ? <span className="text-danger">{`${words.sourceError}: ${s.error}`}</span> : fetched + next}
      {s.every > 0 && ` · ${words.every(s.every).toLowerCase()}`}
    </span>
  )

  if (editing)
    return (
      <form onSubmit={save} className="flex flex-col gap-3 py-4">
        <div className="grid gap-3 sm:grid-cols-2">
          <label className="flex flex-col gap-1 text-meta font-medium text-strong">
            {words.nameLabel}
            <input className="ui-input" value={name} onChange={(e) => setName(e.target.value)} autoFocus required />
          </label>
          <label className="flex flex-col gap-1 text-meta font-medium text-strong">
            {words.folder}
            <input className="ui-input" value={folder} onChange={(e) => setFolder(e.target.value)} list={id} />
          </label>
          {fetching && (
            <label className="flex flex-col gap-1 text-meta font-medium text-strong">
              {words.fetchEvery}
              <Select value={every} onChange={(e) => setEvery(Number(e.target.value))}>
                <option value={0}>{words.everyDefault(words.every(fetching.every))}</option>
                {fetching.choices.map((m) => (
                  <option key={m} value={m}>
                    {words.every(m)}
                  </option>
                ))}
              </Select>
            </label>
          )}
          <datalist id={id}>
            {folders.map((f) => (
              <option key={f} value={f} />
            ))}
          </datalist>
        </div>
        <p className="truncate text-meta text-faint">{s.url}</p>
        <div className="flex flex-wrap items-center justify-end gap-2">
          {sure ? (
            <Button
              size="sm"
              variant="danger"
              className="me-auto"
              disabled={busy}
              onClick={() =>
                void run(async () => {
                  await api.removeSource(s.id)
                })
              }
            >
              {words.unfollowSure}
            </Button>
          ) : (
            <Button size="sm" variant="ghost" className="me-auto" onClick={() => setSure(true)}>
              {words.unfollow}
            </Button>
          )}
          <Button size="sm" onClick={() => setEditing(false)}>
            {words.cancel}
          </Button>
          <Button size="sm" variant="primary" type="submit" disabled={busy}>
            {words.save}
          </Button>
        </div>
      </form>
    )

  return (
    <SettingRow
      label={
        <span className="flex min-w-0 items-center gap-2">
          <span
            aria-hidden="true"
            data-hue={hueOf(s.name)}
            className={`size-2 shrink-0 rounded-full ${s.error ? 'bg-danger' : 'bg-hue-solid'}`}
          />
          <span className="truncate">{s.name}</span>
        </span>
      }
      status={s.unread > 0 ? <span className="text-muted tabular-nums">{s.unread}</span> : undefined}
      description={line}
      control={
        <>
          <Button
            size="sm"
            variant="ghost"
            className="ui-btn--icon"
            aria-label={`${words.refresh}: ${s.name}`}
            title={words.refresh}
            disabled={busy}
            onClick={() => void run(async () => (await api.refreshSource(s.id)).sources)}
          >
            <Icon name="rotate-ccw" />
          </Button>
          <Button size="sm" onClick={() => setEditing(true)} aria-label={`${words.rename}: ${s.name}`}>
            {words.rename}
          </Button>
        </>
      }
      inline
    />
  )
}
