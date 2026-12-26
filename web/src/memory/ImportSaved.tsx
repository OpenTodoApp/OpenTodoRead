import { useCallback, useEffect, useState } from 'react'
import { api, Refusal, type Imported } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { Dialog } from '../reader/Dialog'
import { Button, Problem } from '../ui'

/** The links saved in another app, or what was highlighted in books there, from the file it gave: first what is in it, then, if the person says so, into
 * the memory. */
export function ImportSaved({
  words,
  files,
  found: known,
  onImported,
  onClose,
}: {
  words: Words
  files: File[]
  /** What is in the file, when it is known already. */
  found?: Imported
  onImported: (r: Imported) => void
  onClose: () => void
}) {
  const [found, setFound] = useState(known)
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')
  const reason = useCallback(
    (e: unknown) => {
      if (!(e instanceof Refusal)) return words.offline
      if (e.code === 'reader_list') return words.importNoList
      return e.code === 'not_saved_links' ? words.importNotTheirs : e.message || words.offline
    },
    [words],
  )

  useEffect(() => {
    if (known) return
    let gone = false
    api.importSaved(files, true).then(
      (r) => !gone && setFound(r),
      (e: unknown) => !gone && setProblem(reason(e)),
    )
    return () => {
      gone = true
    }
  }, [files, known, reason])

  async function bring() {
    setBusy(true)
    setProblem('')
    try {
      onImported(await api.importSaved(files, false))
    } catch (e) {
      setProblem(reason(e))
      setBusy(false)
    }
  }

  return (
    <Dialog
      title={words.importSaved}
      words={words}
      onClose={onClose}
      help={<HelpLink words={words} page="memory" topic={words.memory} />}
    >
      <div className="flex flex-col gap-5">
        {found ? (
          <div className="flex flex-col gap-1 text-body text-default">
            {found.books > 0 && (
              <>
                <p className="font-semibold text-strong">{words.importBooks(found.from, found.books)}</p>
                <p>{words.importHighlights(found.highlightsAdded)}</p>
              </>
            )}
            {(found.found > 0 || found.books === 0) && (
              <>
                <p className="font-semibold text-strong">{words.importFound(found.from, found.found)}</p>
                {found.found > 0 && <p>{words.importNew(found.added, found.found)}</p>}
              </>
            )}
            {found.later > 0 && <p>{words.importLater(found.later)}</p>}
            {found.feed > 0 && <p>{words.importFeed(found.feed)}</p>}
            {found.skipped > 0 && <p>{words.importSkipped(found.skipped)}</p>}
            {found.added > found.withText && <p className="text-muted">{words.importTexts}</p>}
          </div>
        ) : (
          !problem && (
            <p role="status" className="text-body text-muted">
              {words.importReading}
            </p>
          )
        )}
        <Problem>{problem}</Problem>
        <div className="flex justify-end gap-2">
          <Button onClick={onClose}>{words.cancel}</Button>
          <Button
            variant="primary"
            disabled={!found || found.found + found.books === 0 || busy}
            onClick={() => void bring()}
          >
            {busy ? words.importing : words.importDo}
          </Button>
        </div>
      </div>
    </Dialog>
  )
}
