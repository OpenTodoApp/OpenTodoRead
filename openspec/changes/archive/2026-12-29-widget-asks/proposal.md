## Why

Issue #274: the widget "Your five" changes only when the app is opened, so in the morning it shows yesterday's five and
does not say so. It never asks, and the server chooses the five only when somebody does.

## What Changes

- The widget has a key of its own, made when the person is signed in. It opens today's five (title, source, minutes, read
  or not) and nothing else, and ends with the phone's sign-in.
- About every hour, from 5 in the morning, the widget asks the server. Without an answer it keeps its five with their day.
- The same on iPhone and Android.

## Impact

- Migration 60 (`widget_keys`), `internal/server/widget.go`, `mobile/ios/Shared/WidgetServer.swift`,
  `mobile/android/.../WidgetServer.kt`, threat model, guide.
- Left out: on an iPhone, servers that ask for a certificate, which the widget does not have; it stays as it was there. A
  push from the server, which would need a service in the middle.
