import { useEffect, useState, type FormEvent } from 'react'
import { api, Refusal, type Item, type Mute, type MuteFor } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { Button, Field, Problem, SegmentedControl } from '../ui'
import { Dialog } from './Dialog'
import { Sample } from './Sample'

/** Mutes a subject for a while: its words, written as a search, for how long, and what would leave the lists now. */
export function MuteDialog({
  words,
  typed = '',
  onClose,
  onMuted,
}: {
  words: Words
  /** The words searched, when the dialog opens from a search. */
  typed?: string
  onClose: () => void
  onMuted: (m: Mute) => void
}) {
  const [look, setLook] = useState(typed)
  const [time, setTime] = useState<MuteFor>('week')
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')
  const preview = usePreview(look.trim())

  async function submit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setProblem('')
    try {
      onMuted((await api.mute({ words: look.trim(), for: time }, document.documentElement.lang || 'en')).mute)
    } catch (err) {
      setProblem(err instanceof Refusal && err.message ? err.message : words.offline)
      setBusy(false)
    }
  }

  return (
    <Dialog
      title={words.muteSubject}
      onClose={onClose}
      words={words}
      help={<HelpLink words={words} page="rules" topic={words.muteSubject} />}
    >
      <form className="flex flex-col gap-4" onSubmit={(e) => void submit(e)}>
        <Field
          label={words.muteWords}
          hint={words.watcherWordsHint}
          value={look}
          onChange={(e) => setLook(e.target.value)}
          maxLength={200}
          autoFocus
          required
        />
        <div className="flex flex-col gap-1.5">
          <span aria-hidden="true" className="text-meta font-medium text-default">
            {words.muteFor}
          </span>
          <SegmentedControl
            label={words.muteFor}
            value={time}
            onChange={setTime}
            options={(['day', 'week', 'month', 'always'] as const).map((id) => ({ id, label: words.muteTimes[id] }))}
          />
        </div>
        {preview && <Sample line={words.mutePreview(preview.matches)} items={preview.items} />}
        <Problem>{problem}</Problem>
        <div className="flex justify-end gap-2">
          <Button onClick={onClose}>{words.cancel}</Button>
          <Button variant="primary" type="submit" disabled={busy || !look.trim()}>
            {words.mute}
          </Button>
        </div>
      </form>
    </Dialog>
  )
}

/** What would leave the lists, asked a moment after the words stop changing; nothing while they ask for nothing. */
function usePreview(look: string) {
  const [preview, setPreview] = useState<{ for: string; matches: number; items: Item[] } | null>(null)
  useEffect(() => {
    if (!look) return
    let live = true
    const t = setTimeout(() => {
      api.previewMute(look).then(
        (got) => live && setPreview({ for: look, ...got }),
        () => {},
      )
    }, 250)
    return () => {
      live = false
      clearTimeout(t)
    }
  }, [look])
  return preview?.for === look ? preview : null
}
