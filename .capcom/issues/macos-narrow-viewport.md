---
title: A browser take on macOS with a viewport under about 146 CSS pixels wide fails after 30 s
status: open
type: bug
priority: 3
created: 2026-12-15T09:00:59Z
---

On macOS, browser.Start films the page in a `window.open` popup whose content area `Browser.setContentsSize` sizes to the viewport, then waits until the page reports that size (`openSizedWindow`, `sizeContent` and `awaitContentSize` in internal/browser/window.go, since e2de680). A macOS popup's content area is at least about 146 CSS pixels wide, so a narrower viewport never reaches its size: Start waits out `loadTimeout` (30 s) and fails with `the browser window's content stayed 146x…, want …`. It leaves no browser running.

Seen on 2026-12-14 on a Mac with Chrome 158 for the viewports 1x1, 10x10, 50x30, 100x40 and 120x2000. Heights down to 100 work, and so do widths of 200 and up. storyboard validation (internal/storyboard/validate.go) accepts any viewport of 1x1 and up. Before e2de680 these sizes failed too, in other ways.

Ways out, none chosen: film a wider window and crop each frame to the viewport (touches record.go); or refuse the width up front, in photon lint or before the browser starts on macOS, naming the minimum, instead of after 30 s.

## Why

A narrow viewport is a legal clip that photon record cannot film on macOS, and it learns so only after 30 s with a message about window sizes.

## Acceptance

- photon record of a url clip with a 100x40 viewport on macOS either films frames of viewport x device_scale device pixels, or is refused within a few seconds with a message naming the narrowest viewport macOS can film
- A browser-tagged test covers a viewport under 146 CSS pixels wide on macOS
