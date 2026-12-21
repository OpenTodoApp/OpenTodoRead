import { useState, type FormEvent, type ReactNode } from 'react'
import type { Bond, QuestionPage, Step } from '../api'
import type { Words } from '../i18n/words'
import { Button, Chip, hueOf, Icon, Problem } from '../ui'
import { bondHue, StepForm } from './StepForm'

/** A question the person carries (design A, "La domanda", chosen by the maintainer): on top what they think now; below,
 * how they got there, each kept article with its highlight, how it bears on the question and why, and the moments they
 * changed their mind; then what could continue it. */
export function QuestionView({
  words,
  lang,
  page: { question: q, steps, next },
  problem,
  onBack,
  onReword,
  onRemove,
  onThink,
  onAdd,
  onChangeStep,
  onRemoveStep,
  onOpenKept,
}: {
  words: Words
  lang: string
  page: QuestionPage
  problem?: string
  onBack: () => void
  onReword: (question: string) => void
  onRemove: () => void
  /** A new thought: what the person thinks from now on. */
  onThink: (text: string) => void
  onAdd: (keptId: number, s: { bond?: Bond; text: string }) => void
  onChangeStep: (id: number, s: { bond?: Bond; text?: string }) => void
  onRemoveStep: (id: number) => void
  onOpenKept: (id: number) => void
}) {
  const [rewording, setRewording] = useState(false)
  const [sure, setSure] = useState(false)
  const [adding, setAdding] = useState<number>()
  const now = steps.findLast((s) => !s.kept)
  const past = steps.filter((s) => s !== now)
  const first = steps.find((s) => !s.kept)

  return (
    <>
      <div className="sticky top-0 z-10 flex h-12 items-center gap-1 bg-surface/95 px-3 backdrop-blur max-lg:box-content max-lg:pt-[env(safe-area-inset-top)]">
        <Button
          variant="ghost"
          size="sm"
          className="ui-btn--icon max-lg:min-h-11 max-lg:min-w-11"
          aria-label={words.back}
          onClick={onBack}
        >
          <Icon name="arrow-left" />
        </Button>
        <Button
          variant="ghost"
          size="sm"
          className="ui-btn--icon ml-auto max-lg:min-h-11 max-lg:min-w-11"
          aria-label={words.rewordQuestion}
          title={words.rewordQuestion}
          onClick={() => setRewording(true)}
        >
          <Icon name="pencil" />
        </Button>
        <Button
          variant={sure ? 'danger' : 'ghost'}
          size="sm"
          className={`max-lg:min-h-11 ${sure ? '' : 'ui-btn--icon max-lg:min-w-11'}`}
          aria-label={sure ? undefined : words.removeQuestion}
          title={words.removeQuestion}
          onClick={() => (sure ? onRemove() : setSure(true))}
          onBlur={() => setSure(false)}
        >
          {sure ? words.removeQuestionSure : <Icon name="x" />}
        </Button>
      </div>
      <div className="mx-auto max-w-[44rem] px-5 pt-4 pb-32 lg:px-8 lg:pt-6 lg:pb-20">
        {rewording ? (
          <Reword
            words={words}
            was={q.title}
            onCancel={() => setRewording(false)}
            onSave={(text) => {
              setRewording(false)
              onReword(text)
            }}
          />
        ) : (
          <h1 className="font-serif text-[2rem] leading-[1.12] tracking-[-0.015em] text-strong lg:text-[2.75rem]">
            {q.title}
          </h1>
        )}
        <Problem>{problem}</Problem>
        <Now
          key={now ? `${now.id} ${now.text}` : ''}
          words={words}
          now={now}
          onThink={onThink}
          onFix={(id, text) => onChangeStep(id, { text })}
        />
        {past.length > 0 && (
          <ol className="mt-10">
            {past.map((s) => (
              <StepRow
                key={`${s.id} ${s.bond} ${s.text}`}
                words={words}
                lang={lang}
                step={s}
                lead={s === first ? words.thought : words.changedMind}
                onChange={(c) => onChangeStep(s.id, c)}
                onRemove={() => onRemoveStep(s.id)}
                onOpenKept={onOpenKept}
              />
            ))}
          </ol>
        )}
        {next.length > 0 && (
          <section aria-labelledby="next" className="mt-10">
            <h2 id="next" className="text-title text-strong">
              {words.couldContinue}
            </h2>
            <ul className="mt-2 divide-y divide-soft">
              {next.map((k) => (
                <li key={k.id} className="py-2.5">
                  <div className="flex items-center gap-3">
                    <Dot source={k.source} />
                    <button
                      type="button"
                      onClick={() => onOpenKept(k.id)}
                      className="min-h-8 min-w-0 flex-1 cursor-pointer text-left text-body text-strong hover:underline"
                    >
                      {k.title} <span className="text-meta text-muted">{k.source}</span>
                    </button>
                    {adding !== k.id && (
                      <Button
                        size="sm"
                        className="max-lg:min-h-11"
                        aria-label={`${words.add}: ${k.title}`}
                        onClick={() => setAdding(k.id)}
                      >
                        {words.add}
                      </Button>
                    )}
                  </div>
                  {adding === k.id && (
                    <StepForm
                      words={words}
                      action={words.add}
                      onCancel={() => setAdding(undefined)}
                      onSave={(s) => {
                        setAdding(undefined)
                        onAdd(k.id, s)
                      }}
                    />
                  )}
                </li>
              ))}
            </ul>
          </section>
        )}
      </div>
    </>
  )
}

function Dot({ source }: { source: string }) {
  return <span aria-hidden="true" data-hue={hueOf(source)} className="size-2 shrink-0 rounded-full bg-hue-solid" />
}

/** What the person thinks now. Writing again asks whether they changed their mind, which keeps what they thought in its
 * place, or only corrects the words. */
function Now({
  words,
  now,
  onThink,
  onFix,
}: {
  words: Words
  now?: Step
  onThink: (text: string) => void
  onFix: (id: number, text: string) => void
}) {
  const [writing, setWriting] = useState(!now)
  const [text, setText] = useState(now?.text ?? '')
  const said = text.trim()
  if (now && !writing)
    return (
      <section aria-label={words.thinkNow} className="mt-6 rounded-card bg-accent-soft p-5">
        <p className="flex items-center justify-between text-meta text-on-accent-soft">
          <span className="flex items-center gap-1.5">
            {words.thinkNow}
            <ByAi words={words} step={now} />
          </span>
          <Button
            variant="ghost"
            size="sm"
            className="ui-btn--icon -my-2 -mr-2 max-lg:min-h-11 max-lg:min-w-11"
            aria-label={words.changeStep(now.text)}
            onClick={() => setWriting(true)}
          >
            <Icon name="pencil" size="sm" />
          </Button>
        </p>
        <p className="mt-1 font-serif text-[1.375rem] leading-[1.35] whitespace-pre-line text-strong">{now.text}</p>
      </section>
    )
  return (
    <form
      className={`mt-6 rounded-card ${now ? 'bg-accent-soft p-5' : 'bg-sunken px-4 py-3'}`}
      onSubmit={(e) => {
        e.preventDefault()
        if (said && said !== now?.text) onThink(said)
        setWriting(!now)
      }}
    >
      <textarea
        value={text}
        autoFocus={!!now}
        onChange={(e) => setText(e.target.value)}
        aria-label={now ? words.thinkNow : words.thinkSoFar}
        placeholder={words.thinkSoFar}
        maxLength={4000}
        rows={1}
        className={`field-sizing-content w-full resize-none bg-transparent text-strong outline-none placeholder:text-muted ${
          now || text ? 'font-serif text-[1.375rem] leading-[1.35]' : 'text-body'
        }`}
      />
      {(now || said) && (
        <div className="mt-3 flex flex-wrap items-center gap-2">
          <Button variant="primary" type="submit" disabled={!said || said === now?.text} className="max-lg:min-h-11">
            {now ? words.changedMind : words.save}
          </Button>
          {now && (
            <>
              <Button
                disabled={!said || said === now.text}
                className="max-lg:min-h-11"
                onClick={() => {
                  setWriting(false)
                  onFix(now.id, said)
                }}
              >
                {words.onlyFix}
              </Button>
              <Button
                variant="ghost"
                className="max-lg:min-h-11"
                onClick={() => {
                  setText(now.text)
                  setWriting(false)
                }}
              >
                {words.cancel}
              </Button>
            </>
          )}
        </div>
      )}
    </form>
  )
}

function ByAi({ words, step }: { words: Words; step: Step }) {
  return step.addedBy === 'ai' ? (
    <span title={words.addedByAi}>
      <Icon name="sparkles" size="xs" label={words.addedByAi} />
    </span>
  ) : null
}

function StepRow({
  words,
  lang,
  step: s,
  lead,
  onChange,
  onRemove,
  onOpenKept,
}: {
  words: Words
  lang: string
  step: Step
  /** What stands above a thought. */
  lead: string
  onChange: (c: { bond?: Bond; text: string }) => void
  onRemove: () => void
  onOpenKept: (id: number) => void
}) {
  const [changing, setChanging] = useState(false)
  const month = new Date(s.at).toLocaleDateString(lang, { month: 'short', year: 'numeric' })
  const change = (
    <Button
      variant="ghost"
      size="sm"
      className="ui-btn--icon -my-1.5 ml-auto shrink-0 text-muted max-lg:-my-3 max-lg:min-h-11 max-lg:min-w-11"
      aria-label={words.changeStep(s.kept?.title ?? s.text)}
      aria-expanded={changing}
      onClick={() => setChanging(!changing)}
    >
      <Icon name="ellipsis" size="sm" />
    </Button>
  )
  if (!s.kept)
    return (
      <Rail
        mark={
          <span className="absolute top-0 -left-[13px] flex size-6 items-center justify-center rounded-full bg-accent-soft text-on-accent-soft">
            <Icon name="pencil" size="xs" />
          </span>
        }
      >
        <p className="flex items-center gap-2 text-meta text-muted">
          {lead}
          <time dateTime={s.at}>{month}</time>
          <ByAi words={words} step={s} />
          {change}
        </p>
        <p className="mt-0.5 font-serif text-[1.1875rem] leading-[1.4] whitespace-pre-line text-strong">{s.text}</p>
        {changing && (
          <Button size="sm" className="mt-2 max-lg:min-h-11" onClick={onRemove}>
            {words.takeOut}
          </Button>
        )}
      </Rail>
    )
  return (
    <Rail
      mark={
        <span
          aria-hidden="true"
          data-hue={s.bond ? bondHue[s.bond] : 'slate'}
          className="absolute top-1 -left-[7px] size-3 rounded-full bg-hue-solid ring-4 ring-[var(--ot-surface)]"
        />
      }
    >
      <p className="flex items-center gap-x-2 text-meta text-muted">
        <span className="min-w-0 truncate text-default">{s.kept.source}</span>
        <time dateTime={s.at} className="shrink-0">
          {month}
        </time>
        {s.kept.category && (
          <span className="flex min-w-0 items-center gap-1">
            <Icon name="folder" size="xs" className="shrink-0" />
            <span className="truncate">{s.kept.category.split('/').join(' › ')}</span>
          </span>
        )}
        <ByAi words={words} step={s} />
        {change}
      </p>
      <h2 className="mt-1.5 text-title text-strong">
        <button
          type="button"
          onClick={() => onOpenKept(s.kept!.id)}
          className="cursor-pointer text-left hover:underline"
        >
          {s.kept.title}
        </button>
      </h2>
      {s.kept.quote && (
        <blockquote className="mt-3 line-clamp-5 border-l-2 border-accent pl-3 font-serif text-[1.0625rem] leading-[1.6] text-default">
          {s.kept.quote}
        </blockquote>
      )}
      {changing ? (
        <StepForm
          words={words}
          bond={s.bond}
          text={s.text}
          action={words.save}
          onCancel={() => setChanging(false)}
          onRemove={onRemove}
          onSave={(c) => {
            setChanging(false)
            onChange(c)
          }}
        />
      ) : (
        (s.bond || s.text) && (
          <p className="mt-3 flex items-start gap-2 text-body text-default">
            {s.bond && <Chip hue={bondHue[s.bond]}>{words[s.bond]}</Chip>}
            <span className="min-w-0 whitespace-pre-line">{s.text}</span>
          </p>
        )
      )}
    </Rail>
  )
}

function Rail({ mark, children }: { mark: ReactNode; children: ReactNode }) {
  return (
    <li className="relative border-l-2 border-default pb-8 pl-6 last:pb-1">
      {mark}
      {children}
    </li>
  )
}

function Reword({
  words,
  was,
  onSave,
  onCancel,
}: {
  words: Words
  was: string
  onSave: (q: string) => void
  onCancel: () => void
}) {
  const [text, setText] = useState(was)
  return (
    <QuestionForm words={words} text={text} onText={setText} onSubmit={() => onSave(text.trim())}>
      <Button variant="primary" type="submit" disabled={!text.trim()} className="max-lg:min-h-11">
        {words.save}
      </Button>
      <Button variant="ghost" onClick={onCancel} className="max-lg:min-h-11">
        {words.cancel}
      </Button>
    </QuestionForm>
  )
}

/** The words of a question, written as large as they are read. */
function QuestionForm({
  words,
  text,
  onText,
  onSubmit,
  children,
}: {
  words: Words
  text: string
  onText: (t: string) => void
  onSubmit: () => void
  children: ReactNode
}) {
  return (
    <form
      onSubmit={(e: FormEvent) => {
        e.preventDefault()
        if (text.trim()) onSubmit()
      }}
    >
      <textarea
        value={text}
        autoFocus
        onChange={(e) => onText(e.target.value.replace(/\n/g, ' '))}
        onKeyDown={(e) => {
          if (e.key !== 'Enter' || e.nativeEvent.isComposing) return
          e.preventDefault()
          e.currentTarget.form?.requestSubmit()
        }}
        aria-label={words.newQuestion}
        placeholder={words.questionHint}
        maxLength={200}
        rows={1}
        className="field-sizing-content w-full resize-none bg-transparent font-serif text-[2rem] leading-[1.12] tracking-[-0.015em] text-strong outline-none placeholder:text-faint lg:text-[2.75rem]"
      />
      <div className="mt-4 flex items-center gap-2">{children}</div>
    </form>
  )
}

/** Opening a question: its words, nothing else; what one thinks comes on its page. */
export function NewQuestion({
  words,
  problem,
  onOpen,
  onBack,
}: {
  words: Words
  problem?: string
  onOpen: (question: string) => void
  onBack: () => void
}) {
  const [text, setText] = useState('')
  return (
    <div className="mx-auto max-w-[44rem] px-5 pt-16 pb-16 lg:px-8 lg:pt-[4.5rem]">
      <QuestionForm words={words} text={text} onText={setText} onSubmit={() => onOpen(text.trim())}>
        <Button variant="primary" type="submit" disabled={!text.trim()} className="max-lg:min-h-11">
          {words.openQuestion}
        </Button>
        <Button variant="ghost" onClick={onBack} className="max-lg:min-h-11">
          {words.cancel}
        </Button>
      </QuestionForm>
      <Problem>{problem}</Problem>
    </div>
  )
}
