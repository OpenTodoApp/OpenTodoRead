/** Whether an address is the page of a YouTube video. */
export function isVideo(address) {
  try {
    const u = new URL(address)
    return /^(www\.|m\.)?youtube\.com$/.test(u.hostname) && u.pathname === '/watch'
  } catch {
    return false
  }
}

/** The page of a video as `seen` gives any other: its title, channel and description, and what is said in it, from the
 * transcript YouTube shows whoever is on the page. YouTube gives it to nobody else, so the person's own server cannot ask.
 * When its panel is closed it is opened and closed again. Only what is on the page is read, and never what the head says:
 * YouTube leaves there the video before, when one goes from one to the next. It runs in the page, on its own. */
export async function video() {
  const line = (e) => (e?.textContent ?? '').replace(/\s+/g, ' ').trim()
  const safe = (s) => s.replace(/[&<>"]/g, (c) => `&#${c.charCodeAt(0)};`)
  // The shape of today, and the one before it, which some people still have.
  const segments = () => [...document.querySelectorAll('transcript-segment-view-model, ytd-transcript-segment-renderer')]
  const press = (...where) => {
    const button = where.map((w) => document.querySelector(w)).find(Boolean)
    button?.click()
    return !!button
  }

  const about = document.querySelector('ytd-watch-metadata')
  const title = line(about?.querySelector('h1')) || document.title.replace(/ - YouTube$/, '').trim()
  const channel = line(about?.querySelector('ytd-channel-name a'))
  // It may be there twice, whole and cut.
  const description = [...(about?.querySelectorAll('#description-inline-expander yt-attributed-string') ?? [])]
    .map((e) => e.textContent.trim())
    .reduce((a, b) => (b.length > a.length ? b : a), '')
  const selected = String(getSelection()).trim()

  let found = segments()
  if (!found.length && press('ytd-video-description-transcript-section-renderer button')) {
    for (let i = 0; i < 40 && !found.length; i++) {
      await new Promise((r) => setTimeout(r, 150))
      found = segments()
    }
    // It comes piece by piece: it is whole once it stops growing.
    for (let before = 0; found.length > before;) {
      before = found.length
      await new Promise((r) => setTimeout(r, 150))
      found = segments()
    }
    const panel = found[0]?.closest('ytd-engagement-panel-section-list-renderer')
    panel?.querySelector('#visibility-button button')?.click()
  }
  const said = found
    .map((s) => ({
      startTime: line(s.querySelector('.ytwTranscriptSegmentViewModelTimestamp, .segment-timestamp'))
        .split(':')
        .reduce((all, n) => all * 60 + (Number(n) || 0), 0),
      body: line(s.querySelector('span[role="text"], .segment-text')),
    }))
    .filter((s) => s.body)

  const paragraphs = description.split(/\n+/).filter((p) => p.trim())
  return {
    url: location.href,
    title,
    html:
      `<title>${safe(title)}</title><meta name="author" content="${safe(channel)}">` +
      paragraphs.map((p) => `<p>${safe(p)}</p>`).join(''),
    transcript: said.length ? JSON.stringify({ segments: said }) : '',
    selected,
  }
}
