import { useCallback, useEffect, useState } from 'react'
import { Refusal, type Imported } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { Dialog } from '../reader/Dialog'
import { Button, Problem } from '../ui'
import { why } from '../why'
import { FileButton } from './FileRow'
import { Sending } from './sending'

/** The links saved in another app, or what was highlighted in books there, from the file it gave: first what is in it, then, if the person says so, into
 * the memory. */
export function ImportSaved({
  words,
  files: chosen,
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
  const [files, setFiles] = useState(chosen)
  const [noList, setNoList] = useState(false) // the .zip of a Reader library came without its .csv
  const [found, setFound] = useState(known)
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')
  const [sending] = useState(() => new Sending())
  const [gone, setGone] = useState<number>() // how much of a large file, while it is sent
  const reason = useCallback(
    (e: unknown) => (e instanceof Refusal && e.code === 'not_saved_links' ? words.importNotTheirs : why(e, words)),
    [words],
  )

  useEffect(() => {
    if (known) return
    const closed = new AbortController()
    sending.ask(files, true, closed.signal, setGone).then(
      (r) => !closed.signal.aborted && setFound(r),
      (e: unknown) => {
        if (closed.signal.aborted) return
        if (e instanceof Refusal && e.code === 'reader_list') setNoList(true)
        else setProblem(reason(e))
      },
    )
    return () => closed.abort()
  }, [files, known, reason, sending])

  const reading = !found && !problem && !(noList && files.length === 1)

  function addList([list]: File[]) {
    setProblem('')
    setFiles([chosen[0], list])
  }

  async function bring() {
    setBusy(true)
    setProblem('')
    try {
      onImported(await sending.ask(files, false, new AbortController().signal, setGone))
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
            <p role="status" className={`text-body ${reading ? 'text-muted' : 'text-default'}`}>
              {!reading ? words.importNoList : gone === undefined ? words.importReading : words.importSending}
            </p>
          )
        )}
        {gone !== undefined && (
          <div
            role="progressbar"
            aria-label={words.importSending}
            aria-valuemin={0}
            aria-valuemax={100}
            aria-valuenow={Math.round(gone * 100)}
            className="h-1.5 overflow-hidden rounded-full bg-sunken"
          >
            <div
              className="h-full rounded-full bg-accent transition-[width] duration-500"
              style={{ width: `${Math.round(gone * 100)}%` }}
            />
          </div>
        )}
        <Problem>{problem}</Problem>
        <div className="flex justify-end gap-2">
          <Button onClick={onClose}>{words.cancel}</Button>
          {noList && !found ? (
            <FileButton
              className="ui-btn--primary ui-btn--md"
              accept=".csv,text/csv"
              disabled={reading}
              onFiles={addList}
            >
              {words.importChooseList}
            </FileButton>
          ) : (
            <Button
              variant="primary"
              disabled={!found || found.found + found.books === 0 || busy}
              onClick={() => void bring()}
            >
              {busy ? words.importing : words.importDo}
            </Button>
          )}
        </div>
      </div>
    </Dialog>
  )
}
