import { useEffect, useRef, useState, type ReactNode } from 'react'
import { api, Refusal, type Item, type SoundWork as Work } from '../api'
import type { Words } from '../i18n/words'
import { dropSound } from '../offline/sounds'
import { go } from '../settings/route'
import { Button, Notice } from '../ui'

/** How often it is asked how far the work got. */
const EVERY = 4000

/** Why it stopped, where going on would stop again until the settings change. */
const SETTINGS = ['key', 'model', 'unreachable']
const TALL = 'min-h-11 md:min-h-8'

const minutes = (seconds?: number) => Math.round((seconds ?? 0) / 60)
const doing = (state?: Work['state']) => state === 'writing' || state === 'making'
const over = (state?: Work['state']) => state === 'written' || state === 'made'

/** Under an episode whose podcast publishes no transcript: has the person's model write what is said. */
export function WriteSaid({ words, item, onWritten }: { words: Words; item: Item; onWritten: () => void }) {
  return (
    <SoundWork
      words={words}
      id={item.id}
      calls={{ look: api.transcript, start: api.writeTranscript, stop: api.stopTranscript }}
      ask={words.writeSaid}
      yes={words.writeStart}
      needs={words.writeNeeds}
      takes={(w) => words.writeAsk(minutes(w.seconds), w.host ?? '')}
      goes={(w) => words.writingSaid(minutes(w.done), minutes(w.seconds))}
      onOver={onWritten}
    />
  )
}

/** Under an article, once the person set up a voice: has it say the article, and then plays it from its start. */
export function MakeSpeech({
  words,
  item,
  playing,
  onListen,
  onChange,
  onRemove,
}: {
  words: Words
  item: Item
  playing?: boolean
  onListen: () => void
  /** The article has its sound now, or not any more: it is to be read again. */
  onChange: () => void
  onRemove: () => void
}) {
  const [asked, setAsked] = useState(false)
  async function remove() {
    if (!asked) return setAsked(true)
    onRemove()
    await api.removeSpeech(item.id).catch(() => {})
    await dropSound(item).catch(() => {})
    onChange()
  }
  if (item.spoken)
    return (
      <div className="mt-2 flex min-h-11 flex-wrap items-center gap-x-4 text-meta text-muted md:min-h-8">
        <span role="status">{asked ? words.speechForgetAsk : words.speechReady}</span>
        <span className="flex gap-4">
          {!asked && (
            <Button variant="link" size="sm" className={TALL} onClick={onListen}>
              {playing ? words.pause : words.listen}
            </Button>
          )}
          <Button key="remove" variant="link" size="sm" className={TALL} onClick={() => void remove()}>
            {words.saidForget}
          </Button>
          {asked && (
            <Button variant="ghost" size="sm" className={TALL} onClick={() => setAsked(false)}>
              {words.cancel}
            </Button>
          )}
        </span>
      </div>
    )
  const lang = document.documentElement.lang || 'en'
  return (
    <SoundWork
      words={words}
      id={item.id}
      calls={{ look: api.speech, start: api.makeSpeech, stop: api.removeSpeech }}
      ask={words.speechMake}
      yes={words.speechStart}
      takes={(w) =>
        words.speechAsk((w.characters ?? 0).toLocaleString(lang), Math.max(1, minutes(w.seconds)), w.host ?? '')
      }
      goes={(w) => words.speechMaking(minutes(w.done), Math.max(1, minutes(w.seconds)))}
      onOver={onChange}
    />
  )
}

/** Something a sound service of the person's does for one article, in the background: the quiet link that asks for it, what
 * it takes and where it goes, then how far it got, or why it stopped. */
function SoundWork({
  words,
  id,
  calls,
  ask,
  yes,
  needs,
  takes,
  goes,
  onOver,
}: {
  words: Words
  id: number
  calls: Record<'look' | 'start', (id: number) => Promise<Work>> & { stop: (id: number) => Promise<void> }
  ask: string
  yes: string
  /** What to say when no service is set up; without it there is nothing to see. */
  needs?: string
  takes: (work: Work) => ReactNode
  goes: (work: Work) => ReactNode
  onOver: () => void
}) {
  const [work, setWork] = useState<Work | null>(null)
  const [asking, setAsking] = useState(false)
  const [problem, setProblem] = useState('')
  const box = useRef<HTMLDivElement>(null)
  // What it takes is taller than the link: on a phone it would open under the bar.
  useEffect(() => {
    if (asking) box.current?.scrollIntoView?.({ block: 'nearest' })
  }, [asking])
  const now = useRef({ calls, onOver })
  useEffect(() => {
    now.current = { calls, onOver }
  })

  const state = work?.state
  useEffect(() => {
    let gone = false
    const look = () =>
      now.current.calls.look(id).then(
        (w) => !gone && setWork(w),
        () => {},
      )
    if (!state) void look()
    if (over(state)) now.current.onOver()
    const t = doing(state) ? setInterval(look, EVERY) : undefined
    return () => {
      gone = true
      clearInterval(t)
    }
  }, [id, state])

  if (!work || over(state) || (!work.by && !needs)) return null

  async function start() {
    setAsking(false)
    setProblem('')
    try {
      setWork(await calls.start(id))
    } catch (err) {
      setProblem(err instanceof Refusal && err.message ? err.message : words.offline)
    }
  }
  async function stop() {
    await calls.stop(id).catch(() => {})
    setWork(await calls.look(id).catch(() => work))
  }

  const settings = () => go({ view: 'settings', section: 'listening' })
  const failed = state === 'failed' && !asking
  const why = work.why === 'size' ? words.writingTooLarge : words.tryWhy(work.why)
  const wrong = problem || (failed && `${words.writingStopped(minutes(work.done))} ${why}`)
  return (
    <div ref={box} className="mt-8 flex scroll-mb-32 flex-col items-start gap-2 text-meta text-muted lg:scroll-mb-8">
      {wrong && <Notice tone="danger">{wrong}</Notice>}
      <p role="status" className={`empty:hidden ${asking ? 'text-default' : ''}`}>
        {!wrong && (doing(state) ? goes(work) : asking && (work.by ? takes(work) : needs))}
      </p>
      {doing(state) ? (
        <Button size="sm" className={TALL} onClick={() => void stop()}>
          {words.writeStop}
        </Button>
      ) : asking ? (
        <div key="asked" className="flex gap-2">
          <Button size="sm" variant="primary" className={TALL} onClick={() => (work.by ? void start() : settings())}>
            {work.by ? yes : words.writeChoose}
          </Button>
          <Button size="sm" variant="ghost" className={TALL} onClick={() => setAsking(false)}>
            {words.cancel}
          </Button>
        </div>
      ) : (
        <div key="ask" className="flex gap-4">
          <Button variant="link" size="sm" className={TALL} onClick={() => setAsking(true)}>
            {state === 'failed' || work.done ? words.writeGoOn : ask}
          </Button>
          {state === 'failed' && SETTINGS.includes(work.why ?? '') && (
            <Button variant="link" size="sm" className={TALL} onClick={settings}>
              {words.settings}
            </Button>
          )}
        </div>
      )}
    </div>
  )
}
