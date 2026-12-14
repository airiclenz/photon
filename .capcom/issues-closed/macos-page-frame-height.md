---
title: A browser take's frames on macOS come out smaller than the viewport
status: done
type: bug
priority: 1
created: 2026-12-14T19:04:42Z
closed: 2026-12-14T21:51:26Z
reason: "Fixed by e2de680: on macOS the take is filmed in a window.open popup whose content Browser.setContentsSize sizes to the viewport. CI run 49399347687 (c033dd2) is green on every job, including headless Chromium (macos-latest) with TestBrowser_Record_KeepsEachChangeAsASnapshot and the new viewport-size test. Short viewports on Linux split out to linux-short-viewport-frame."
---

On macOS, a browser take's frames come out smaller than the viewport. TestBrowser_Record_KeepsEachChangeAsASnapshot in internal/browser films a 640x480 CSS-pixel viewport at device scale 2 and wants 1280x960 device-pixel frames. On the macos-latest CI leg it got:

- 2026-12-14, CI run 49374228412 (commit 0f7a6d5, job 151955029562): `record_browser_test.go:70: first frame is 899x674 device pixels, want 1280x960`. Width and height are both about 0.70 of the target, with the aspect kept, so the screencast looks scaled down to fit, not cropped.
- The same run: `record_browser_test.go:93: texts in order = ["one" "two" "three" "two" "three"], want ["one" "two" "three"]`: screens repeat on macOS. Possibly the same cause (frames switching size), possibly not.
- 2026-11-07, CI run 42353916090 (job 128347722426), before the fixes below: `first frame is 1280x674 device pixels, want 1280x960`. That was the first sighting; the width differs from today's, so the size may vary from run to run.

On the same run internal/rig and internal/tune pass on macos-latest, and every Linux leg passes, including the Pi host. The Ubuntu leg was fixed by 9dd9e65 (CI lets Chromium start sandboxed) and 0f7a6d5 (browser.Start waits for the first screencast frame before it returns).

Reproduce on a Mac with Google Chrome or Chromium installed:

    PHOTON_TEST_BROWSER_REQUIRED=1 go test -tags browser ./internal/browser -run TestBrowser_Record_KeepsEachChangeAsASnapshot -count=1 -v

(set PHOTON_TEST_BROWSER to a binary path to pick the browser). The whole CI browser leg is in the `browser` job of .github/workflows/ci.yml.

Where the size is set, all in internal/browser: `allocatorOptions` in browser.go (chromedp's headless defaults, `--window-size` at the viewport's CSS size, `--force-device-scale-factor` at the device scale), `load` in browser.go (`chromedp.EmulateViewport` and `chromedp.EmulateScale`), and `startRecording` in record.go (`page.StartScreencast` with MaxWidth and MaxHeight at the viewport in device pixels). Nothing here is verified as the cause. Candidates: macOS headless Chrome caps the window or screen size so the screencast scales down to fit MaxWidth/MaxHeight; the window size and the emulated metrics disagree on macOS; or Chrome's headless mode differs between platforms.

## Why

A url-launch take recorded on macOS is smaller than its viewport, so photon render refuses it, or the clip comes out wrong; macOS is one of the two platforms photon records on. The macos-latest headless Chromium leg is the last red job in CI.

## Acceptance

- The macos-latest headless Chromium CI leg passes, including TestBrowser_Record_KeepsEachChangeAsASnapshot
- A url take recorded on macOS has frames of viewport x device_scale device pixels

## Log

- 2026-12-14 Airic Lenz: CI run 49374228412 (0f7a6d5, job 151955029562): the frame is now 899x674 device pixels against 1280x960, so width and height are both about 0.70 of the viewport and the aspect is kept: the screencast seems scaled down to fit, not cropped. The same test also recorded the texts as one, two, three, two, three, so frames repeat on macOS. internal/rig and internal/tune pass on macos-latest.
- 2026-12-14 Airic Lenz: Cause: macOS headless Chrome counts its toolbar inside the window and keeps windows at least 500px wide; the screencast films that content area, not the emulated viewport (640x480 window -> 640x337 content -> 1280x674 frames). Fix: on darwin, Start films a window.open popup whose content Browser.setContentsSize sizes to the viewport. Locally (Chrome 158): the recording test and a new viewport-size test (1280x800, 375x812, 200x100, 1920x1080) pass; widths under ~146 CSS px and some fractional scales (333x333 at 1.25) still fail Start after 30s. CI not yet run.
