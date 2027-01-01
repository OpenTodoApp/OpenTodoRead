import { tellApp } from './appShell'
import { useCallback, useEffect, useMemo, useState, type ReactNode } from 'react'
import { api, type Item, type Person, type Status } from './api'
import { Gate } from './Gate'
import type { Words } from './i18n/words'
import { forgetHere, keepAllowed } from './notify/device'
import { useNotificationTouched } from './notify/open'
import { forgetCopy, useCopy } from './offline/copy'
import { tellPlace } from './offline/reads'
import { createPlayer, type Player } from './player/player'
import { PlayerBar, playerRoom } from './player/PlayerBar'
import { appSpeaks, createAppVoice } from './player/appVoice'
import { createSpeech } from './player/speech'
import { createQueue } from './player/queue'
import { QueueContext } from './player/useQueue'
import { PlayerContext, useShown } from './player/usePlayer'
import { Reader } from './Reader'
import { useRoute } from './settings/route'
import { createSitting, forgetSitting } from './time/sitting'
import { SittingContext } from './time/useSitting'
import { forgetAppearance, refreshAppearance } from './theme/appearance'
import { UpdateNotice } from './update/UpdateNotice'

export function App({ words, load = api.status }: { words: Words; load?: () => Promise<Status> }) {
  const [status, setStatus] = useState<Status | null>(null)
  const [failed, setFailed] = useState(false)
  const route = useRoute()
  // The episode the player asks the reader to open, or what is lined up.
  const [wanted, setWanted] = useState<number | 'queue'>()
  const toQueue = useCallback(() => setWanted('queue'), [])

  const refresh = useCallback(() => {
    load().then(
      (s) => {
        setStatus(s)
        setFailed(false)
      },
      () => setFailed(true),
    )
  }, [load])
  useEffect(refresh, [refresh])

  useCopy(!!status?.me)
  useNotificationTouched()

  const signedIn = useCallback((me: Person) => setStatus((s) => (s ? { ...s, setup: false, me } : s)), [])
  const signedOut = useCallback(() => {
    // The reading data kept on the device for offline goes with the session.
    forgetCopy()
    forgetSitting()
    forgetHere().catch(() => {}) // the server already stopped notifying this device
    tellApp({ v: 1, kind: 'signed-out' })
    setStatus((s) => (s ? { ...s, me: undefined } : s))
    load().then(setStatus, () => {}) // how to sign in again, which the status of someone signed in does not say
  }, [load])

  // The browser may have changed where it is notified while Read was closed.
  const notified = !!status?.me && !status.demo
  useEffect(() => {
    if (notified) keepAllowed().catch(() => {}) // tried again the next time
  }, [notified])

  // The person's theme: read at sign-in and when they come back to the app, gone with the session.
  const signed = status && Boolean(status.me)
  useEffect(() => {
    if (signed === null) return
    if (!signed) return forgetAppearance()
    const again = () => {
      if (document.visibilityState === 'visible') refreshAppearance().catch(() => {}) // the look of last time stays
    }
    again()
    document.addEventListener('visibilitychange', again)
    return () => document.removeEventListener('visibilitychange', again)
  }, [signed])

  if (failed)
    return (
      <main className="mx-auto max-w-md px-5 py-20">
        <p role="alert">{words.offline}</p>
      </main>
    )
  if (!status) return null
  if (!status.me) return <Gate words={words} status={status} onIn={signedIn} />
  return (
    <Playing words={words} silent={status.demo} onOpen={(item) => setWanted(item.id)} onQueue={toQueue}>
      <Reader
        words={words}
        me={status.me}
        version={status.version}
        demo={status.demo}
        settings={route.view === 'settings' ? route : undefined}
        wanted={wanted}
        onWanted={() => setWanted(undefined)}
        onMe={signedIn}
        onOut={signedOut}
      />
    </Playing>
  )
}

/** The app with its player: it lives as long as the session, so an episode goes on from the reader to the settings. */
function Playing({
  words,
  silent,
  onOpen,
  onQueue,
  children,
}: {
  words: Words
  /** The demo plays no episode: it asks nothing of anyone. The device's voice says its articles. */
  silent: boolean
  onOpen: (item: Item) => void
  onQueue: () => void
  children: ReactNode
}) {
  // There from the first paint: what opens an episode at once needs to know that it can play.
  const [player] = useState<Player>(() =>
    createPlayer(
      silent ? null : new Audio(),
      {
        hear: api.hear,
        place: async (id, place, finished) => {
          await tellPlace(id, place)
          if (finished) await api.setItem(id, { read: true })
        },
        half: async () => (await api.items({ show: 'listening' })).items,
        item: async (id) => (await api.itemAhead(id)).item,
      },
      appSpeaks() ? createSpeech(createAppVoice()) : 'speechSynthesis' in window ? createSpeech() : null,
    ),
  )
  const [sitting] = useState(() => createSitting(player, api))
  const [queue] = useState(() => createQueue(player, api, sitting.over))
  const lined = useMemo(() => ({ queue, open: onQueue }), [queue, onQueue])
  useEffect(() => {
    const seen = () => {
      if (document.visibilityState === 'hidden') player.tell()
      else if (navigator.onLine) {
        player.resume()
        void queue.load()
      }
    }
    seen()
    document.addEventListener('visibilitychange', seen)
    addEventListener('online', seen)
    addEventListener('pagehide', player.tell)
    return () => {
      document.removeEventListener('visibilitychange', seen)
      removeEventListener('online', seen)
      removeEventListener('pagehide', player.tell)
      player.end()
    }
  }, [player, queue])
  const { now, speed } = useShown(player)
  return (
    <PlayerContext value={player}>
      <QueueContext value={lined}>
        <SittingContext value={sitting}>
          <div className={`group/app ${now ? playerRoom : ''}`}>
            <UpdateNotice words={words} />
            {children}
            {now && <PlayerBar words={words} player={player} now={now} speed={speed} onOpen={onOpen} />}
          </div>
        </SittingContext>
      </QueueContext>
    </PlayerContext>
  )
}
