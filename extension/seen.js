/** The page as the person sees it, and the words they selected. It runs in the page, on its own: nothing outside the
 * function exists there. What cannot be read later goes first, so that a heavy page stays under the server's limit. */
export function seen() {
  const copy = document.documentElement.cloneNode(true)
  const shown = document.documentElement.querySelectorAll('img')
  copy.querySelectorAll('img').forEach((img, i) => {
    const src = shown[i]?.currentSrc
    if (src && !src.startsWith('data:')) img.setAttribute('src', src) // the one the browser chose, once it loaded
    img.removeAttribute('srcset')
  })
  copy.querySelectorAll('script:not([type="application/ld+json"]), style, link[rel~="stylesheet"], noscript, svg, template, iframe[src^="about:"]').forEach((e) => e.remove())
  const link = document.querySelector('link[rel="canonical"]')?.href
  // The address a site gives for the page, unless it is no address, another site's or only its front page.
  const canonical = URL.canParse(link) && new URL(link)
  const same = canonical && canonical.host === location.host && canonical.pathname !== '/'
  return {
    url: same ? canonical.href : location.href,
    title: (document.querySelector('meta[property="og:title"]')?.content || document.title).trim(),
    html: '<!doctype html>' + copy.outerHTML,
    selected: String(getSelection()).trim(),
  }
}
