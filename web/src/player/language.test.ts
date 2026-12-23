import { expect, it } from 'vitest'
import { languageOf } from './language'

it.each([
  ['en', 'The city council has decided that the bridge is not safe, and it was closed for the winter.'],
  ['it', 'Il consiglio ha deciso che il ponte non è sicuro, e per una volta sono tutti della stessa idea.'],
  ['es', 'El ayuntamiento ha decidido que el puente no es seguro y lo cerraron por el invierno con una valla.'],
  ['fr', 'Le conseil a décidé que le pont n’est pas sûr et il est fermé pour les mois de l’hiver.'],
  ['de', 'Der Rat hat entschieden, dass die Brücke nicht sicher ist, und sie wurde für den Winter geschlossen.'],
  ['pt', 'A câmara decidiu que a ponte não é segura e uma vez mais os carros não passam por ela.'],
  ['nl', 'De gemeente heeft besloten dat de brug niet veilig is en het verkeer wordt door een tunnel geleid.'],
  ['ru', 'Городской совет решил, что мост небезопасен.'],
  ['uk', 'Міська рада вирішила, що міст небезпечний і його закрили.'],
  ['ja', '市議会は橋が安全ではないと判断し、冬の間閉鎖した。'],
  ['zh', '市议会认为这座桥不安全,冬季关闭。'],
])('knows %s', (lang, text) => expect(languageOf(text)).toBe(lang))

it('is not taken in by a quoted name, and falls back to the page', () => {
  expect(languageOf('The word 東京 is the name of the city that was called Edo.')).toBe('en')
  document.documentElement.lang = 'it'
  expect(languageOf('42')).toBe('it')
  document.documentElement.lang = ''
})
