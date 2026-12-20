import type { StorybookConfig } from '@storybook/react-vite'

// The design workbench, as in OpenTodo: primitives, foundations and proposals. Dev-only; nothing here reaches the
// app's build (src/ui/workbench.test.ts). No telemetry.
const config: StorybookConfig = {
  framework: '@storybook/react-vite',
  stories: ['../src/**/*.stories.tsx'],
  addons: ['@storybook/addon-a11y'],
  staticDirs: ['../public'],
  core: { disableTelemetry: true, disableWhatsNewNotifications: true },
}

export default config
