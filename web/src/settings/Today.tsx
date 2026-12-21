import { useEffect, useId, useMemo, useState } from 'react'
import { api, type How, type Signal } from '../api'
import { Button, Icon, type IconName, Notice, SaveBar, SettingsSection, useDraft } from '../ui'
import type { PageProps } from './page'

/** How the five of today are chosen: the person's prompt, which the AI reads; without one (or without an AI) their
 * signals choose. The words are in the section's lead. */
export function Today({ words, onNote, onFail }: PageProps) {
  const [saved, setSaved] = useState<{ prompt: string; ai: boolean } | null>(null)
  const base = useMemo(() => ({ prompt: saved?.prompt ?? '' }), [saved])
  const { draft, set, dirty, reset } = useDraft(base)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const id = useId()
  // A prompt the AI drafted from the corrections, for the person to take or leave.
  const [drafted, setDrafted] = useState<{ prompt?: string; problem?: string } | null>(null)
  const [drafting, setDrafting] = useState(false)
  const [how, setHow] = useState<How | null>(null)

  useEffect(() => {
    api.pickPrompt().then(setSaved, onFail)
    api.how().then(setHow, onFail)
    // Once, when the page opens: onFail is a new function on every render of the settings.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  async function save() {
    setBusy(true)
    setError('')
    try {
      setSaved(await api.setPickPrompt(draft.prompt.trim()))
      onNote(words.pickSaved)
    } catch (e) {
      setError(e instanceof Error && e.message ? e.message : words.offline)
    } finally {
      setBusy(false)
    }
  }

  async function improve() {
    setDrafting(true)
    try {
      setDrafted({ prompt: (await api.draftPickPrompt(draft.prompt.trim())).prompt })
    } catch (e) {
      setDrafted({ problem: e instanceof Error && e.message ? e.message : words.offline })
    } finally {
      setDrafting(false)
    }
  }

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
      <SettingsSection title={words.aiChooses} description={words.pickPromptHint}>
        <div className="py-4">
          <label htmlFor={id} className="sr-only">
            {words.pickPrompt}
          </label>
          <textarea
            id={id}
            value={draft.prompt}
            onChange={(e) => set({ prompt: e.target.value })}
            placeholder={words.pickPromptPlaceholder}
            maxLength={2000}
            rows={5}
            className="w-full resize-y rounded-card bg-sunken px-3 py-2 text-body text-default outline-none placeholder:text-faint focus:ring-2 focus:ring-focus/30"
          />
          {saved?.ai && (
            <div className="mt-3 flex flex-col items-start gap-3">
              <Button size="sm" onClick={() => void improve()} disabled={drafting}>
                {words.draftPrompt}
              </Button>
              <p className="text-meta text-muted">{words.draftPromptHint}</p>
              {drafted?.problem && <Notice tone="danger">{drafted.problem}</Notice>}
              {drafted?.prompt && (
                <Notice
                  action={
                    <Button
                      size="sm"
                      variant="primary"
                      onClick={() => {
                        set({ prompt: drafted.prompt })
                        setDrafted(null)
                      }}
                    >
                      {words.useDraft}
                    </Button>
                  }
                >
                  {drafted.prompt}
                </Notice>
              )}
            </div>
          )}
          {saved && !saved.ai && (
            <div className="mt-3">
              <Notice>{words.pickNoAI}</Notice>
            </div>
          )}
        </div>
      </SettingsSection>
      <SaveBar dirty={dirty} busy={busy} error={error} words={words} onSave={() => void save()} onDiscard={reset} />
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
}
