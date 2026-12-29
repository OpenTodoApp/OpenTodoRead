/** Who pays for a newsletter often comes before its first words. */
const paid =
  /^(?:.{0,60}?[^\p{L}])?(sponsored by|brought to you by|supported by our sponsor|sponsorizzat[aoie] da|offert[aoie] da|при поддержке|за підтримки)(?!\p{L})/iu

/** The first words of an article, to choose it by: none when they are a sponsor's. */
export function lead(html: string | undefined): string {
  const text = plain(html)
  return paid.test(text) ? '' : text
}

/** The words of a feed's summary, without the markup and entities some feeds leave in it. The parsed document is inert:
 * nothing in it runs or loads. */
export function plain(html: string | undefined): string {
  if (!html) return ''
  const text = /[<&]/.test(html) ? (new DOMParser().parseFromString(html, 'text/html').body.textContent ?? '') : html
  return text.replace(/\s+/g, ' ').trim()
}
