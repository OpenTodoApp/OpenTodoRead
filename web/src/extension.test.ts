import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { afterEach, describe, expect, it, vi } from 'vitest'
// The browser extension has no build and no dependencies of its own: it is tested here.
// @ts-expect-error plain JavaScript
import { originOf, Read } from '../../extension/read.js'
// @ts-expect-error plain JavaScript
import { seen } from '../../extension/seen.js'
// @ts-expect-error plain JavaScript
import { allowedSites, chooseSite, leaveSite } from '../../extension/sites.js'
// @ts-expect-error plain JavaScript
import { isVideo, video } from '../../extension/video.js'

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

  it.each([
    ['its own address', '/tides', `${location.origin}/tides`],
    ["another site's", 'https://other.example/tides', location.href],
    ['only the front page', '/', location.href],
    ['no address', 'https://', location.href],
  ])('takes a canonical address that is %s', (_, href, url) => {
    document.head.innerHTML = `<title>Tides</title><link rel="canonical" href="${href}">`
    expect(seen().url).toBe(url)
  })

  describe('on the page of a video', () => {
    const segments = {
      'the transcript of today': `<transcript-segment-view-model><div class="ytwTranscriptSegmentViewModelTimestamp">1:02:03</div>
        <div class="ytwTranscriptSegmentViewModelTimestampA11yLabel">1 hour</div><span role="text">By four the
        boats are back</span></transcript-segment-view-model>`,
      'the one before it': `<ytd-transcript-segment-renderer><div class="segment-timestamp"> 1:02:03 </div>
        <yt-formatted-string class="segment-text">By four the boats are back</yt-formatted-string></ytd-transcript-segment-renderer>`,
    }
    const around = `<ytd-watch-metadata><h1>Tides</h1><ytd-channel-name><a>Ada &amp; co</a></ytd-channel-name>
      <div id="description-inline-expander"><yt-attributed-string>A &lt;walk&gt;\nAt the harbour</yt-attributed-string></div></ytd-watch-metadata>`

    it.each(Object.entries(segments))('takes %s, opened for it and closed again', async (_, segment) => {
      document.title = 'Another video - YouTube'
      document.body.innerHTML = `${around}<ytd-video-description-transcript-section-renderer><button></button></ytd-video-description-transcript-section-renderer>`
      const closed = vi.fn()
      document.querySelector('button')!.addEventListener('click', () => {
        document.body.insertAdjacentHTML(
          'beforeend',
          `<ytd-engagement-panel-section-list-renderer><div id="visibility-button"><button></button></div>${segment}</ytd-engagement-panel-section-list-renderer>`,
        )
        document.querySelector('#visibility-button button')!.addEventListener('click', closed)
      })
      const page = await video()
      expect(page).toMatchObject({ url: location.href, title: 'Tides' })
      expect(page.html).toContain('content="Ada &#38; co"')
      expect(page.html).toContain('<p>A &#60;walk&#62;</p><p>At the harbour</p>')
      expect(JSON.parse(page.transcript)).toEqual({
        segments: [{ startTime: 3723, body: 'By four the boats are back' }],
      })
      expect(closed).toHaveBeenCalledOnce()
    })

    it('says so when it has none', async () => {
      document.body.innerHTML = around
      expect((await video()).transcript).toBe('')
    })

    it('knows one by its address', () => {
      expect(isVideo('https://www.youtube.com/watch?v=dQw4w9WgXcQ')).toBe(true)
      expect(isVideo('https://m.youtube.com/watch?v=dQw4w9WgXcQ')).toBe(true)
      expect(isVideo('https://www.youtube.com/@veritasium')).toBe(false)
      expect(isVideo('https://example.org/watch?v=dQw4w9WgXcQ')).toBe(false)
      expect(isVideo(undefined)).toBe(false)
    })
  })

  it('gives whole articles only from the sites chosen, while the browser lets it', async () => {
    let kept: { sites?: string[] } = {}
    const granted = new Set<string>()
    let yes = true
    vi.stubGlobal('chrome', {
      storage: { local: { get: async () => kept, set: async (v: typeof kept) => void (kept = { ...kept, ...v }) } },
      permissions: {
        contains: async ({ origins }: { origins: string[] }) => granted.has(origins[0]),
        request: async ({ origins }: { origins: string[] }) => yes && !!granted.add(origins[0]),
        remove: async ({ origins }: { origins: string[] }) => granted.delete(origins[0]),
      },
    })
    expect(await allowedSites()).toEqual([])
    expect(await chooseSite('https://letters.example')).toBe(true)
    yes = false
    expect(await chooseSite('https://other.example')).toBe(false)
    expect(kept.sites).toEqual(['https://letters.example'])
    expect(await allowedSites()).toEqual(['https://letters.example'])
    granted.clear() // taken back in the browser
    expect(await allowedSites()).toEqual([])
    await leaveSite('https://letters.example')
    expect(kept.sites).toEqual([])
  })

  it('fills an article Read has, and saves nothing else', async () => {
    const asked = vi.fn(async (..._: [string, RequestInit]) => new Response('{"item":{"id":4}}'))
    vi.stubGlobal('fetch', asked)
    const read = new Read('https://read.example.org', 'otr_x')
    const page = { url: 'https://a.example/', title: 'A', html: '<p>', selected: 'x' }
    expect(await read.fill(page)).toBe(true)
    expect(JSON.parse(asked.mock.calls[0][1].body as string)).toEqual({
      url: page.url,
      title: 'A',
      html: '<p>',
      fill: true,
    })
    asked.mockResolvedValue(new Response(null, { status: 204 }))
    expect(await read.fill(page)).toBe(false)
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
