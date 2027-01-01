import { useCallback, useEffect, useRef, useState } from 'react'
import { api, Refusal, type Item, type Kept, type Mark, type OTDItem, type Translation } from '../api'
import type { Words } from '../i18n/words'
import type { PageWork } from './WholeText'
import type { SummaryWriting } from './Summary'
import {
  summaryLanguage,
  translateInto,
  translationLanguage,
  type SummaryChoice,
  type TranslationChoice,
} from './languages'
import { placeOf } from '../offline/reads'
import { articleOpened, closeArticle, useArticleBack } from './route'

/** Something that belongs to one article, so that it is never shown beside another. */
type Of<T> = { id: number; value: T }

const at = <T>(o: Of<T> | null, id: number | undefined): T | undefined => (o && o.id === id ? o.value : undefined)

/** The open article and what comes with it: its full text, its highlights when kept, its summary, the articles close
 * to it, what was kept close to it, and whether it is in the person's OpenTodo. */
export function useArticle(words: Words, lang: string) {
  const [open, setOpen] = useState<Item | null>(null)
  const [otd, setOtd] = useState<Of<OTDItem> | null>(null)
  const [known, setKnown] = useState<Of<Kept[]> | null>(null)
  const [marks, setMarks] = useState<Of<Mark[]> | null>(null)
  const [summary, setSummary] = useState<Of<{ text: string; language: SummaryChoice }> | null>(null)
  const [translation, setTranslation] = useState<Of<Translation | null> | null>(null)
  const translating = useRef(0)
  const [into, setInto] = useState(translationLanguage.get)
  const [seen, setSeen] = useState<Of<string | undefined> | null>(null)
  const [similar, setSimilar] = useState<Of<Item[]> | null>(null)
  /** The language of the summary being made. */
  const [summing, setSumming] = useState<SummaryChoice>()
  const [page, setPage] = useState<Of<PageWork> | null>(null)
  const [problem, setProblem] = useState('')
  const id = open?.id

  const close = useCallback(() => setOpen(null), [])
  useArticleBack(close, (step) => {
    if (step === id) return
    api.item(step).then(
      // Unless they went on meanwhile.
      (r) => history.state?.article === step && show(r.item),
      () => setProblem(words.offline),
    )
  })

  useEffect(() => {
    if (!id) return
    api.similar(id).then(
      (r) => setSimilar({ id, value: r.items }),
      () => {},
    )
  }, [id])

  async function loadMarks(itemId: number, keptId: number) {
    const { kept } = await api.kept(keptId)
    setMarks({ id: itemId, value: kept.marks })
  }

  // The next article, read ahead of its turn so that going on to it waits for nothing.
  const ahead = useRef<Item>(undefined)
  function comeNext(item: Item) {
    if (ahead.current?.id === item.id || !navigator.onLine) return
    api.itemAhead(item.id).then(
      (r) => (ahead.current = r.item),
      () => {},
    )
  }

  /** Opens an article at once, as the list knows it, and makes a step in the history. */
  function show(item: Item) {
    const had = ahead.current?.id === item.id ? ahead.current : undefined
    // One left halfway goes back to its place once its text comes, from the top of the page.
    setOpen(had && placeOf(had) <= 0 ? { ...had, ...item, content: had.content } : item)
    setSeen({ id: item.id, value: item.state === 'new' ? undefined : item.touched })
    articleOpened(item.id)
    api.otdItem(item.id).then(
      (view) => setOtd({ id: item.id, value: view }),
      () => setOtd(null),
    )
    api.known(item.id).then(
      (r) => setKnown({ id: item.id, value: r.known }),
      () => setKnown(null),
    )
  }

  /** Reads the article whole, read now, with its highlights when kept. */
  async function fill(itemId: number) {
    const full = (await api.item(itemId)).item
    await put(full)
    // Without a network the feed's text is all there is.
    if (full.page === 'wanted' && navigator.onLine) void takePage(itemId)
  }

  async function put(full: Item) {
    setOpen((o) => (o && o.id === full.id ? { ...full, ...(o.read && { read: true, state: o.state }) } : o))
    if (full.kept) await loadMarks(full.id, full.kept)
  }

  /** Reads the whole text of an article from its page. What the feed gave stays on screen meanwhile, and when it fails. */
  async function takePage(itemId: number) {
    setPage({ id: itemId, value: 'reading' })
    try {
      const { item } = await api.itemPage(itemId)
      setPage((p) => (p?.id === itemId ? null : p))
      await put(item)
      api.itemAhead(itemId).catch(() => {}) // the copy kept to read offline is the whole one
    } catch (err) {
      const why = err instanceof Refusal && err.code === 'page_says_no_more' ? 'no-more' : 'failed'
      setPage((p) => (p?.id === itemId ? { id: itemId, value: why } : p))
    }
  }

  /** Goes back to the text the feed gave. */
  async function leavePage(itemId: number) {
    try {
      await put((await api.itemFeed(itemId)).item)
    } catch {
      setProblem(words.offline)
    }
  }

  // Back from the article's own page, where the browser extension may have given Read the whole text (OpenSpec: saving,
  // "Whole as the person opens it").
  const shownLength = useRef(0)
  useEffect(() => {
    shownLength.current = open?.content?.length ?? 0
  }, [open?.content])
  useEffect(() => {
    if (!id) return
    const back = () => {
      if (document.visibilityState !== 'visible') return
      api.item(id).then(
        ({ item }) => {
          if (item.page !== 'read' || (item.content?.length ?? 0) <= shownLength.current) return
          setPage((p) => (p?.id === id ? null : p))
          void put(item).catch(() => {}) // its highlights, the next time
        },
        () => {}, // what is on screen stays
      )
    }
    document.addEventListener('visibilitychange', back)
    return () => document.removeEventListener('visibilitychange', back)
  }, [id])

  function summarise() {
    if (open && summary?.id === open.id) setSummary(null)
    else void writeSummary(summaryLanguage.get())
  }

  /** The summary in a language, or once more in the same. The one on screen stays until it comes, and when it fails. */
  async function writeSummary(language: SummaryChoice, again = false) {
    if (!open || summing) return
    const itemId = open.id
    setSumming(language)
    setProblem('')
    try {
      const named = language === 'interface' ? undefined : language
      const { summary: text } = await api.summary(itemId, lang, named, again)
      setSummary({ id: itemId, value: { text, language } })
    } catch (err) {
      setProblem(err instanceof Refusal && err.message ? err.message : words.offline)
    } finally {
      setSumming(undefined)
    }
  }

  /** Shows the open article in another language, or the original again. */
  function translate() {
    if (translation?.id !== open?.id) return void translateTo(into)
    translating.current++
    setTranslation(null)
  }

  /** Shows the open article in a language, as far as the AI is, until it is whole, and remembers the language. */
  async function translateTo(choice: TranslationChoice) {
    if (!open) return
    const itemId = open.id
    const turn = ++translating.current // another press, or another article, stops it
    translationLanguage.set(choice)
    setInto(choice)
    setTranslation({ id: itemId, value: null })
    setProblem('')
    try {
      for (let whole = false; !whole;) {
        const t = (await api.translation(itemId, translateInto(lang, choice))).translation
        if (translating.current !== turn) return
        setTranslation({ id: itemId, value: t })
        whole = t.translated >= t.total
      }
    } catch (err) {
      if (translating.current !== turn) return
      setTranslation(null) // what is translated is kept: another press goes on from there
      const code = err instanceof Refusal ? err.code : ''
      setProblem(code === 'too_long' ? words.translateLong : (err instanceof Refusal && err.message) || words.offline)
    }
  }

  /** Highlights words of the open article, keeping it first. */
  async function mark(keep: (item: Item) => Promise<number>, quote: string, offset: number, note: string) {
    if (!open) return
    try {
      const keptId = await keep(open)
      await api.mark(keptId, { quote, at: offset, note })
      await loadMarks(open.id, keptId)
    } catch (e) {
      setProblem(e instanceof Refusal && e.message ? e.message : words.offline)
    }
  }

  /** Changes or removes a highlight of the open article, then reads them again. */
  async function changeMarks(work: () => Promise<unknown>) {
    if (!open?.kept) return
    try {
      await work()
      await loadMarks(open.id, open.kept)
    } catch {
      setProblem(words.offline)
    }
  }

  function sendToOpenTodo() {
    if (!open) return
    const itemId = open.id
    api.otdSend(itemId).then(
      (view) => setOtd({ id: itemId, value: view }),
      (e) => setProblem(e instanceof Error && e.message ? e.message : words.offline),
    )
  }

  const shown = at(summary, id)
  const summaryWriting: SummaryWriting = {
    language: summing ?? shown?.language ?? 'interface',
    busy: !!summing,
    onLanguage: (language) => void writeSummary(language),
    onRegenerate: () => void writeSummary(shown?.language ?? 'interface', true),
  }

  return {
    comeNext,
    open,
    setOpen,
    show,
    fill,
    close: () => closeArticle(close),
    otd: at(otd, id),
    known: at(known, id) ?? [],
    seen: at(seen, id),
    marks: at(marks, id) ?? [],
    summary: shown?.text,
    summaryWriting,
    similar: at(similar, id) ?? [],
    changeSimilar: (change: (list: Item[]) => Item[]) => setSimilar((s) => s && { ...s, value: change(s.value) }),
    summing: !!summing,
    translation: at(translation, id),
    translate,
    into,
    translateTo,
    page: at(page, id),
    takePage,
    leavePage,
    problem,
    setProblem,
    summarise,
    mark,
    changeMarks,
    sendToOpenTodo,
  }
}
