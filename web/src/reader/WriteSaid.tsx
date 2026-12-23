import { useEffect, useRef, useState } from 'react'
import { api, Refusal, type Item, type Writing } from '../api'
import type { Words } from '../i18n/words'
import { go } from '../settings/route'
import { Button, Notice } from '../ui'

/** How often it is asked how far the writing got. */
const EVERY = 4000

/** Why it stopped, where going on would stop again until the settings change. */
const SETTINGS = ['key', 'model', 'unreachable']
const TALL = 'min-h-11 md:min-h-8'

/** Under an episode whose podcast publishes no transcript: has the person's model write what is said, after saying how
 * long it is and where the sound goes; then how far it got, or why it stopped. */
export function WriteSaid({ words, item, onWritten }: { words: Words; item: Item; onWritten: () => void }) {
  const [writing, setWriting] = useState<Writing | null>(null)
  const [asking, setAsking] = useState(false)
  const [problem, setProblem] = useState('')
  const { id } = item
  const written = useRef(onWritten)
  useEffect(() => {
    written.current = onWritten
  })

  const state = writing?.state
  useEffect(() => {
    let gone = false
    const look = () =>
      api.transcript(id).then(
        (w) => !gone && setWriting(w),
        () => {},
      )
    if (!state) void look()
    if (state === 'written') written.current()
    const t = state === 'writing' ? setInterval(look, EVERY) : undefined
    return () => {
      gone = true
      clearInterval(t)
    }
  }, [id, state])

  if (!writing || state === 'written') return null

  async function start() {
    setAsking(false)
    setProblem('')
    try {
      setWriting(await api.writeTranscript(id))
    } catch (err) {
      setProblem(err instanceof Refusal && err.message ? err.message : words.offline)
    }
  }
  async function stop() {
    await api.stopTranscript(id).catch(() => {})
    setWriting(await api.transcript(id).catch(() => writing))
  }

  const settings = () => go({ view: 'settings', section: 'listening' })
  const minutes = (seconds?: number) => Math.round((seconds ?? 0) / 60)
  const line =
    problem ||
    (state === 'writing'
      ? words.writingSaid(minutes(writing.done), minutes(writing.seconds))
      : state === 'failed' && !asking
        ? `${words.writingStopped(minutes(writing.done))} ${writing.why === 'size' ? words.writingTooLarge : words.tryWhy(writing.why)}`
        : asking && writing.by
          ? words.writeAsk(minutes(writing.seconds), writing.host ?? '')
          : asking
            ? words.writeNeeds
            : '')
  const wrong = !!problem || (state === 'failed' && !asking)
  return (
    <div className="mt-8 flex flex-col items-start gap-2 text-meta text-muted">
      {wrong && <Notice tone="danger">{line}</Notice>}
      <p role="status" className="empty:hidden">
        {!wrong && line}
      </p>
      {state === 'writing' ? (
        <Button size="sm" className={TALL} onClick={() => void stop()}>
          {words.writeStop}
        </Button>
      ) : asking ? (
        <div key="asked" className="flex gap-2">
          {writing.by ? (
            <Button size="sm" variant="primary" className={TALL} onClick={() => void start()}>
              {words.writeStart}
            </Button>
          ) : (
            <Button size="sm" variant="primary" className={TALL} onClick={settings}>
              {words.writeChoose}
            </Button>
          )}
          <Button size="sm" variant="ghost" className={TALL} onClick={() => setAsking(false)}>
            {words.cancel}
          </Button>
        </div>
      ) : (
        <div key="ask" className="flex gap-4">
          <Button variant="link" size="sm" className={TALL} onClick={() => setAsking(true)}>
            {state === 'failed' || writing.done ? words.writeGoOn : words.writeSaid}
          </Button>
          {state === 'failed' && SETTINGS.includes(writing.why ?? '') && (
            <Button variant="link" size="sm" className={TALL} onClick={settings}>
              {words.settings}
            </Button>
          )}
        </div>
      )}
    </div>
  )
}
