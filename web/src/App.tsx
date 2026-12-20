import { useEffect, useState } from 'react'
import type { Words } from './i18n/words'

export type Status = { version: string; demo: boolean }

/** Asks the server what it is. Without an answer the app still opens: the server may be starting. */
export async function readStatus(fetcher: typeof fetch = fetch): Promise<Status | null> {
  try {
    const r = await fetcher('/api/v1/status', { headers: { Accept: 'application/json' } })
    if (!r.ok) return null
    const s = (await r.json()) as Partial<Status>
    return { version: String(s.version ?? ''), demo: s.demo === true }
  } catch {
    return null
  }
}

export function App({ words, load = readStatus }: { words: Words; load?: () => Promise<Status | null> }) {
  const [status, setStatus] = useState<Status | null>(null)
  useEffect(() => {
    let live = true
    void load().then((s) => live && setStatus(s))
    return () => {
      live = false
    }
  }, [load])

  return (
    <div className="flex min-h-dvh flex-col">
      {status?.demo && (
        <p role="status" className="bg-yellow px-4 py-2 text-center text-sm text-on-yellow">
          {words.demo}
        </p>
      )}
      <header className="mx-auto flex w-full max-w-3xl items-center gap-3 px-5 pt-6">
        <img src="/icon.svg" alt="" width={32} height={32} />
        <h1 className="text-xl font-semibold tracking-tight">{words.name}</h1>
      </header>
      <main className="mx-auto flex w-full max-w-3xl flex-1 flex-col px-5 py-10">
        <p className="max-w-[38ch] font-serif text-title text-ink">{words.lead}</p>
        <section className="mt-10 rounded-card border border-line bg-card p-6">
          <h2 className="font-semibold">{words.emptyTitle}</h2>
          <p className="mt-2 max-w-[60ch] text-soft">{words.emptyBody}</p>
        </section>
      </main>
      <footer className="mx-auto w-full max-w-3xl px-5 pb-6 text-sm text-soft">
        {words.version} {__APP_VERSION__}
      </footer>
    </div>
  )
}
