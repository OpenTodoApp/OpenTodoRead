import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { api, type Loose, type Tidy } from '../api'
import { en } from '../i18n/words'
import { CollectMenu } from '../reader/DecideMenus'
import { TidyPage } from './TidyPage'

const nothing = () => {}
const thing = (id: number, title: string): Loose => ({ id, title, source: 'Paper' })
const all: Tidy = {
  groups: [
    { label: 'Science/Space', things: [thing(1, 'The moon'), { kept: 9, title: 'A book on Mars', source: '' }] },
    { label: 'Bread', new: true, things: [thing(2, 'Flour'), thing(3, 'Yeast'), thing(4, 'An oven')] },
  ],
  rest: [thing(5, 'Alone'), thing(6, 'Apart')],
}

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

describe('tidying up', () => {
  let bulk: ReturnType<typeof vi.spyOn>
  let n = 0
  beforeEach(() => {
    n = 0
    vi.spyOn(api, 'tidy').mockResolvedValue(all)
    vi.spyOn(api, 'suggested').mockResolvedValue({ labels: [] })
    bulk = vi.spyOn(api, 'bulk').mockImplementation(async () => ({ changed: 2, undo: `u${++n}` }))
  })
  const open = async (onDone = vi.fn<(text: string, back: () => Promise<void>) => void>()) => {
    render(
      <TidyPage
        words={en}
        collections={['Science/Space', 'Cooking']}
        onDone={onDone}
        onOpen={nothing}
        onBack={nothing}
        onMenu={nothing}
      />,
    )
    await screen.findByText('The moon')
    return onDone
  }
  const group = (name: string) => within(screen.getByRole('region', { name }))

  it('files a group without what was let go', async () => {
    const done = await open()
    fireEvent.click(screen.getByRole('checkbox', { name: 'The moon' }))
    fireEvent.click(group('Science › Space').getByRole('button', { name: en.loose.hereIn('Science › Space') }))
    await waitFor(() => expect(done).toHaveBeenCalled())
    expect(bulk).toHaveBeenCalledWith({ ids: [], kept: [9], do: 'label', label: 'Science/Space' })
    // What was not filed stays.
    expect(screen.getByText('The moon')).toBeTruthy()
    expect(screen.queryByText('A book on Mars')).toBeNull()
  })

  it('gives a new one another name, files them all and takes it all back, the last first', async () => {
    const back = vi.spyOn(api, 'undoBulk').mockResolvedValue(undefined as never)
    const done = await open()
    fireEvent.change(screen.getByDisplayValue('Bread'), { target: { value: 'cooking' } })
    fireEvent.click(screen.getByRole('button', { name: en.loose.all }))
    await waitFor(() => expect(done).toHaveBeenCalled())
    // The collection there is, whatever the capitals.
    expect(bulk).toHaveBeenLastCalledWith({ ids: [2, 3, 4], kept: [], do: 'label', label: 'Cooking' })
    expect(screen.queryByText('Flour')).toBeNull()
    await done.mock.calls[0][1]()
    expect(back.mock.calls.map((c) => c[0])).toEqual(['u2', 'u1'])
    expect(await screen.findByText('Flour')).toBeTruthy()
  })

  it('does not file a new one without a name', async () => {
    await open()
    fireEvent.change(screen.getByDisplayValue('Bread'), { target: { value: ' / ' } })
    expect(screen.getAllByRole<HTMLButtonElement>('button', { name: en.loose.make })[0].disabled).toBe(true)
    // One group is left: there is no "all".
    expect(screen.queryByRole('button', { name: en.loose.all })).toBeNull()
  })

  it('files by hand what is alone', async () => {
    await open()
    const alone = group(en.loose.alone)
    expect(alone.getByRole<HTMLButtonElement>('button', { name: en.loose.into }).disabled).toBe(true)
    fireEvent.click(alone.getByRole('checkbox', { name: 'Apart' }))
    fireEvent.click(alone.getByRole('button', { name: en.loose.into }))
    fireEvent.click(await screen.findByRole('menuitemcheckbox', { name: 'Cooking' }))
    await waitFor(() => expect(bulk).toHaveBeenCalledWith({ ids: [6], kept: [], do: 'label', label: 'Cooking' }))
  })

  it('says so when nothing is left', async () => {
    vi.spyOn(api, 'tidy').mockResolvedValue({ groups: [], rest: [] })
    render(<TidyPage words={en} collections={[]} onDone={nothing} onOpen={nothing} onBack={nothing} onMenu={nothing} />)
    expect(await screen.findByText(en.loose.done)).toBeTruthy()
  })
})

describe('choosing a collection', () => {
  const collections = ['Cooking', 'Énergie', 'Science/Space']
  const names = () => screen.queryAllByRole('menuitemcheckbox').map((r) => r.getAttribute('data-name'))
  const open = () => {
    const choose = vi.fn(async () => true)
    render(
      <CollectMenu
        words={en}
        collections={collections}
        chosen={[]}
        about={{ ids: [1] }}
        onChoose={choose}
        onClose={nothing}
      />,
    )
    return choose
  }
  it('has first those where it belongs', async () => {
    const asked = vi.spyOn(api, 'suggested').mockResolvedValue({ labels: ['Science/Space'] })
    open()
    await waitFor(() => expect(names()).toEqual(['Science/Space', 'Cooking', 'Énergie']))
    expect(asked).toHaveBeenCalledWith({ ids: [1] })
    expect(screen.getByLabelText(en.likelyHere)).toBeTruthy()
  })
  it('keeps those with what is written, and the arrows go through them', async () => {
    vi.spyOn(api, 'suggested').mockResolvedValue({ labels: [] })
    const choose = open()
    const field = screen.getByLabelText(en.newLabel)
    fireEvent.change(field, { target: { value: 'ener' } })
    expect(names()).toEqual(['Énergie'])
    field.focus()
    fireEvent.keyDown(field, { key: 'ArrowDown' })
    expect(document.activeElement?.getAttribute('data-name')).toBe('Énergie')
    fireEvent.click(document.activeElement!)
    await waitFor(() => expect(choose).toHaveBeenCalledWith('Énergie', true))
    fireEvent.keyDown(document.activeElement!, { key: 'ArrowUp' })
    expect(document.activeElement).toBe(field)
  })
})
