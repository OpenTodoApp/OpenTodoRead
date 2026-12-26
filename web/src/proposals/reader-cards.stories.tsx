import type { Meta, StoryObj } from '@storybook/react-vite'
import { it as words } from '../i18n/words'
import { ItemRow } from '../reader/ItemRow'
import { ListHeader } from '../reader/ListHeader'
import { Piece } from '../reader/Piece'
import { Pills } from '../reader/Pills'
import { items, NOW, talked } from './api-fixtures'

// Proposal for a list as cards (OpenSpec change reader-cards): the same list of a source as rows today and as the
// cards of Today and Explore, with the view toggle at the top of the list. Chosen on 2026-12-26: built in
// web/src/Reader.tsx. Shots: `make proposal-shots NAME=reader-cards`.
const meta: Meta = { title: 'Proposals/reader-cards', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => {}
const shown = items.filter((i) => !i.read)

function List({ cards = false }: { cards?: boolean }) {
  return (
    <section className="mx-auto flex w-full max-w-[62rem] flex-col lg:h-dvh">
      <ListHeader
        help="deciding"
        words={words}
        title="Il Post"
        count={shown.length}
        typed=""
        canAsk
        asking={false}
        onTyped={nothing}
        onAsk={nothing}
        onMenu={nothing}
        onMarkAll={nothing}
        order={{ oldest: false, onTurn: nothing }}
        cards={{ on: cards, run: nothing }}
      >
        <Pills place={{ show: 'unread' }} talked={talked} words={words} onPlace={nothing} />
      </ListHeader>
      <ul
        className={
          cards
            ? 'grid flex-1 content-start gap-x-12 gap-y-8 overflow-y-auto px-4 pb-6 pt-2 lg:grid-cols-2 lg:px-8'
            : 'phone-group flex-1 overflow-y-auto lg:px-1 lg:pb-4 max-lg:mb-4 max-lg:flex-none'
        }
      >
        {shown.map((it) =>
          cards ? (
            <Piece key={it.id} item={it} words={words} lang="it" onOpen={nothing} />
          ) : (
            <ItemRow key={it.id} item={it} words={words} lang="it" now={NOW} onOpen={nothing} onCorrect={nothing} />
          ),
        )}
      </ul>
    </section>
  )
}

/** Today's rows, with the new toggle in the header. */
export const Rows: StoryObj = { render: () => <List /> }

/** The same list as cards, with the toggle on. */
export const Cards: StoryObj = { render: () => <List cards /> }
