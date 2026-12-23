import { useState } from 'react'
import type { Words } from '../i18n/words'
import { Dialog } from '../reader/Dialog'
import { Button } from '../ui'

/** Where to paste when the browser does not let the app read the clipboard. A paste goes on by itself. */
export function PasteTheme({
  words,
  onText,
  onClose,
}: {
  words: Words
  onText: (text: string) => void
  onClose: () => void
}) {
  const [text, setText] = useState('')
  return (
    <Dialog title={words.pasteTheme} words={words} onClose={onClose} sheet>
      <textarea
        className="ui-input min-h-28 w-full py-2"
        data-focus
        rows={4}
        value={text}
        aria-label={words.pasteThemeField}
        placeholder={words.pasteThemeField}
        spellCheck={false}
        onChange={(e) => setText(e.target.value)}
        onPaste={(e) => {
          const pasted = e.clipboardData.getData('text/plain')
          if (!pasted.trim()) return
          e.preventDefault()
          onText(pasted)
        }}
      />
      <div className="flex justify-end">
        <Button variant="primary" disabled={!text.trim()} onClick={() => onText(text)}>
          {words.goOn}
        </Button>
      </div>
    </Dialog>
  )
}
