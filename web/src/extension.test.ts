import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { afterEach, describe, expect, it, vi } from 'vitest'
// The browser extension has no build and no dependencies of its own: it is tested here.
// @ts-expect-error plain JavaScript
import { originOf, Read } from '../../extension/read.js'
// @ts-expect-error plain JavaScript
import { seen } from '../../extension/seen.js'

const file = (name: string) => readFileSync(join(__dirname, '../../extension', name), 'utf8')

afterEach(() => vi.unstubAllGlobals())

describe('the browser extension', () => {
  it('has every word in both languages', () => {
    const [en, it] = ['en', 'it'].map((l) => Object.keys(JSON.parse(file(`_locales/${l}/messages.json`))))
    expect(it).toEqual(en)
    const used = [
      ...file('popup.html').matchAll(/data-text="(\w+)"/g),
      ...file('manifest.json').matchAll(/__MSG_(\w+)__/g),
      ...file('read.js').matchAll(/new Error\('(\w+)'\)/g),
      ...file('popup.js').matchAll(/(?:say|new Error)\('(\w+)'\)/g),
    ].map((m) => m[1])
    expect(used.length).toBeGreaterThan(10)
    expect(used.filter((k) => !en.includes(k))).toEqual([])
  })

  it('asks for nothing but the page in front of the person and the server they name', () => {
    const m = JSON.parse(file('manifest.json'))
    expect(m.permissions).toEqual(['activeTab', 'scripting', 'storage'])
    expect(m.host_permissions).toBeUndefined()
    expect(m.content_scripts).toBeUndefined()
  })

  it('reads the address of a server as people write it', () => {
    expect(originOf(' read.example.org/ ')).toBe('https://read.example.org')
    expect(originOf('http://192.168.1.4:8080/settings')).toBe('http://192.168.1.4:8080')
    expect(originOf('not an address')).toBe('')
  })

  it('takes the page as it is seen, without what cannot be read', () => {
    document.head.innerHTML = '<title>Tides</title><style>p{}</style>'
    document.body.innerHTML =
      '<p>By four the boats are back.</p><script>1</script><img src="/a.jpg" srcset="/b.jpg 2x">'
    const page = seen()
    expect(page).toMatchObject({ url: location.href, title: 'Tides' })
    expect(page.html).toContain('the boats are back')
    expect(page.html).not.toMatch(/<script|<style|srcset/)
    expect(document.querySelector('script')).toBeTruthy() // the page itself is left alone
  })

  it('sends the token to that server alone, without cookies', async () => {
    const asked = vi.fn(async (..._: [string, RequestInit]) => new Response('{"item":{"id":4}}'))
    vi.stubGlobal('fetch', asked)
    const read = new Read('https://read.example.org', 'otr_x')
    expect(await read.later({ url: 'https://a.example/', title: 'A', html: '<p>', selected: 'x' })).toEqual({ id: 4 })
    const [url, init] = asked.mock.calls[0]
    expect(url).toBe('https://read.example.org/api/v1/saved')
    expect(init).toMatchObject({ credentials: 'omit', headers: { Authorization: 'Bearer otr_x' } })
    expect(init.body).toBe('{"url":"https://a.example/","title":"A","html":"<p>"}')
    asked.mockResolvedValue(new Response('', { status: 401 }))
    await expect(read.check()).rejects.toThrow('refused')
  })
})
