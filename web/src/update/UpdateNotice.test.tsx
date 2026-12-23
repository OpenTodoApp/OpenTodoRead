import { act, cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { en } from '../i18n/words'
import { UpdateNotice } from './UpdateNotice'

const page = (code: string) =>
  `<!doctype html><script type="module" crossorigin src="/assets/index-${code}.js"></script>`
const MINUTE = 60_000

let served: () => Response
const fetched = vi.fn(async (_url: string, _init?: RequestInit) => served())

/** The person comes back to the page after some time. */
async function back(after = 2 * MINUTE) {
  await act(async () => {
    vi.setSystemTime(Date.now() + after)
    document.dispatchEvent(new Event('visibilitychange'))
    await vi.advanceTimersByTimeAsync(0)
  })
}
const notice = () => screen.queryByText(en.newVersion)

beforeEach(() => {
  vi.useFakeTimers()
  vi.stubGlobal('fetch', fetched)
  fetched.mockClear()
  document.head.innerHTML = '<script type="module" src="/assets/index-old.js"></script>'
  served = () => new Response(page('old'))
})
afterEach(() => {
  cleanup()
  vi.useRealTimers()
  vi.unstubAllGlobals()
  document.head.innerHTML = ''
})

describe('A new version is ready', () => {
  it('says so when the person comes back, and says nothing while the server has the same', async () => {
    render(<UpdateNotice words={en} />)
    await back()
    expect(fetched).toHaveBeenCalledWith('/', { cache: 'no-store' })
    expect(notice()).toBeNull()
    served = () => new Response(page('new'))
    await back()
    expect(notice()).toBeTruthy()
    expect(screen.getByRole('button', { name: en.reload })).toBeTruthy()
  })

  it('says so on a page that stays in view', async () => {
    served = () => new Response(page('new'))
    render(<UpdateNotice words={en} />)
    await act(() => vi.advanceTimersByTimeAsync(16 * MINUTE))
    expect(notice()).toBeTruthy()
  })

  it('asks at most once a minute', async () => {
    render(<UpdateNotice words={en} />)
    await back(MINUTE / 2)
    expect(fetched).not.toHaveBeenCalled()
    await back()
    await back(1000)
    expect(fetched).toHaveBeenCalledTimes(1)
  })

  it('asks at once when a part of the app is no longer there', async () => {
    served = () => new Response(page('new'))
    render(<UpdateNotice words={en} />)
    await act(async () => {
      dispatchEvent(new Event('vite:preloadError'))
      await vi.advanceTimersByTimeAsync(0)
    })
    expect(notice()).toBeTruthy()
  })

  it('takes neither an error, nor a page that is not the app, nor no network for a new version', async () => {
    render(<UpdateNotice words={en} />)
    for (const answer of [
      () => new Response(page('new'), { status: 502 }),
      () => new Response('<form>Sign in to the network</form>'),
      () => {
        throw new TypeError('no network')
      },
    ]) {
      served = answer
      await back()
      expect(notice()).toBeNull()
    }
    expect(fetched).toHaveBeenCalledTimes(3)
  })

  it('closed, comes back only with the version after', async () => {
    served = () => new Response(page('new'))
    render(<UpdateNotice words={en} />)
    await back()
    fireEvent.click(screen.getByRole('button', { name: en.close }))
    await back()
    expect(notice()).toBeNull()
    served = () => new Response(page('newer'))
    await back()
    expect(notice()).toBeTruthy()
  })
})
