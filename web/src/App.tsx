import { useCallback, useEffect, useState } from 'react'
import { api, type Person, type Status } from './api'
import { Gate } from './Gate'
import type { Words } from './i18n/words'
import { Reader } from './Reader'
import { useRoute } from './settings/route'
import { SettingsView } from './settings/SettingsView'

/** The secret of an invite link, which is after the # so that no server on the way sees it. */
export function inviteFrom(hash: string): string | null {
  const m = /^#\/join\/([A-Za-z0-9_-]{20,})$/.exec(hash)
  return m ? m[1] : null
}

export function App({ words, load = api.status }: { words: Words; load?: () => Promise<Status> }) {
  const [status, setStatus] = useState<Status | null>(null)
  const [failed, setFailed] = useState(false)
  const [invite, setInvite] = useState(() => inviteFrom(location.hash))
  const route = useRoute()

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

  const signedIn = useCallback(
    (me: Person) => {
      if (invite) history.replaceState(null, '', location.pathname)
      setInvite(null)
      setStatus((s) => (s ? { ...s, setup: false, me } : s))
    },
    [invite],
  )
  const signedOut = useCallback(() => {
    // The reading data kept on the device for offline goes with the session.
    navigator.serviceWorker?.controller?.postMessage('forget')
    setStatus((s) => (s ? { ...s, me: undefined } : s))
  }, [])

  if (failed)
    return (
      <main className="mx-auto max-w-md px-5 py-20">
        <p role="alert">{words.offline}</p>
      </main>
    )
  if (!status) return null
  if (!status.me) return <Gate words={words} status={status} invite={invite} onIn={signedIn} />
  if (route.view === 'settings')
    return (
      <SettingsView
        words={words}
        me={status.me}
        demo={status.demo}
        version={status.version}
        section={route.section}
        onOut={signedOut}
      />
    )
  return <Reader words={words} me={status.me} version={status.version} demo={status.demo} onOut={signedOut} />
}
