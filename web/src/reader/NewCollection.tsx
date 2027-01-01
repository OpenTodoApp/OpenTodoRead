import { useState, type FormEvent } from 'react'
import type { Words } from '../i18n/words'
import { Button, Field } from '../ui'
import { Dialog } from './Dialog'

/** The name of a collection to make, for the article just dropped on "New collection". */
export function NewCollection({
  words,
  onName,
  onClose,
}: {
  words: Words
  onName: (name: string) => void
  onClose: () => void
}) {
  const [name, setName] = useState('')
  function add(e: FormEvent) {
    e.preventDefault()
    if (name.trim()) onName(name.trim())
  }
  return (
    <Dialog title={words.newLabel} words={words} onClose={onClose}>
      <form onSubmit={add} className="flex flex-col gap-4">
        <Field
          label={words.collectionName}
          value={name}
          onChange={(e) => setName(e.target.value)}
          maxLength={200}
          data-focus
        />
        <Button variant="primary" type="submit" className="self-end" disabled={!name.trim()}>
          {words.add}
        </Button>
      </form>
    </Dialog>
  )
}
