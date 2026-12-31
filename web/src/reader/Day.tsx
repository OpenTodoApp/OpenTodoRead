import type { Item, Today } from '../api'
import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'
import { reasonsOf } from './reasons'

/** Why each of the five is there, in its own words, and from how many they come. It is told to who asks (WhyThese),
 * not on the page; what waits beyond the five is not its business. */
export function Day({
  words,
  lang,
  today,
  onOpen,
  onAgain,
  onHow,
}: {
  words: Words
  lang: string
  today: Today
  onOpen: (item: Item) => void
  onAgain: () => void
  onHow: () => void
}) {
  return (
    <>
      <ul className="-mx-3 flex flex-col gap-1">
        {today.picks.map((it) => {
          const why = reasonsOf(it, words, lang)[0]
          return (
            <li key={it.id}>
              <button
                type="button"
                onClick={() => onOpen(it)}
                className="flex w-full cursor-pointer flex-col gap-1 rounded-card px-3 py-2.5 text-left hover:bg-hover"
              >
                <span className="font-serif text-[1.125rem] leading-[1.3] text-strong">{it.title}</span>
                {why && (
                  <span className="flex items-start gap-2 text-body text-muted">
                    <Icon name={why.icon} size="sm" className="mt-0.5 shrink-0" />
                    {why.text}
                  </span>
                )}
              </button>
            </li>
          )
        })}
      </ul>
      <div className="flex flex-col gap-2 border-t border-soft pt-4">
        <p className="text-body text-muted">
          {today.by === 'ai' && `${words.chosenByAI}. `}
          {today.by === 'agent' && `${words.chosenByAgent}. `}
          {today.fresh.articles > 0
            ? words.arrived(today.fresh.articles, today.fresh.sources, today.away?.days)
            : words.nothingArrived}
          {today.note && ` ${today.note}`}
        </p>
        <div className="-ms-3 flex flex-wrap gap-1">
          <Button variant="ghost" className="max-lg:min-h-11" onClick={onHow}>
            {words.changeWhatCounts}
          </Button>
          <Button variant="ghost" className="max-lg:min-h-11" onClick={onAgain}>
            {words.chooseAgain}
          </Button>
        </div>
      </div>
    </>
  )
}
