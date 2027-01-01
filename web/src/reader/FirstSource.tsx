import { MenuButton } from './MenuButton'
import { useState, type RefObject } from 'react'
import type { Starter } from '../api'
import { isSubject } from '../discover/useDiscover'
import type { Words } from '../i18n/words'
import { Dropped, FileInput } from '../sources/FromFile'
import { inHand } from '../sources/inHand'
import { Starters } from '../sources/Starters'
import { Button, Icon, type IconName } from '../ui'

/** What a person who follows nothing sees in place of the list and the article: one address to write, and the two
 * ways to bring what they already read elsewhere. */
export function FirstSource({
  words,
  inputRef,
  onLook,
  onSubject,
  onStart,
  subjects,
  onMail,
  onMenu,
}: {
  words: Words
  inputRef?: RefObject<HTMLInputElement | null>
  /** Shows what is at an address, or at each of a text, before it is followed. */
  onLook: (address: string) => void
  /** Searches the web for sites about a subject; absent on the demo. */
  onSubject?: (about: string) => void
  /** Shows the sources of a selection to start from. */
  onStart: (s: Starter) => void
  /** The selections, as already known (the workbench). */
  subjects?: Starter[]
  onMail: () => void
  onMenu: () => void
}) {
  const [address, setAddress] = useState('')
  const subject = !!onSubject && isSubject(address)
  const row =
    'flex min-h-12 w-full cursor-pointer items-center gap-3 rounded-control px-3 text-left text-body text-default hover:bg-hover'
  const way = (icon: IconName, label: string, how: string) => (
    <>
      <Icon name={icon} className="shrink-0 text-muted" />
      <span className="min-w-0 flex-1">{label}</span>
      <span className="shrink-0 text-meta text-muted">{how}</span>
      <Icon name="chevron-right" className="shrink-0 text-muted" />
    </>
  )
  return (
    <section aria-labelledby="first-source" className="flex w-full min-w-0 flex-1 flex-col lg:overflow-y-auto">
      <div className="flex justify-end px-5 pt-[calc(1.5rem+env(safe-area-inset-top))] lg:hidden">
        <MenuButton words={words} onMenu={onMenu} />
      </div>
      <Dropped className="mx-auto flex w-full max-w-[40rem] flex-col gap-8 px-4 pt-[14vh] pb-8 lg:px-8" onText={onLook}>
        <h1 id="first-source" className="font-serif text-[2rem] leading-tight text-strong">
          {words.firstSource}
        </h1>
        <form
          className="flex items-center gap-2 border-b border-strong pb-2 focus-within:border-focus"
          onSubmit={(e) => {
            e.preventDefault()
            const written = address.trim()
            if (!written) return
            if (subject) onSubject?.(written)
            else onLook(written)
          }}
        >
          <input
            ref={inputRef}
            aria-label={onSubject ? words.find.first : words.address}
            placeholder={onSubject ? words.find.first : words.firstAddress}
            value={address}
            onChange={(e) => setAddress(e.target.value)}
            onPaste={(e) => {
              const text = e.clipboardData.getData('text')
              const has = inHand(text)
              if (!has.many && (!has.one || address.trim())) return
              e.preventDefault()
              onLook(text)
            }}
            inputMode={onSubject ? undefined : 'url'}
            autoCapitalize="none"
            autoCorrect="off"
            spellCheck={false}
            className="min-h-11 min-w-0 flex-1 bg-transparent text-h2 font-normal text-strong outline-none placeholder:text-muted"
          />
          <Button variant="primary" type="submit" className="max-lg:min-h-11">
            {subject ? words.find.search : words.look}
          </Button>
        </form>
        <Starters words={words} seen={subjects} onPick={onStart} />
        <ul className="-mx-3 flex flex-col">
          <li>
            <label className={`${row} focus-within:outline-2 focus-within:outline-focus`}>
              {way('list', words.firstImport, words.firstImportHow)}
              <FileInput onText={onLook} />
            </label>
          </li>
          <li>
            <button type="button" onClick={onMail} className={row}>
              {way('mail', words.firstMail, words.firstMailHow)}
            </button>
          </li>
        </ul>
      </Dropped>
    </section>
  )
}
