package browser

import (
	"context"
	"fmt"
	"time"

	"github.com/chromedp/cdproto/browser"
	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
)

// windowSizePollInterval is how often [awaitContentSize] reads the window's content size.
const windowSizePollInterval = 10 * time.Millisecond

// openSizedWindow opens a popup window from opener's tab whose content area is width by height CSS
// pixels and returns its tab, which lives no longer than opener.
//
// It is what a take is filmed in on macOS. There the headless browser's own window keeps its
// toolbar inside the window's size and is at least 500 pixels wide, and the screencast films that
// content area rather than the emulated viewport. A popup has neither limit.
func openSizedWindow(opener context.Context, width, height int) (context.Context, error) {
	ctx, cancel := context.WithTimeout(opener, loadTimeout)
	defer cancel()

	isPage := func(info *target.Info) bool { return info.Type == "page" }
	opened := chromedp.WaitNewTarget(ctx, isPage)
	// noopener leaves the filmed page without a window.opener, as a tab of its own would be.
	script := fmt.Sprintf(
		`(window.open("about:blank", "_blank", "popup,noopener,width=%d,height=%d"), true)`,
		width, height,
	)
	if _, err := chromedp.Run(ctx, chromedp.Evaluate[bool](script)); err != nil {
		return nil, fmt.Errorf("open the window to film: %w", err)
	}
	var id target.ID
	select {
	case id = <-opened:
	case <-ctx.Done():
		return nil, fmt.Errorf("open the window to film: %w", ctx.Err())
	}

	// Cancelled with opener, which ends the whole browser.
	tab, _ := chromedp.NewContext(opener, chromedp.WithTargetID(id))
	if err := chromedp.Do(tab); err != nil {
		return nil, fmt.Errorf("attach to the window to film: %w", err)
	}
	if err := sizeContent(tab, width, height); err != nil {
		return nil, err
	}
	return tab, nil
}

// sizeContent resizes the window of tab until its content area is width by height, within
// loadTimeout. It must run before the viewport is emulated, which hides the content area's size.
func sizeContent(tab context.Context, width, height int) error {
	ctx, cancel := context.WithTimeout(tab, loadTimeout)
	defer cancel()

	window, err := chromedp.Call(ctx, browser.GetWindowForTarget,
		browser.GetWindowForTargetParams{})
	if err != nil {
		return fmt.Errorf("find the window to film: %w", err)
	}
	_, err = chromedp.Call(ctx, browser.SetContentsSize, browser.SetContentsSizeParams{
		WindowID: window.WindowID, Width: int64(width), Height: int64(height),
	})
	if err != nil {
		return fmt.Errorf("size the window to %dx%d, which takes a recent Chrome "+
			"and a viewport not too small for a window: %w", width, height, err)
	}
	return awaitContentSize(ctx, width, height)
}

// awaitContentSize waits until the content area of ctx's tab is width by height: the browser
// resizes a window after it has answered the command. It fails when ctx ends first, naming the
// size the window stopped at.
func awaitContentSize(ctx context.Context, width, height int) error {
	poll := time.NewTicker(windowSizePollInterval)
	defer poll.Stop()
	want := fmt.Sprintf("%dx%d", width, height)
	got := "unknown"
	for {
		size, err := chromedp.Run(ctx,
			chromedp.Evaluate[string](`innerWidth + "x" + innerHeight`))
		if err == nil {
			got = size
		}
		if got == want {
			return nil
		}
		select {
		case <-poll.C:
		case <-ctx.Done():
			return fmt.Errorf("the browser window's content stayed %s, want %s: %w",
				got, want, ctx.Err())
		}
	}
}
