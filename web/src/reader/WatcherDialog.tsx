import { useState, type FormEvent } from 'react'
import { api, Refusal, type Watcher } from '../api'
import type { Words } from '../i18n/words'
import { Button, Field, Problem } from '../ui'
import { Dialog } from './Dialog'

/** Makes a watcher, or changes or removes one: its name, the words it looks for and, off the demo, the address it
 * tells. */
export function WatcherDialog({
  words,
  watcher,
  typed = '',
  demo,
  onClose,
  onSaved,
  onRemoved,
}: {
  words: Words
  /** The watcher to change; absent to make one. */
  watcher?: Watcher
  /** For a new watcher: the words searched. */
  typed?: string
  demo: boolean
  onClose: () => void
  onSaved: (w: Watcher) => void
  onRemoved: () => void
}) {
  const [name, setName] = useState(watcher?.name ?? '')
  const [look, setLook] = useState(watcher?.words ?? typed)
  const [hook, setHook] = useState(watcher?.hook ?? '')
  const [busy, setBusy] = useState(false)
  const [sure, setSure] = useState(false)
  const [problem, setProblem] = useState('')

  async function run(work: () => Promise<void>) {
    setBusy(true)
    setProblem('')
    try {
      await work()
    } catch (err) {
      setProblem(err instanceof Refusal && err.message ? err.message : words.offline)
    } finally {
      setBusy(false)
    }
  }

  function submit(e: FormEvent) {
    e.preventDefault()
    const w = { name: name.trim(), words: look.trim(), entityId: watcher?.entityId, hook: hook.trim() }
    void run(async () => {
      if (watcher) {
        await api.changeWatcher(watcher.id, w)
        onSaved({ ...watcher, ...w, name: w.name || w.words })
      } else onSaved((await api.addWatcher(w)).watcher)
    })
  }

  return (
    <Dialog title={watcher ? words.editWatcher : words.newWatcher} onClose={onClose} words={words}>
      <form className="flex flex-col gap-4" onSubmit={submit}>
        <Field
          label={words.watcherWords}
          hint={words.watcherWordsHint}
          value={look}
          onChange={(e) => setLook(e.target.value)}
          maxLength={200}
          autoFocus
          required={!watcher?.entityId}
        />
        <Field
          label={words.watcherName}
          hint={words.watcherNameHint}
          value={name}
          onChange={(e) => setName(e.target.value)}
          maxLength={80}
        />
        {!demo && (
          <Field
            label={words.watcherHook}
            hint={words.watcherHookHint}
            value={hook}
            onChange={(e) => setHook(e.target.value)}
            placeholder="https://ntfy.sh/…"
            inputMode="url"
            maxLength={500}
          />
        )}
        <Problem>{problem}</Problem>
        <div className="flex items-center gap-2">
          {watcher && (
            <Button
              variant={sure ? 'danger' : 'ghost'}
              disabled={busy}
              onClick={() =>
                sure ? void run(async () => (await api.removeWatcher(watcher.id), onRemoved())) : setSure(true)
              }
            >
              {sure ? words.removeSure : words.remove}
            </Button>
          )}
          <span className="flex-1" />
          <Button onClick={onClose}>{words.cancel}</Button>
          <Button variant="primary" type="submit" disabled={busy}>
            {words.save}
          </Button>
        </div>
      </form>
    </Dialog>
  )
}
