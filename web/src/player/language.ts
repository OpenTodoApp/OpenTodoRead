// Which language a text is in, so the right voice says it: feeds rarely tell. By its letters, or by its small words.

const letters: [string, RegExp][] = [
  ['ja', /[\u3040-\u30ff]/g],
  ['ko', /[\uac00-\ud7af]/g],
  ['zh', /[\u4e00-\u9fff]/g],
  ['uk', /[іїєґ]/gi],
  ['ru', /[\u0400-\u04ff]/g],
  ['el', /[\u0370-\u03ff]/g],
  ['he', /[\u0590-\u05ff]/g],
  ['ar', /[\u0600-\u06ff]/g],
  ['hi', /[\u0900-\u097f]/g],
  ['th', /[\u0e00-\u0e7f]/g],
]

const small: Record<string, string> = {
  en: 'the and of to is that for with was this are have not from they which you',
  it: 'il di che la per un una non sono della con gli nel è anche più come si le',
  es: 'el de que la los del las por una con para no es su al como más se y en',
  fr: 'le de la les des et est une du que dans pour qui pas sur au avec il sont ce',
  de: 'der die und das den von ist nicht mit ein eine auf für dem sich des im zu auch',
  pt: 'o de que não uma os para com do da em um no na mais por as dos ao é',
  nl: 'de het een van en dat niet zijn op met voor aan ook er maar naar wordt bij',
  sv: 'och att det som en är av för inte den med på ett till har om jag var',
  da: 'og at det som en er af for ikke den med på et til har de jeg blev',
  nb: 'og at det som en er av for ikke den med på et til har de jeg ble',
  fi: 'ja on ei että se oli hän mutta ovat kun niin myös joka sen kuin tai',
  pl: 'i w nie na się że do jest z to o jak ale po od przez za dla są',
  cs: 'a se v na je že to s z o do ale jako by pro jsou není který i',
  tr: 've bir bu için ile da de çok daha olarak gibi ne ama olan var en',
}
const lists = Object.entries(small).map(([lang, words]) => [lang, new Set(words.split(' '))] as const)

/** The language of a text, as en; the page's own when nothing says. */
export function languageOf(text: string): string {
  const written = text.match(/\p{L}/gu)?.length ?? 0
  for (const [lang, of] of letters) {
    // A few letters tell Ukrainian from Russian, and Japanese from Chinese; a quoted name tells nothing.
    const few = lang === 'uk' ? 0.02 : lang === 'ja' ? 0.1 : 0.3
    if (written && (text.match(of)?.length ?? 0) / written > few) return lang
  }
  const words = text.toLowerCase().match(/\p{L}+/gu) ?? []
  let best = document.documentElement.lang.split('-')[0] || 'en'
  let most = 0
  for (const [lang, list] of lists) {
    const n = words.filter((w) => list.has(w)).length / list.size ** 0.5
    if (n > most) [best, most] = [lang, n]
  }
  return best
}
