//go:build browser

package browser

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"testing"

	"github.com/chromedp/chromedp"

	"github.com/airiclenz/photon/internal/pixels"
)

func TestBrowser_Record_FramesAreTheViewportInDevicePixels(t *testing.T) {
	execPath := browserOrSkip(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if _, err := fmt.Fprint(w, testPage); err != nil {
			t.Errorf("serve the page: %v", err)
		}
	}))
	t.Cleanup(server.Close)

	cases := []struct {
		name          string
		width, height int
		// macOSOnly, when set, names the issue that keeps the case from passing elsewhere.
		macOSOnly string
	}{
		{"desktop", 1280, 800, ""},
		{"narrower than a browser window", 375, 812, ""},
		{"shorter than a browser toolbar", 200, 100, "linux-short-viewport-frame"},
		{"larger than the headless screen", 1920, 1080, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.macOSOnly != "" && runtime.GOOS != "darwin" {
				t.Skipf("fails off macOS, capcom issue %s", tc.macOSOnly)
			}
			b, err := Start(context.Background(), Options{
				URL:         server.URL,
				ExecPath:    execPath,
				Width:       tc.width,
				Height:      tc.height,
				DeviceScale: deviceScale,
				FPS:         testFPS,
				Env:         os.Environ(),
			})
			if err != nil {
				t.Fatalf("Start: %v", err)
			}
			size, err := chromedp.Run(b.tab,
				chromedp.Evaluate[string](`innerWidth + "x" + innerHeight`))
			if err != nil {
				t.Fatalf("read the page: %v", err)
			}
			if want := fmt.Sprintf("%dx%d", tc.width, tc.height); size != want {
				t.Errorf("page is %s, want %s", size, want)
			}
			recorded, err := b.Close()
			if err != nil {
				t.Fatalf("Close: %v", err)
			}
			picture, err := pixels.NewDecoder(recorded).Frame(0)
			if err != nil {
				t.Fatalf("decode the first frame: %v", err)
			}
			want := [2]int{tc.width * deviceScale, tc.height * deviceScale}
			if got := [2]int{picture.Rect.Dx(), picture.Rect.Dy()}; got != want {
				t.Errorf("first frame is %dx%d device pixels, want %dx%d",
					got[0], got[1], want[0], want[1])
			}
		})
	}
}
