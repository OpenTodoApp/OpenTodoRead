import { useState, type RefObject } from 'react'
import { isSubject } from '../discover/useDiscover'
import type { Words } from '../i18n/words'
import { Button, Icon, type IconName } from '../ui'

/** What a person who follows nothing sees in place of the list and the article: one address to write, and the two
 * ways to bring what they already read elsewhere. */
export function FirstSource({
  words,
  inputRef,
  onLook,
  onSubject,
  onImport,
  onMail,
  onMenu,
}: {
  words: Words
  inputRef?: RefObject<HTMLInputElement | null>
  /** Shows the source at an address before it is followed. */
  onLook: (address: string) => void
  /** Searches the web for sites about a subject; absent on the demo. */
  onSubject?: (about: string) => void
  /** Where an OPML file is brought in. */
  onImport: () => void
  onMail: () => void
  onMenu: () => void
}) {
  const [address, setAddress] = useState('')
  const subject = !!onSubject && isSubject(address)
  const ways: [IconName, string, string, () => void][] = [
    ['list', words.firstImport, words.firstImportHow, onImport],
    ['mail', words.firstMail, words.firstMailHow, onMail],
  ]
  return (
    <section aria-labelledby="first-source" className="flex w-full min-w-0 flex-1 flex-col lg:overflow-y-auto">
      <div className="px-4 pt-[max(1rem,env(safe-area-inset-top))] lg:hidden">
        <Button
          variant="ghost"
          size="sm"
          className="ui-btn--icon -ml-2"
          aria-label={words.menu}
          aria-haspopup="dialog"
          onClick={onMenu}
        >
          <Icon name="menu" />
        </Button>
      </div>
      <div className="mx-auto flex w-full max-w-[40rem] flex-col gap-8 px-4 pt-[14vh] pb-8 lg:px-8">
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
        <ul className="-mx-3 flex flex-col">
          {ways.map(([icon, label, how, go]) => (
            <li key={icon}>
              <button
                type="button"
                onClick={go}
                className="flex min-h-12 w-full cursor-pointer items-center gap-3 rounded-control px-3 text-left text-body text-default hover:bg-hover"
              >
                <Icon name={icon} className="shrink-0 text-muted" />
                <span className="min-w-0 flex-1">{label}</span>
                <span className="shrink-0 text-meta text-muted">{how}</span>
                <Icon name="chevron-right" className="shrink-0 text-muted" />
              </button>
            </li>
          ))}
        </ul>
      </div>
    </section>
  )
}
