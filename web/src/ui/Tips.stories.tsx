import type { Meta, StoryObj } from '@storybook/react-vite'
import { useEffect } from 'react'
import { Button, Icon, Tips } from '.'

const meta: Meta = { title: 'UI/Tips' }
export default meta

/** An icon button reached from the keyboard: its name and its key. Rest the pointer on the others. */
export const OnIcons: StoryObj = {
  render: function Render() {
    useEffect(() => {
      document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', bubbles: true }))
      document.querySelector<HTMLButtonElement>('[aria-label="Search"]')?.focus()
    }, [])
    return (
      <div className="flex gap-2 p-8">
        <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label="Search" aria-keyshortcuts="/">
          <Icon name="search" />
        </Button>
        <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label="Settings">
          <Icon name="settings" />
        </Button>
        <span data-tip="More than the word says">Word</span>
        <Tips />
      </div>
    )
  },
}
