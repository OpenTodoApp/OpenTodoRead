import { useEffect, useId, useState } from 'react'
import { api, Refusal, type Device, type Watcher } from '../api'
import type { Words } from '../i18n/words'
import { Blocked, tryHere, useDevices, type Hurdle, type Tried } from '../notify/device'
import { Button, Notice, SettingRow, SettingsSection, Switch } from '../ui'
import type { PageProps } from './page'

/** Settings › Notifications: this device, the watchers that notify and the other devices (OpenSpec: watchers). */
export function Notifications({ words, onNote, onFail }: PageProps) {
  const { devices, here, hurdle, allow, remove, reload } = useDevices()
  const [watchers, setWatchers] = useState<Watcher[] | null>(null)
  const [tried, setTried] = useState<Tried | 'sending' | null>(null)
  useEffect(() => {
    api.watchers().then((r) => setWatchers(r.watchers), onFail)
    // onFail only says what happened: a new one is no reason to read again.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const say = (work: Promise<unknown>) =>
    work.then(
      () => onNote(''),
      (e) => onFail(e),
    )

  // A browser that says no is not the server's failure: its own words.
  const sayNo = (e: unknown) => new Refusal(0, 'push', e instanceof Blocked ? words.notifyBlocked : words.notifyFailed)
  const allowThis = () =>
    allow().catch((e) => {
      throw sayNo(e)
    })

  return (
    <NotificationsView
      words={words}
      devices={devices}
      here={here}
      hurdle={hurdle}
      watchers={watchers}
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
        // The first to notify, with no device to tell: this one, as in the watcher's dialog.
        if (notify && !hurdle && devices?.length === 0) void say(allowThis())
        api.changeWatcher(w.id, { notify }).catch((e) => {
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
  tried = null,
  onTurn,
  onTry,
  onRemove,
  onWatcher,
}: {
  words: Words
  devices: Device[] | null
  here?: Device
  hurdle: Hurdle | null
  watchers: Watcher[] | null
  tried?: Tried | 'sending' | null
  onTurn: (on: boolean) => void
  onTry: () => void
  onRemove: (d: Device) => void
  onWatcher: (w: Watcher, notify: boolean) => void
}) {
  const id = useId()
  const lang = document.documentElement.lang || 'en'
  const day = (iso: string) => new Date(iso).toLocaleDateString(lang, { day: 'numeric', month: 'short' })
  const others = (devices ?? []).filter((d) => !d.here)
  return (
    <>
      <SettingsSection title={words.thisDevice}>
        <SettingRow
          label={words.notifyHere}
          description={hurdle ? words.notifyHurdle(hurdle) : words.notifyCarried}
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
            <Notice tone={TONES[tried]}>{words.notifyTried[tried]}</Notice>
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
