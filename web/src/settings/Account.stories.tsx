import type { Meta, StoryObj } from '@storybook/react-vite'
import { useEffect, useState } from 'react'
import type { FaceOf, Person } from '../api'
import { it as words } from '../i18n/words'
import { Face } from '../ui'
import { COVERS } from '../ui/Face'
import { Account } from './Account'
import { FaceDialog } from './FaceDialog'

// The account: who the person is, and their picture.
const meta: Meta = { title: 'Settings/Account', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => {}
const ada: Person = { email: 'ada@example.com', name: 'Ada Lovelace', face: { kind: 'sun', hue: 'indigo' } }

function Shown({ start }: { start?: Person }) {
  const [me, setMe] = useState(start ?? ada)
  return (
    <div className="min-h-dvh bg-canvas max-lg:bg-ground">
      <main className="mx-auto max-w-[45rem] space-y-8 px-4 pt-10 pb-16">
        <h1 className="text-h1 text-strong max-lg:text-display">{words.account}</h1>
        <Account words={words} me={me} demo={false} onMe={setMe} onNote={nothing} onOut={nothing} />
      </main>
    </div>
  )
}

export const Page: StoryObj = { render: () => <Shown /> }

export const Provider: StoryObj = {
  render: () => (
    <Shown start={{ ...ada, sso: { name: 'Authentik', only: true, connected: true, as: 'ada@home.example' } }} />
  ),
}

export const Drawings: StoryObj = {
  render: () => (
    <>
      <Shown />
      <FaceDialog words={words} me={ada} onDone={nothing} onClose={nothing} />
    </>
  ),
}

/** A landscape, drawn here: no photo of anyone is needed to see the crop. */
function useLandscape() {
  const [photo, setPhoto] = useState<ImageBitmap>()
  useEffect(() => {
    const c = Object.assign(document.createElement('canvas'), { width: 600, height: 400 })
    const at = c.getContext('2d')!
    const fill = (colour: string, path: string) => {
      at.fillStyle = colour
      at.fill(new Path2D(path))
    }
    fill('lightskyblue', 'M0 0H600V400H0Z')
    fill('moccasin', 'M430 90a44 44 0 1 0 .1 0Z')
    fill('steelblue', 'M0 290 190 110 330 260 420 190 600 330V400H0Z')
    fill('seagreen', 'M0 340Q160 270 320 330T600 320V400H0Z')
    void createImageBitmap(c).then(setPhoto)
  }, [])
  return photo
}

function Photographed() {
  const photo = useLandscape()
  return (
    <>
      <Shown />
      {photo && <FaceDialog words={words} me={ada} start={photo} onDone={nothing} onClose={nothing} />}
    </>
  )
}
export const Photo: StoryObj = { render: () => <Photographed /> }

const faces: FaceOf[] = [{ kind: 'initials', hue: 'teal' }, ...COVERS.map((kind) => ({ kind, hue: 'orange' as const }))]
export const Faces: StoryObj = {
  render: () => (
    <div className="flex flex-col gap-4 bg-canvas p-6">
      {(['sm', 'lg', 'xl'] as const).map((size) => (
        <div key={size} className="flex flex-wrap items-center gap-3">
          {faces.map((face) => (
            <Face key={face.kind} of={{ ...ada, face }} size={size} />
          ))}
        </div>
      ))}
    </div>
  ),
}
