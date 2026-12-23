// Package update looks for a newer release of todo on the Go module proxy.
package update

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	latestURL = "https://proxy.golang.org/github.com/!kevin!rousseau/todo-tui/@latest"
	maxAge    = 24 * time.Hour
	// Timers stop while the Mac sleeps, so a short poll against the cache's
	// wall-clock age finds a stale cache soon after waking.
	pollInterval = time.Hour
)

// Checker looks up the latest release and keeps it in a cache file, so the
// proxy is asked at most once a day.
type Checker struct {
	URL       string
	CacheFile string
	Client    *http.Client
}

// New returns a Checker for the module proxy with its cache in the user's
// cache directory.
func New() (Checker, error) {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return Checker{}, err
	}
	return Checker{
		URL:       latestURL,
		CacheFile: filepath.Join(cacheDir, "todo", "latest-release"),
		Client:    &http.Client{Timeout: 10 * time.Second},
	}, nil
}

// Watch sends the latest release on found once it is newer than current, and
// then returns. A build that is not a release, such as one between two tags,
// never looks.
func (c Checker) Watch(current string, found chan<- string) {
	if _, ok := release(current); !ok {
		return
	}
	for {
		if latest, err := c.Latest(); err == nil && newer(latest, current) {
			found <- latest
			return
		}
		time.Sleep(pollInterval)
	}
}

// Latest returns the latest version: from the cache if it is less than a day
// old, otherwise from the proxy.
func (c Checker) Latest() (string, error) {
	if latest, ok := c.cached(); ok {
		return latest, nil
	}
	latest, err := c.fetch()
	if err != nil {
		return "", err
	}
	_ = c.remember(latest) // without a cache, the proxy is asked again next time
	return latest, nil
}

func (c Checker) cached() (string, bool) {
	info, err := os.Stat(c.CacheFile)
	if err != nil {
		return "", false
	}
	age := time.Since(info.ModTime())
	if age < 0 || age >= maxAge {
		return "", false
	}
	content, err := os.ReadFile(c.CacheFile)
	if err != nil {
		return "", false
	}
	latest := strings.TrimSpace(string(content))
	return latest, latest != ""
}

func (c Checker) fetch() (string, error) {
	response, err := c.Client.Get(c.URL)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s: %s", c.URL, response.Status)
	}
	var info struct{ Version string }
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<16)).Decode(&info); err != nil {
		return "", err
	}
	return info.Version, nil
}

func (c Checker) remember(latest string) error {
	if err := os.MkdirAll(filepath.Dir(c.CacheFile), 0o755); err != nil {
		return err
	}
	return os.WriteFile(c.CacheFile, []byte(latest+"\n"), 0o644)
}

// newer reports whether latest is a later release than current. Only plain
// releases such as v1.2.3 count, not pre-releases, pseudo-versions or builds
// with local changes (+dirty).
func newer(latest, current string) bool {
	latestParts, ok := release(latest)
	if !ok {
		return false
	}
	currentParts, ok := release(current)
	if !ok {
		return false
	}
	return slices.Compare(latestParts[:], currentParts[:]) > 0
}

// release parses a release version such as v1.2.3.
func release(version string) ([3]int, bool) {
	var parts [3]int
	numbers, ok := strings.CutPrefix(version, "v")
	if !ok {
		return parts, false
	}
	fields := strings.Split(numbers, ".")
	if len(fields) != len(parts) {
		return parts, false
	}
	for i, field := range fields {
		if field == "" || strings.Trim(field, "0123456789") != "" {
			return parts, false
		}
		n, err := strconv.Atoi(field)
		if err != nil {
			return parts, false
		}
		parts[i] = n
	}
	return parts, true
}
