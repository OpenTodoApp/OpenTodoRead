import { tellApp } from './appShell'
import { useCallback, useEffect, useState } from 'react'
import { api, type Person, type Status } from './api'
import { Gate } from './Gate'
import type { Words } from './i18n/words'
import { forgetCopy, useCopy } from './offline/copy'
import { Reader } from './Reader'
import { useRoute } from './settings/route'
import { SettingsView } from './settings/SettingsView'

export function App({ words, load = api.status }: { words: Words; load?: () => Promise<Status> }) {
  const [status, setStatus] = useState<Status | null>(null)
  const [failed, setFailed] = useState(false)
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

  useCopy(!!status?.me)

  const signedIn = useCallback((me: Person) => setStatus((s) => (s ? { ...s, setup: false, me } : s)), [])
  const signedOut = useCallback(() => {
    // The reading data kept on the device for offline goes with the session.
    forgetCopy()
    tellApp({ v: 1, kind: 'signed-out' })
    setStatus((s) => (s ? { ...s, me: undefined } : s))
  }, [])

  if (failed)
    return (
      <main className="mx-auto max-w-md px-5 py-20">
        <p role="alert">{words.offline}</p>
      </main>
    )
  if (!status) return null
  if (!status.me) return <Gate words={words} status={status} onIn={signedIn} />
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
