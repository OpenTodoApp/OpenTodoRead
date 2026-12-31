import { useEffect, useMemo, useState } from 'react'
import { api, type How, type Signal, type TriedPicks } from '../api'
import { Icon, type IconName, SaveBar, SettingsSection, useDraft } from '../ui'
import { OwnWords } from './OwnWords'
import type { PageProps } from './page'
import { go } from './route'

/** How the five of today are chosen: by what the person asks of the AI, in their words, among the best by their signals;
 * without a request (or without an AI) the signals choose. */
export function Today({ words, onNote, onFail, onToday }: PageProps & { onToday: () => void }) {
  const [saved, setSaved] = useState<{ prompt: string; ai: boolean } | null>(null)
  const base = useMemo(() => ({ prompt: saved?.prompt ?? '' }), [saved])
  const { draft, set, dirty } = useDraft(base)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  // What was in the field before the AI rewrote it with the thumbs; the rewritten text is the draft itself.
  const [before, setBefore] = useState<string>()
  const [tried, setTried] = useState<TriedPicks>()
  const [used, setUsed] = useState(false)
  const [asking, setAsking] = useState<'try' | 'thumbs' | 'use'>()
  const [problem, setProblem] = useState('')
  const [how, setHow] = useState<How | null>(null)

  useEffect(() => {
    api.pickPrompt().then(setSaved, onFail)
    api.how().then(setHow, onFail)
    // Once, when the page opens: onFail is a new function on every render of the settings.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const why = (e: unknown) => (e instanceof Error && e.message ? e.message : words.offline)
  const request = draft.prompt.trim()

  /** Another text in the field: what was tried was said of the one before. */
  function write(prompt: string) {
    set({ prompt })
    setTried(undefined)
    setUsed(false)
    setProblem('')
  }

  async function save() {
    setBusy(true)
    setError('')
    try {
      const now = await api.setPickPrompt(request)
      setSaved(now)
      set({ prompt: now.prompt })
      setBefore(undefined)
      setTried(undefined)
      onNote(now.prompt ? words.pickSaved : words.pickCleared)
    } catch (e) {
      setError(why(e))
      setProblem(tried ? why(e) : '')
    } finally {
      setBusy(false)
    }
  }

  async function ask(what: 'try' | 'thumbs' | 'use', run: () => Promise<void>) {
    setAsking(what)
    setProblem('')
    try {
      await run()
    } catch (e) {
      setProblem(why(e))
    } finally {
      setAsking(undefined)
    }
  }

  const tryIt = () =>
    ask('try', async () => {
      setUsed(false)
      setTried(await api.tryPickPrompt(request))
    })

  const fromThumbs = () =>
    ask('thumbs', async () => {
      const { prompt } = await api.draftPickPrompt(request)
      write(prompt)
      setBefore(draft.prompt)
    })

  const use = () =>
    ask('use', async () => {
      const now = await api.setPickPrompt(request)
      setSaved(now)
      set({ prompt: now.prompt })
      const today = await api.today(true)
      if (today.by !== 'ai') throw new Error(today.note)
      setBefore(undefined)
      setTried(undefined)
      setUsed(true)
    })

  async function weigh(kind: Signal['kind'], weight: number) {
    setHow((h) => h && { ...h, signals: h.signals.map((x) => (x.kind === kind ? { ...x, weight } : x)) })
    try {
      setHow(await api.weigh({ [kind]: weight }))
      onNote(`${words.signalName[kind]}: ${words.weightWords[steps.indexOf(weight)]}`)
    } catch (e) {
      onFail(e)
    }
  }

  const more = how?.learned.reduce((n, l) => n + l.more, 0) ?? 0
  const less = how?.learned.reduce((n, l) => n + l.less, 0) ?? 0
  return (
    <>
      {saved && (
        <OwnWords
          words={words}
          ai={saved.ai}
          text={draft.prompt}
          thumbs={more + less}
          busy={asking}
          problem={problem}
          before={before}
          tried={tried}
          used={used}
          onText={write}
          onTry={() => void tryIt()}
          onThumbs={() => void fromThumbs()}
          onBack={() => {
            write(before ?? '')
            setBefore(undefined)
          }}
          onUse={() => void use()}
          onLater={dirty ? () => void save() : undefined}
          onSee={onToday}
          onSetUp={() => go({ view: 'settings', section: 'ai' })}
        />
      )}
      {how && (
        <SettingsSection title={words.whatCounts} description={words.whatCountsLine}>
          {how.signals.map((sg) => (
            <div key={sg.kind} className="flex flex-col gap-3 py-3 sm:flex-row sm:items-center">
              <span className="flex min-w-0 flex-1 items-center gap-3">
                <span className="grid size-8 shrink-0 place-items-center rounded-full bg-accent-soft text-accent">
                  <Icon name={signalIcon[sg.kind]} size="sm" />
                </span>
                <span className="flex min-w-0 flex-col">
                  <span className="text-body text-strong">{words.signalName[sg.kind]}</span>
                  <span className="text-meta text-muted">{words.signalHint[sg.kind]}</span>
                </span>
              </span>
              <span className="flex items-center gap-3 sm:w-64">
                <input
                  type="range"
                  min={0}
                  max={steps.length - 1}
                  step={1}
                  value={nearest(sg.weight)}
                  aria-label={words.signalName[sg.kind]}
                  aria-valuetext={words.weightWords[nearest(sg.weight)]}
                  onChange={(e) => void weigh(sg.kind, steps[Number(e.target.value)])}
                  className="min-w-0 flex-1 accent-accent"
                />
                <span className="w-24 text-meta text-default">{words.weightWords[nearest(sg.weight)]}</span>
              </span>
            </div>
          ))}
        </SettingsSection>
      )}
      {how && (
        <SettingsSection
          title={words.learnedTitle}
          description={how.learned.length ? words.learnedLine(more, less) : words.learnedNone}
        >
          {how.learned.length > 0 && (
            <div className="flex flex-wrap gap-2 py-3">
              {how.learned.map((l) => (
                <span
                  key={l.sourceId}
                  className={`inline-flex items-center gap-1.5 rounded-full px-3 py-1 text-meta ${
                    l.effect >= 0 ? 'bg-success-soft text-on-success-soft' : 'bg-danger-soft text-on-danger-soft'
                  }`}
                >
                  <Icon name={l.effect >= 0 ? 'thumbs-up' : 'thumbs-down'} size="xs" />
                  {l.source}
                  <span className="font-semibold tabular-nums">
                    {l.effect > 0 ? '+' : ''}
                    {l.effect}
                  </span>
                </span>
              ))}
            </div>
          )}
        </SettingsSection>
      )}
      <SaveBar
        dirty={dirty && !tried?.picks.length}
        busy={busy}
        error={error}
        words={words}
        onSave={() => void save()}
        onDiscard={() => {
          write(saved?.prompt ?? '')
          setBefore(undefined)
        }}
      />
    </>
  )
}

/** The weights a signal can take, as the slider's steps: off, a little, usual, more, much more. */
const steps = [0, 0.5, 1, 1.5, 2]
const nearest = (w: number) => steps.reduce((best, s, i) => (Math.abs(s - w) < Math.abs(steps[best] - w) ? i : best), 0)

const signalIcon: Record<Signal['kind'], IconName> = {
  covered: 'newspaper',
  echo: 'library',
  taste: 'heart',
  rule: 'layers',
  recent: 'clock',
  source: 'thumbs-up',
  only: 'rss',
}
