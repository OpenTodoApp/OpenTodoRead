import type { Decorator, Preview } from '@storybook/react-vite'
import '../src/index.css'

// Light, dark, or both side by side: data-theme on the story's frame, as the tokens allow on any subtree.
const withTheme: Decorator = (Story, ctx) => {
  const theme = (ctx.globals.theme as string) ?? 'light'
  const full = ctx.parameters.layout === 'fullscreen'
  const frame = (t: 'light' | 'dark') => (
    <div data-theme={t} className={`bg-canvas text-default ${full ? 'min-h-dvh' : 'p-4'}`}>
      <Story />
    </div>
  )
  if (theme === 'side-by-side')
    return (
      <div style={{ display: 'flex', gap: 16, flexWrap: 'wrap', alignItems: 'flex-start' }}>
        {frame('light')}
        {frame('dark')}
      </div>
    )
  document.documentElement.setAttribute('data-theme', theme)
  return frame(theme as 'light' | 'dark')
}

const preview: Preview = {
  decorators: [withTheme],
  globalTypes: {
    theme: {
      description: 'Theme',
      toolbar: { icon: 'mirror', items: ['light', 'dark', 'side-by-side'], dynamicTitle: true },
    },
  },
  initialGlobals: { theme: 'light' },
  parameters: { a11y: { test: 'error' } },
}

export default preview
