import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { en } from '../i18n/words'
import { Prose } from '../memory/Prose'
import { PictureViewer } from './PictureViewer'
import { held, pictureOf, thrown, WHOLE, zoomed } from './pictures'

afterEach(cleanup)

const all = [
  { src: '/1.jpg', alt: 'One', caption: 'The first', link: 'https://a.example/1' },
  { src: '/2.jpg', alt: 'Two', caption: '' },
]

describe('looking at pictures', () => {
  it('goes through them, each with its words, and says the last when it closes', () => {
    const onClose = vi.fn()
    render(<PictureViewer words={en} pictures={all} start={0} onClose={onClose} />)
    expect(screen.getByText('The first')).toBeTruthy()
    expect(screen.getByRole('link', { name: en.pictures.link }).getAttribute('href')).toBe('https://a.example/1')
    const box = screen.getByRole('dialog')
    fireEvent.keyDown(box, { key: 'ArrowRight' })
    expect(screen.getByRole('img').getAttribute('src')).toBe('/2.jpg')
    expect(screen.queryByRole('link')).toBeNull()
    fireEvent.keyDown(box, { key: 'ArrowRight' }) // there is no third
    expect(screen.getByText(en.pictures.at(2, 2))).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.close }))
    expect(onClose).toHaveBeenCalledWith(1)
  })

  it('keeps the point under the finger, and the picture in the window', () => {
    const v = zoomed(WHOLE, 2, { x: 100, y: 50 })
    expect(v).toEqual({ zoom: 2, x: -100, y: -50 })
    expect(held(v, { w: 400, h: 100 }, { w: 400, h: 400 })).toEqual({ zoom: 2, x: -100, y: 0 })
    expect(zoomed(v, 0.5, { x: 0, y: 0 }).zoom).toBe(1)
  })

  it('tells a throw from a slip', () => {
    expect(thrown(-60, 5, 120)).toBe('next')
    expect(thrown(200, 5, 900)).toBe('previous')
    expect(thrown(3, 150, 900)).toBe('close')
    expect(thrown(-60, 5, 900)).toBeUndefined()
  })

  it('opens from the text, also with the keyboard; a small sign stays a link', () => {
    const html =
      '<p><a href="https://a.example/flag"><img src="/f.png" width="20" height="12" alt="Flag"></a></p>' +
      '<figure><img src="/a.jpg" width="600" height="400" alt="A bay" data-large="/big.jpg"><figcaption>The <b>bay</b></figcaption></figure>'
    const { container } = render(<Prose words={en} html={html} cite="" />)
    expect(fireEvent.click(screen.getByAltText('Flag'))).toBe(true)
    expect(screen.queryByRole('dialog')).toBeNull()
    const bay = screen.getByRole('button', { name: `${en.pictures.look}: A bay` })
    fireEvent.keyDown(bay, { key: 'Enter' })
    expect(screen.getByRole('dialog', { name: en.pictures.one }).textContent).toContain('The bay')
    fireEvent.click(screen.getByRole('button', { name: en.close }))
    expect(document.activeElement).toBe(container.querySelector('figure img'))
    expect(pictureOf(bay as HTMLImageElement).large).toBe('/big.jpg')
  })

  it('says quietly that one did not come', () => {
    render(<Prose words={en} html='<p><img src="/a.jpg" alt="A bay"></p>' cite="" />)
    const img = screen.getByAltText('A bay')
    fireEvent.error(img)
    expect(img.className).toBe('broken')
    fireEvent.click(img)
    expect(screen.queryByRole('dialog')).toBeNull()
  })
})
