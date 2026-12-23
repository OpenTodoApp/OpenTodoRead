## Why

On both phone apps the room of the status bar (and, on Android, of the navigation bar) has a fixed colour, and its
icons follow the phone's appearance, not Read's. With a theme such as Gruvbox, or Read set to Light on a dark phone, the
time and the battery turn white on a light strip and cannot be read. OpenTodo's apps colour that room with the theme.

## What Changes

- The page tells the app the colour of its canvas whenever the theme changes (`bars` in the bridge, version 1), from
  `public/appearance.js`, the one place a theme is applied.
- iOS and Android paint the bars' room in that colour, with dark icons on a light colour and light icons on a dark one,
  and keep it for the next launch.

## Capabilities

### Modified Capabilities

- `phone-app`: the system bars follow the theme.

## Impact

`web/public/appearance.js`, `web/src/appShell.ts`, `mobile/ios/Read/Bars.swift`, `mobile/android/.../Bars.kt`. No new
dependency.
