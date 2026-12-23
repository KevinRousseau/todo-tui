package update

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewer(t *testing.T) {
	tests := []struct {
		latest, current string
		want            bool
	}{
		{"v0.2.0", "v0.1.0", true},
		{"v0.1.1", "v0.1.0", true},
		{"v1.0.0", "v0.9.9", true},
		{"v0.10.0", "v0.9.0", true},
		{"v0.1.0", "v0.1.0", false},
		{"v0.1.0", "v0.2.0", false},
		{"v0.3.0-rc.1", "v0.2.0", false},
		{"v0.0.0-20261221145621-1d2e049a14fc", "v0.1.0", false},
		{"v0.2.0", "v0.1.1-0.20261221145621-1d2e049a14fc", false},
		{"v0.2.0", "v0.1.0+dirty", false},
		{"v0.2.0", "(devel)", false},
		{"v0.2.0", "", false},
		{"", "v0.1.0", false},
		{"v0.+2.0", "v0.1.0", false},
	}
	for _, tt := range tests {
		if got := newer(tt.latest, tt.current); got != tt.want {
			t.Errorf("newer(%q, %q) = %v, want %v", tt.latest, tt.current, got, tt.want)
		}
	}
}

// newTestChecker returns a Checker against a proxy that reports version, and
// the number of requests it got.
func newTestChecker(t *testing.T, version string) (Checker, *atomic.Int32) {
	t.Helper()
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		fmt.Fprintf(writer, `{"Version":%q,"Time":"2026-12-21T14:56:21Z"}`, version)
	}))
	t.Cleanup(server.Close)
	checker := Checker{
		URL:       server.URL,
		CacheFile: filepath.Join(t.TempDir(), "todo", "latest-release"),
		Client:    server.Client(),
	}
	return checker, &requests
}

func TestLatestAsksTheProxyOnceADay(t *testing.T) {
	checker, requests := newTestChecker(t, "v0.2.0")

	for range 2 {
		latest, err := checker.Latest()
		if err != nil || latest != "v0.2.0" {
			t.Fatalf("Latest() = %q, %v; want v0.2.0", latest, err)
		}
	}

	if got := requests.Load(); got != 1 {
		t.Errorf("proxy got %d requests, want 1", got)
	}
}

func TestLatestAsksAgainWhenTheCacheIsADayOld(t *testing.T) {
	for _, age := range []time.Duration{25 * time.Hour, -time.Hour} {
		checker, requests := newTestChecker(t, "v0.3.0")
		if err := checker.remember("v0.2.0"); err != nil {
			t.Fatal(err)
		}
		modified := time.Now().Add(-age)
		if err := os.Chtimes(checker.CacheFile, modified, modified); err != nil {
			t.Fatal(err)
		}

		latest, err := checker.Latest()

		if err != nil || latest != "v0.3.0" || requests.Load() != 1 {
			t.Errorf("cache of age %v: Latest() = %q, %v after %d requests; want v0.3.0 from the proxy", age, latest, err, requests.Load())
		}
	}
}

func TestLatestReportsAProxyErrorAndCachesNothing(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(server.Close)
	checker := Checker{URL: server.URL, CacheFile: filepath.Join(t.TempDir(), "latest-release"), Client: server.Client()}

	if _, err := checker.Latest(); err == nil {
		t.Error("Latest() returned no error for a 404")
	}
	if _, err := os.Stat(checker.CacheFile); !os.IsNotExist(err) {
		t.Errorf("cache file exists after an error: %v", err)
	}
}

func TestWatchSendsANewerRelease(t *testing.T) {
	checker, _ := newTestChecker(t, "v0.2.0")
	found := make(chan string, 1)

	checker.Watch("v0.1.0", found)

	if got := <-found; got != "v0.2.0" {
		t.Errorf("found %q, want v0.2.0", got)
	}
}

func TestWatchDoesNotLookForADevelopmentBuild(t *testing.T) {
	for _, current := range []string{"(devel)", "v0.0.0-20261221145621-1d2e049a14fc", "v0.1.0+dirty"} {
		checker, requests := newTestChecker(t, "v0.2.0")
		found := make(chan string, 1)

		checker.Watch(current, found)

		if requests.Load() != 0 || len(found) != 0 {
			t.Errorf("Watch(%q) asked the proxy %d times and found %d releases, want none", current, requests.Load(), len(found))
		}
	}
}
