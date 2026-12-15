---
title: A browser take on macOS at a fractional device scale can miss its viewport by a pixel
status: open
type: bug
priority: 3
created: 2026-12-15T09:00:59Z
---

On macOS, browser.Start sizes the filmed popup's content area to the viewport with `Browser.setContentsSize` and waits until innerWidth and innerHeight equal it (internal/browser/window.go, since e2de680). At some fractional device scales the window rounds the content area to a size it can draw in whole device pixels, so the page never reports the viewport: a 333x333 viewport at device scale 1.25 stayed at 334x334, and Start failed after `loadTimeout` (30 s) with `the browser window's content stayed 334x334, want 333x333`. 801x601 at 1.5 works. Seen on 2026-12-14 on a Mac with Chrome 158.

storyboard validation accepts any `frame.device_scale` from 1 to 4, so 1.25 is legal. Frames are rounded up to whole device pixels elsewhere (`devicePixels` in internal/browser/record.go). The window sizing may need a viewport whose device size is whole, the screencast cropped, or the scale refused; none is chosen. Linux is not known to be affected.

## Why

A legal storyboard (device_scale 1.25) cannot be recorded on macOS for some viewports, and the failure comes only after 30 s.

## Acceptance

- photon record of a url clip with a 333x333 viewport at device_scale 1.25 on macOS films frames of viewport x device_scale device pixels (rounded up as devicePixels does), or is refused up front with a message naming the cause
- A browser-tagged test covers a fractional device scale on macOS
