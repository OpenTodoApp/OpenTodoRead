import { useEffect, useId, useMemo, useState } from 'react'
import { api } from '../api'
import { Button, Notice, SaveBar, SettingsSection, useDraft } from '../ui'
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

  useEffect(() => {
    api.pickPrompt().then(setSaved, onFail)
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

  return (
    <>
      <SettingsSection title={words.pickPrompt} description={words.pickPromptHint}>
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
