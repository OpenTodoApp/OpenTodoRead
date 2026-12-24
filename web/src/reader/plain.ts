/** The words of a feed's summary, without the markup and entities some feeds leave in it. The parsed document is inert:
 * nothing in it runs or loads. */
export function plain(html: string | undefined): string {
  if (!html) return ''
  const text = /[<&]/.test(html) ? (new DOMParser().parseFromString(html, 'text/html').body.textContent ?? '') : html
  return text.replace(/\s+/g, ' ').trim()
}
