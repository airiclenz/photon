---
title: Page frames on macOS come out shorter than the viewport
status: open
type: bug
priority: 1
created: 2026-12-14T19:04:42Z
---

The macos-latest headless Chromium CI leg fails TestBrowser_Record_KeepsEachChangeAsASnapshot in internal/browser: `record_browser_test.go:71: first frame is 1280x674 device pixels, want 1280x960` (CI run 42353916090, job 128347722426, 2026-11-07). The viewport is 640x480 CSS pixels at device scale 2, so the recorded frame is about 143 CSS pixels short. The ubuntu leg never got this far (it failed earlier on Chromium's sandbox, fixed in 9dd9e65), and the Pi host records full-height frames. A plausible cause is macOS headless Chrome taking window chrome off the --window-size height, so the screencast gets less than the emulated viewport; this is not verified.

## Why

A url-launch take recorded on macOS is cropped, so photon render refuses it or the clip loses the bottom of the page; macOS is one of the two platforms that can record.

## Acceptance

- The macos-latest headless Chromium CI leg passes, including TestBrowser_Record_KeepsEachChangeAsASnapshot
- A url take recorded on macOS has frames of viewport x device_scale device pixels

## Log

- 2026-12-14 Airic Lenz: CI run 49374228412 (0f7a6d5, job 151955029562): the frame is now 899x674 device pixels against 1280x960, so width and height are both about 0.70 of the viewport and the aspect is kept: the screencast seems scaled down to fit, not cropped. The same test also recorded the texts as one, two, three, two, three, so frames repeat on macOS. internal/rig and internal/tune pass on macos-latest.
