import { useEffect, useState, type FormEvent } from 'react'
import { api, Refusal, type Entity, type Watcher } from '../api'
import { EngineDialog, problemOf } from '../discover/WebEngine'
import { WebField } from '../discover/WebField'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { NotifyField } from '../notify/NotifyField'
import { Button, Field, Problem } from '../ui'
import { Dialog } from './Dialog'

/** Makes a watcher, or changes or removes one: its name, the words it looks for and, off the demo, whether it
 * notifies and the address it tells. */
export function WatcherDialog({
  words,
  watcher,
  typed = '',
  entity,
  web: onWeb = false,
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
  /** For a new watcher: the name it finds, by the atlas. */
  entity?: Entity
  /** It looks on the web too, unless the person says otherwise. */
  web?: boolean
  demo: boolean
  onClose: () => void
  onSaved: (w: Watcher) => void
  onRemoved: () => void
}) {
  const [name, setName] = useState(watcher?.name ?? entity?.name ?? '')
  const [look, setLook] = useState(watcher?.words ?? typed)
  const [hook, setHook] = useState(watcher?.hook ?? '')
  const [notify, setNotify] = useState(watcher?.notify ?? false)
  const [web, setWeb] = useState(watcher?.web || onWeb)
  const [busy, setBusy] = useState(false)
  const [sure, setSure] = useState(false)
  const [problem, setProblem] = useState('')
  // The key that signs what the address receives, once there is an address.
  const [key, setKey] = useState('')
  const wantsKey = !demo && hook.trim() !== ''
  useEffect(() => {
    if (wantsKey && !key)
      api.hookKey().then(
        (k) => setKey(k.key),
        () => {},
      )
  }, [wantsKey, key])

  // Turning the web on asks for the search engine when there is none yet.
  const wantsEngine = !demo && web && !watcher?.web
  const [asking, setAsking] = useState(false)
  useEffect(() => {
    if (wantsEngine)
      api.engine().then(
        (e) => setAsking(!e.ready),
        () => {}, // saving says what is wrong
      )
  }, [wantsEngine])

  async function run(work: () => Promise<void>) {
    setBusy(true)
    setProblem('')
    try {
      await work()
    } catch (err) {
      setProblem(
        err instanceof Refusal
          ? words.find.problem[err.code]
            ? problemOf(words, err.code)
            : err.message || words.offline
          : words.offline,
      )
    } finally {
      setBusy(false)
    }
  }

  function submit(e: FormEvent) {
    e.preventDefault()
    const w = {
      name: name.trim(),
      words: look.trim(),
      entityId: watcher?.entityId ?? entity?.id,
      hook: hook.trim(),
      notify,
      web,
    }
    void run(async () => {
      if (watcher) {
        await api.changeWatcher(watcher.id, web && !watcher.web ? { ...w, lang: appLang() } : w)
        const again = web && (!watcher.web || w.words !== watcher.words)
        onSaved({
          ...watcher,
          ...w,
          name: w.name || w.words,
          ...((again || !web) && { webAt: undefined, webProblem: undefined, webNow: again }),
        })
      } else {
        const made = (await api.addWatcher(web ? { ...w, lang: appLang() } : w)).watcher
        onSaved({ ...made, webNow: web })
      }
    })
  }

  return (
    <>
      <Dialog
        title={watcher ? words.editWatcher : words.newWatcher}
        onClose={onClose}
        words={words}
        help={<HelpLink words={words} page="watchers" topic={words.watchers} />}
      >
        <form className="flex flex-col gap-4" onSubmit={submit}>
          <Field
            label={words.watcherWords}
            hint={words.watcherWordsHint}
            value={look}
            onChange={(e) => setLook(e.target.value)}
            maxLength={200}
            autoFocus
            required={!watcher?.entityId && !entity}
          />
          <Field
            label={words.watcherName}
            placeholder={look.trim()}
            value={name}
            onChange={(e) => setName(e.target.value)}
            maxLength={80}
          />
          {!demo && (
            <WebField
              words={words}
              checked={web}
              problem={watcher?.web ? watcher.webProblem : undefined}
              onChange={setWeb}
            />
          )}
          {!demo && <NotifyField words={words} checked={notify} onChange={setNotify} />}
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
          {wantsKey && key && (
            <div className="flex flex-col gap-1.5 text-meta text-muted">
              <p>{words.watcherSigned}</p>
              <div className="flex items-center gap-2">
                <input
                  readOnly
                  value={key}
                  aria-label={words.watcherKey}
                  className="ui-input min-w-0 flex-1 font-mono text-meta"
                  onFocus={(e) => e.target.select()}
                />
                <Button
                  variant="ghost"
                  disabled={busy}
                  onClick={() => void run(async () => setKey((await api.renewHookKey()).key))}
                >
                  {words.watcherNewKey}
                </Button>
              </div>
            </div>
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
      {/* Beside the form, not in it: a form inside another would save both. */}
      {asking && (
        <EngineDialog
          words={words}
          searching={false}
          onClose={() => (setAsking(false), setWeb(false))}
          onReady={() => setAsking(false)}
        />
      )}
    </>
  )
}

const appLang = () => document.documentElement.lang || 'en'
