import { useEffect, useRef, useState, type ChangeEvent, type KeyboardEvent, type ReactNode } from 'react'
import { api, type Drawn, type Person } from '../api'
import type { Words } from '../i18n/words'
import { Dialog } from '../reader/Dialog'
import { Button, Face, HUES, Problem, SegmentedControl } from '../ui'
import { COVERS, FIRST_FACE } from '../ui/Face'
import { CENTRE, toJpeg, type View } from './crop'
import { PhotoCrop } from './PhotoCrop'

/** One choice among drawings, as a radio group: the arrows choose, and Tab leaves it. */
function Choices<T extends string>({
  label,
  options,
  value,
  onChange,
  className,
  children,
}: {
  label: string
  options: { id: T; name: string }[]
  value: T
  onChange: (v: T) => void
  className: string
  children: (id: T, on: boolean) => ReactNode
}) {
  const row = useRef<HTMLDivElement>(null)
  const at = options.findIndex((o) => o.id === value)
  const move = (e: KeyboardEvent) => {
    const by = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }[e.key]
    if (!by) return
    e.preventDefault()
    const next = (at + by + options.length) % options.length
    onChange(options[next].id)
    row.current?.querySelectorAll('button')[next].focus()
  }
  return (
    <div ref={row} role="radiogroup" aria-label={label} onKeyDown={move} className={className}>
      {options.map((o) => (
        <button
          key={o.id}
          type="button"
          role="radio"
          aria-checked={o.id === value}
          aria-label={o.name}
          data-tip={o.name}
          tabIndex={o.id === value ? 0 : -1}
          onClick={() => onChange(o.id)}
          className="grid min-h-9 min-w-9 cursor-pointer place-items-center rounded-full outline-none focus-visible:ring-2 focus-visible:ring-focus max-lg:min-h-11 max-lg:min-w-11"
        >
          {children(o.id, o.id === value)}
        </button>
      ))}
    </div>
  )
}

/** The person's picture: their initials or a drawing in a colour, or a photo, cropped here. */
export function FaceDialog({
  words,
  me,
  onDone,
  onClose,
  start,
}: {
  words: Words
  me: Person
  onDone: (me: Person) => void
  onClose: () => void
  /** A photo already chosen, for the stories. */
  start?: ImageBitmap
}) {
  const [tab, setTab] = useState<'drawn' | 'photo'>(start || me.face?.kind === 'photo' ? 'photo' : 'drawn')
  const [drawn, setDrawn] = useState<Drawn>(me.face && me.face.kind !== 'photo' ? me.face : FIRST_FACE)
  const [photo, setPhoto] = useState<ImageBitmap | undefined>(start)
  const [view, setView] = useState<View>(CENTRE)
  const [problem, setProblem] = useState('')
  const [busy, setBusy] = useState(false)
  useEffect(() => () => photo?.close(), [photo])

  async function choose(e: ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0]
    e.target.value = ''
    if (!file) return
    setProblem('')
    try {
      // Decoded here and drawn on a canvas: the file itself is never sent.
      const read = await createImageBitmap(file)
      setView(CENTRE)
      setPhoto(read)
    } catch {
      setProblem(words.photoUnread)
    }
  }

  async function save() {
    setBusy(true)
    setProblem('')
    try {
      const { me: now } = await (tab === 'photo' && photo
        ? api.setPicture(await toJpeg(photo, view))
        : api.setFace(drawn))
      onDone(now)
    } catch {
      setProblem(words.offline)
      setBusy(false)
    }
  }

  return (
    <Dialog title={words.yourPicture} words={words} onClose={onClose}>
      <SegmentedControl
        label={words.yourPicture}
        value={tab}
        onChange={setTab}
        options={[
          { id: 'drawn', label: words.drawings },
          { id: 'photo', label: words.photo },
        ]}
      />
      {tab === 'drawn' ? (
        <>
          <div className="flex justify-center py-1">
            <Face of={{ ...me, face: drawn }} size="xl" />
          </div>
          <Choices
            label={words.yourPicture}
            options={[
              { id: 'initials' as Drawn['kind'], name: words.yourInitials },
              ...COVERS.map((c) => ({ id: c as Drawn['kind'], name: words.covers[c] })),
            ]}
            value={drawn.kind}
            onChange={(kind) => setDrawn({ ...drawn, kind })}
            className="grid grid-cols-3 justify-items-center gap-2 sm:grid-cols-6"
          >
            {(kind, on) => (
              <span className={`rounded-full p-0.5 ${on ? 'ring-2 ring-focus' : ''}`}>
                <Face of={{ ...me, face: { ...drawn, kind } }} size="lg" />
              </span>
            )}
          </Choices>
          <Choices
            label={words.colour}
            options={HUES.map((h) => ({ id: h, name: words.hues[h] }))}
            value={drawn.hue}
            onChange={(hue) => setDrawn({ ...drawn, hue })}
            className="grid grid-cols-6 justify-items-center gap-1 sm:grid-cols-12"
          >
            {(hue, on) => (
              <span className={`rounded-full p-0.5 ${on ? 'ring-2 ring-focus' : ''}`}>
                <span data-hue={hue} className="block size-6 rounded-full bg-hue-solid" />
              </span>
            )}
          </Choices>
        </>
      ) : (
        <div className="flex flex-col items-center gap-4">
          {photo ? <PhotoCrop words={words} photo={photo} view={view} onView={setView} /> : <Face of={me} size="xl" />}
          <label className="ui-btn ui-btn--secondary ui-btn--md cursor-pointer focus-within:ring-2 focus-within:ring-focus">
            {photo || me.face?.kind === 'photo' ? words.anotherPhoto : words.choosePhoto}
            <input type="file" accept="image/*" className="sr-only" onChange={(e) => void choose(e)} />
          </label>
          <p className="text-meta text-muted">{words.photoLine}</p>
        </div>
      )}
      <Problem>{problem}</Problem>
      <div className="flex justify-end gap-2">
        <Button onClick={onClose}>{words.cancel}</Button>
        <Button variant="primary" disabled={busy || (tab === 'photo' && !photo)} onClick={() => void save()}>
          {words.save}
        </Button>
      </div>
    </Dialog>
  )
}
