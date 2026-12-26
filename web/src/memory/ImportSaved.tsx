import { useCallback, useEffect, useState } from 'react'
import { api, Refusal, type Imported } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { Dialog } from '../reader/Dialog'
import { Button, Problem } from '../ui'
import { FileButton } from './FileRow'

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
  const reason = useCallback(
    (e: unknown) => {
      if (!(e instanceof Refusal)) return words.offline
      return e.code === 'not_saved_links' ? words.importNotTheirs : e.message || words.offline
    },
    [words],
  )

  useEffect(() => {
    if (known) return
    let gone = false
    api.importSaved(files, true).then(
      (r) => !gone && setFound(r),
      (e: unknown) => {
        if (gone) return
        if (e instanceof Refusal && e.code === 'reader_list') setNoList(true)
        else setProblem(reason(e))
      },
    )
    return () => {
      gone = true
    }
  }, [files, known, reason])

  const reading = !found && !problem && !(noList && files.length === 1)

  function addList([list]: File[]) {
    setProblem('')
    setFiles([chosen[0], list])
  }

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
            <p role="status" className={`text-body ${reading ? 'text-muted' : 'text-default'}`}>
              {reading ? words.importReading : words.importNoList}
            </p>
          )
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
