import { useState, type DragEvent, type ReactNode } from 'react'
import type { Words } from '../i18n/words'
import { Icon } from '../ui'

/** Takes a file dropped on it, or a link dragged from another window, as if its text were pasted. */
export function Dropped({
  className = '',
  onText,
  children,
}: {
  className?: string
  onText?: (text: string) => void
  children: ReactNode
}) {
  const [over, setOver] = useState(false)
  const takes = (e: DragEvent) => !!onText && ['Files', 'text/uri-list'].some((t) => e.dataTransfer.types.includes(t))
  return (
    <div
      className={`${className} ${over ? 'rounded-card outline-2 outline-offset-8 outline-accent outline-dashed' : ''}`}
      onDragOver={(e) => {
        if (!takes(e)) return
        e.preventDefault()
        setOver(true)
      }}
      onDragLeave={(e) => !e.currentTarget.contains(e.relatedTarget as Node | null) && setOver(false)}
      onDrop={(e) => {
        if (!takes(e)) return
        e.preventDefault()
        setOver(false)
        const file = e.dataTransfer.files[0]
        if (file) void file.text().then(onText)
        else onText?.(e.dataTransfer.getData('text/uri-list') || e.dataTransfer.getData('text/plain'))
      }}
    >
      {children}
    </div>
  )
}

/** A file with sources in it: that of another reader, the bookmarks of a browser, a list. */
export function FileInput({ onText }: { onText: (text: string) => void }) {
  return (
    <input
      type="file"
      accept=".opml,.xml,.csv,.html,.htm,.txt,.md,text/*"
      className="sr-only"
      onChange={(e) => {
        const file = e.target.files?.[0]
        e.target.value = '' // the same file may be chosen again
        if (file) void file.text().then(onText)
      }}
    />
  )
}

export function FileButton({ words, onText }: { words: Words; onText: (text: string) => void }) {
  return (
    <label className="ui-btn ui-btn--ghost ui-btn--sm -ms-3 cursor-pointer self-start focus-within:outline-2 focus-within:outline-focus max-lg:min-h-11">
      <Icon name="file-text" size="sm" />
      {words.several.file}
      <FileInput onText={onText} />
    </label>
  )
}
