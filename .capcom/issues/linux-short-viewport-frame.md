---
title: A browser take on Linux with a very short viewport paints no frame
status: open
type: bug
priority: 2
created: 2026-12-14T21:38:24Z
---

On Linux, browser.Start with a 200x100 CSS-pixel viewport at device scale 2 fails with `the page painted no screencast frame within 15s of its load`. Seen in CI run 49394515997 (commit e2de680), headless Chromium (ubuntu-latest) leg, subtest TestBrowser_Record_FramesAreTheViewportInDevicePixels/shorter_than_a_browser_toolbar in internal/browser/window_browser_test.go. The same test's 1280x800, 375x812 and 1920x1080 cases pass on Linux.

The Linux path sizes the page with `--window-size` in `allocatorOptions` and `chromedp.EmulateViewport` in `load` (internal/browser/browser.go); a likely cause is a minimum window height on Linux headless Chrome that leaves no content area to paint. On macOS (macos-page-frame-height) the take is filmed in a `window.open` popup whose content area `Browser.setContentsSize` sizes to the viewport (internal/browser/window.go); that route may serve Linux too, untested there. Nothing here is verified as the cause.

The subtest is skipped off macOS until this is fixed; remove the skip as part of the fix.

## Why

storyboard validation accepts any viewport of 1x1 and up, so a short viewport is a legal clip that photon record cannot film on Linux.

## Acceptance

- The shorter_than_a_browser_toolbar subtest runs, unskipped, and passes on the ubuntu-latest headless Chromium CI leg
- A url take on Linux with a 200x100 viewport has frames of viewport x device_scale device pixels
