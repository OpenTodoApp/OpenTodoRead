import { useEffect, useId, useRef } from 'react'
import type { TriedPicks } from '../api'
import type { Words } from '../i18n/words'
import { Button, Icon, type IconName, Notice, SettingsSection } from '../ui'

const stepIcon: IconName[] = ['layers', 'pencil', 'star']

/** What the person asks of the AI that chooses their five, in their words ("Provala subito"): how the request is used,
 * drawn in three steps; one field, where a version rewritten from the thumbs also lands, to change or to undo; and what
 * it would choose today, before anything is saved. It only draws what it is given; Today.tsx holds the state. */
export function OwnWords({
  words,
  ai,
  text,
  thumbs,
  busy,
  problem,
  before,
  tried,
  used,
  onText,
  onTry,
  onThumbs,
  onBack,
  onUse,
  onLater,
  onSee,
  onSetUp,
}: {
  words: Words
  ai: boolean
  text: string
  /** How many corrections of the last 30 days a rewriting would read. */
  thumbs: number
  busy?: 'try' | 'thumbs' | 'use'
  problem?: string
  /** What was in the field before it was rewritten from the thumbs. */
  before?: string
  tried?: TriedPicks
  /** What was tried is now today's choice. */
  used?: boolean
  onText: (text: string) => void
  onTry: () => void
  onThumbs: () => void
  onBack: () => void
  onUse: () => void
  /** Saves the request and leaves today as it is; none when it is saved already. */
  onLater?: () => void
  /** To the five of today. */
  onSee: () => void
  onSetUp: () => void
}) {
  const id = useId()
  const result = useRef<HTMLDivElement>(null)
  // What was asked for comes into view.
  useEffect(() => {
    if (tried) result.current?.scrollIntoView?.({ block: 'nearest', behavior: 'smooth' })
  }, [tried])
  if (!ai)
    return (
      <SettingsSection title={words.ownWords}>
        <div className="flex flex-col gap-3 py-4 sm:flex-row sm:items-center sm:gap-8">
          <div className="min-w-0 flex-1">
            <p className="text-body font-medium text-strong">{words.wordsNeedAI}</p>
            <p className="mt-1 text-meta text-muted">{words.wordsNeedAILine}</p>
            {text && (
              <p className="mt-2 text-meta text-muted">
                {words.wordsKept} <q className="text-default">{text}</q>
              </p>
            )}
          </div>
          <Button className="self-start sm:self-center" onClick={onSetUp}>
            {words.setUpAI}
          </Button>
        </div>
      </SettingsSection>
    )
  const entering = tried?.picks.filter((p) => !p.now).length ?? 0
  return (
    <SettingsSection title={words.ownWords}>
      <div className="flex flex-col gap-4 py-4">
        <ol className="grid grid-cols-3 gap-2 sm:gap-0">
          {words.wordsSteps.map((s, i) => (
            <li key={s.name} className="relative flex min-w-0 flex-col items-center gap-1.5 px-1 text-center">
              {i > 0 && (
                <span
                  aria-hidden="true"
                  className="absolute end-[calc(50%+1.75rem)] top-4 w-[calc(100%-3.5rem)] border-t border-dashed border-default"
                />
              )}
              <span className={`grid size-8 place-items-center rounded-full bg-accent-soft text-on-accent-soft`}>
                <Icon name={stepIcon[i]} size="sm" />
              </span>
              <span className="text-meta font-medium text-strong">{s.name}</span>
              <span className="text-hint text-muted">{s.line}</span>
            </li>
          ))}
        </ol>

        <div>
          <label htmlFor={id} className="mb-2 block text-body font-medium text-strong">
            {words.pickPrompt}
          </label>
          <textarea
            id={id}
            value={text}
            onChange={(e) => onText(e.target.value)}
            placeholder={words.pickPromptPlaceholder}
            maxLength={2000}
            rows={3}
            disabled={busy === 'thumbs'}
            className="ui-input field-sizing-content max-h-80 min-h-24 resize-none leading-relaxed disabled:opacity-60"
          />
          {!text && (
            <div className="mt-2 flex flex-wrap gap-2">
              {words.wordsStart.map((w) => (
                <Button key={w} size="sm" className="max-lg:min-h-11" onClick={() => onText(`${w}. `)}>
                  <Icon name="plus" size="sm" /> {w}
                </Button>
              ))}
            </div>
          )}
        </div>

        {before !== undefined && (
          <div className="route-rise flex items-start gap-2.5 rounded-control bg-accent-soft px-3 py-2.5 text-meta">
            <Icon name="sparkles" size="sm" className="mt-0.5 shrink-0 text-accent" />
            <div role="status" className="min-w-0 flex-1">
              <p className="text-strong">{words.thumbsAdded(thumbs)}</p>
              <p className="mt-0.5 text-default">{words.thumbsAddedWhy}</p>
            </div>
            <Button size="sm" className="shrink-0 max-lg:min-h-11" onClick={onBack}>
              <Icon name="rotate-ccw" size="sm" /> {words.undo}
            </Button>
          </div>
        )}

        <div className="flex flex-wrap items-center gap-2">
          <Button
            variant={tried ? 'secondary' : 'primary'}
            className="max-lg:min-h-11"
            onClick={onTry}
            disabled={!!busy || !text.trim()}
          >
            <Icon name="play" size="sm" /> {busy === 'try' ? words.tryingWords : words.tryWords}
          </Button>
          {text.trim() && thumbs > 0 && before === undefined && (
            <Button variant="ghost" className="max-lg:min-h-11" onClick={onThumbs} disabled={!!busy}>
              <Icon name="thumbs-up" size="sm" /> {busy === 'thumbs' ? words.addingThumbs : words.addThumbs}
              <span className="text-muted tabular-nums">{thumbs}</span>
            </Button>
          )}
        </div>

        {used && (
          <Notice
            tone="success"
            action={
              <Button size="sm" onClick={onSee}>
                {words.seeFive}
              </Button>
            }
          >
            {words.useTodayDone}
          </Notice>
        )}
        {problem && <Notice tone="danger">{problem}</Notice>}
      </div>

      {tried && tried.picks.length === 0 && <p className="py-4 text-meta text-muted">{words.triedNothing}</p>}
      {tried && tried.picks.length > 0 && (
        <div
          ref={result}
          role="region"
          aria-labelledby={`${id}-tried`}
          className="scroll-my-4 route-rise flex flex-col gap-3 py-4"
        >
          <h3 id={`${id}-tried`} className="flex flex-wrap items-baseline gap-x-2 text-body font-medium text-strong">
            {words.triedTitle}
            <span className="text-meta font-normal text-muted">{words.triedChanged(entering)}</span>
          </h3>
          <ol className="flex flex-col gap-3">
            {tried.picks.map((p, i) => (
              <li key={p.id} className="flex gap-3">
                <span
                  className={`mt-0.5 grid size-5 shrink-0 place-items-center rounded-full text-hint tabular-nums ${p.now ? 'bg-sunken text-muted' : 'bg-accent text-on-accent'}`}
                >
                  {i + 1}
                </span>
                <div className="min-w-0 flex-1">
                  <p className="text-body text-strong">{p.title}</p>
                  <p className="text-meta text-muted">
                    {!p.now && <span className="font-medium text-accent">{words.triedNew} · </span>}
                    {p.source} · <span className="text-default">{p.why}</span>
                  </p>
                </div>
              </li>
            ))}
          </ol>
          {tried.leaving.length > 0 && (
            <p className="text-meta text-muted">
              {words.triedOut}: {tried.leaving.map((l) => `“${l.title}”`).join(', ')}
            </p>
          )}
          <div className="flex flex-wrap items-center gap-2">
            <Button variant="primary" className="max-lg:min-h-11" onClick={onUse} disabled={!!busy}>
              {busy === 'use' ? words.savingWords : words.useToday}
            </Button>
            {onLater && (
              <Button variant="ghost" className="max-lg:min-h-11" onClick={onLater} disabled={!!busy}>
                {words.useTomorrow}
              </Button>
            )}
          </div>
        </div>
      )}
    </SettingsSection>
  )
}
