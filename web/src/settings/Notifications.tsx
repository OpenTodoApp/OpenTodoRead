import { useEffect, useId, useState } from 'react'
import { api, Refusal, type Device, type Source, type Watcher } from '../api'
import type { Words } from '../i18n/words'
import { asksFrom, type Asks } from '../notify/app'
import { tryHere, useDevices, whyNot, type Hurdle, type Tried } from '../notify/device'
import { Button, Notice, Select, SettingRow, SettingsSection, Switch } from '../ui'
import type { PageProps } from './page'

/** Settings › Notifications: this device, the watchers and the sources that notify, and the other devices (OpenSpec: watchers). */
export function Notifications({ words, onNote, onFail }: PageProps) {
  const { devices, here, hurdle, allow, remove, reload } = useDevices()
  const [watchers, setWatchers] = useState<Watcher[] | null>(null)
  const [sources, setSources] = useState<Source[] | null>(null)
  const [tried, setTried] = useState<Tried | 'sending' | null>(null)
  useEffect(() => {
    api.watchers().then((r) => setWatchers(r.watchers), onFail)
    api.sources().then((r) => setSources(r.sources), onFail)
    // onFail only says what happened: a new one is no reason to read again.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const say = (work: Promise<unknown>) =>
    work.then(
      () => onNote(''),
      (e) => onFail(e),
    )

  // A browser that says no is not the server's failure: its own words.
  const sayNo = (e: unknown) => new Refusal(0, 'push', whyNot(e, words))
  const allowThis = () =>
    allow().catch((e) => {
      throw sayNo(e)
    })
  // The first to notify, with no device to tell: this one, as in the watcher's dialog.
  const allowFirst = (notify: boolean) => {
    if (notify && !hurdle && devices?.length === 0) void say(allowThis())
  }

  return (
    <NotificationsView
      words={words}
      devices={devices}
      here={here}
      hurdle={hurdle}
      watchers={watchers}
      sources={sources}
      asks={asksFrom()}
      tried={tried}
      onTurn={(on) => {
        setTried(null)
        void say(on ? allowThis() : here ? remove(here) : Promise.resolve())
      }}
      onTry={() => {
        setTried('sending')
        void say(
          tryHere()
            .then(setTried, (e) => {
              setTried(null)
              throw sayNo(e)
            })
            .finally(() => void reload().catch(() => {})),
        )
      }}
      onRemove={(d) => void say(remove(d))}
      onWatcher={(w, notify) => {
        const set = (on: boolean) =>
          setWatchers((list) => (list ?? []).map((x) => (x.id === w.id ? { ...x, notify: on } : x)))
        set(notify)
        allowFirst(notify)
        api.changeWatcher(w.id, { notify }).catch((e) => {
          set(!notify)
          onFail(e)
        })
      }}
      onSource={(s, notify) => {
        const set = (on: boolean) =>
          setSources((list) => (list ?? []).map((x) => (x.id === s.id ? { ...x, notify: on } : x)))
        set(notify)
        allowFirst(notify)
        api.changeSources([s.id], { notify }).catch((e) => {
          set(!notify)
          onFail(e)
        })
      }}
    />
  )
}

const TONES = { sending: 'info', arrived: 'success', lost: 'warning', refused: 'danger' } as const

export function NotificationsView({
  words,
  devices,
  here,
  hurdle,
  watchers,
  sources,
  asks,
  tried = null,
  onTurn,
  onTry,
  onRemove,
  onWatcher,
  onSource,
}: {
  words: Words
  devices: Device[] | null
  here?: Device
  hurdle: Hurdle | null
  watchers: Watcher[] | null
  sources: Source[] | null
  /** The phone app around the page, which asks the server by itself. */
  asks?: Asks
  tried?: Tried | 'sending' | null
  onTurn: (on: boolean) => void
  onTry: () => void
  onRemove: (d: Device) => void
  onWatcher: (w: Watcher, notify: boolean) => void
  onSource: (s: Source, notify: boolean) => void
}) {
  const id = useId()
  const lang = document.documentElement.lang || 'en'
  const day = (iso: string) => new Date(iso).toLocaleDateString(lang, { day: 'numeric', month: 'short' })
  // One switched off here stays in its row until the page is left, to switch it on again.
  const [touched, setTouched] = useState<string[]>([])
  const turn = (s: Source, notify: boolean) => {
    setTouched((list) => [...list, s.id])
    onSource(s, notify)
  }
  const follows = (sources ?? []).filter((s) => s.url !== 'saved:')
  const listed = follows.filter((s) => s.notify || touched.includes(s.id))
  const left = follows.filter((s) => !listed.includes(s))
  const others = (devices ?? []).filter((d) => !d.here)
  return (
    <>
      <SettingsSection title={words.thisDevice}>
        <SettingRow
          label={words.notifyHere}
          description={hurdle ? words.notifyHurdle(hurdle) : words.notifyWay(asks)}
          htmlFor={`${id}-here`}
          control={
            <Switch
              id={`${id}-here`}
              checked={!!here}
              disabled={!!hurdle || !devices}
              onChange={onTurn}
              label={words.notifyHere}
              hideLabel
            />
          }
          inline
        />
        {here && (
          <SettingRow
            label={words.notifyTry}
            description={!tried && here.problem && words.notifyProblem}
            control={
              <Button size="sm" onClick={onTry} disabled={tried === 'sending'}>
                {words.notifySend}
              </Button>
            }
            inline
          />
        )}
        {tried && (
          <div className="py-3">
            <Notice tone={TONES[tried]}>{(asks ? words.notifyTriedApp : words.notifyTried)[tried]}</Notice>
          </div>
        )}
      </SettingsSection>
      <SettingsSection title={words.watchers} description={words.notifyWatchersLine}>
        {watchers?.length === 0 && <p className="py-4 text-meta text-muted">{words.notifyNoWatchers}</p>}
        {watchers?.map((w) => (
          <SettingRow
            key={w.id}
            label={w.name}
            htmlFor={`${id}-${w.id}`}
            control={
              <Switch
                id={`${id}-${w.id}`}
                checked={w.notify}
                onChange={(on) => onWatcher(w, on)}
                label={w.name}
                hideLabel
              />
            }
            inline
          />
        ))}
      </SettingsSection>
      <SettingsSection title={words.sources} description={words.notifySourcesLine}>
        {listed.map((s) => (
          <SettingRow
            key={s.id}
            label={s.name}
            htmlFor={`${id}-${s.id}`}
            control={
              <Switch
                id={`${id}-${s.id}`}
                checked={!!s.notify}
                onChange={(on) => turn(s, on)}
                label={s.name}
                hideLabel
              />
            }
            inline
          />
        ))}
        {left.length > 0 && (
          <div className="py-4">
            <Select
              aria-label={words.notifyAddSource}
              className="sm:w-72"
              value=""
              onChange={(e) => {
                const s = left.find((x) => x.id === e.target.value)
                if (s) turn(s, true)
              }}
            >
              <option value="">{words.notifyAddSource}…</option>
              {left.map((s) => (
                <option key={s.id} value={s.id}>
                  {s.name}
                </option>
              ))}
            </Select>
          </div>
        )}
        {sources && follows.length === 0 && <p className="py-4 text-meta text-muted">{words.notifyNoSources}</p>}
      </SettingsSection>
      {others.length > 0 && (
        <SettingsSection title={words.otherDevices}>
          {others.map((d) => (
            <SettingRow
              key={d.id}
              label={d.name}
              description={
                (d.sentAt ? words.notifyLast(day(d.sentAt)) : words.notifySince(day(d.allowedAt))) +
                (d.problem ? ` ${words.notifyProblem}` : '')
              }
              control={
                <Button size="sm" onClick={() => onRemove(d)}>
                  {words.remove}
                </Button>
              }
              inline
            />
          ))}
        </SettingsSection>
      )}
    </>
  )
}
