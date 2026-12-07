//go:build pincheck

// This file checks the pinned downloads against the live internet, for the
// weekly pins workflow: go test -tags pincheck ./internal/pins/
// It stays out of the normal suite, which runs offline.
package pins

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

var client = &http.Client{Timeout: 5 * time.Minute}

// answers asks for the first byte only, since some hosts refuse HEAD.
func answers(t *testing.T, url string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	req.Header.Set("Range", "bytes=0-0")
	// The workflow passes its token so the GitHub API's anonymous rate limit,
	// shared across the runner's address, can't fail the check.
	if tok := os.Getenv("GITHUB_TOKEN"); tok != "" && strings.HasPrefix(url, "https://api.github.com/") {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Errorf("%s: %v", url, err)
		return
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		t.Errorf("%s: HTTP %d", url, resp.StatusCode)
	}
}

func sha256Of(t *testing.T, url string) string {
	t.Helper()
	resp, err := client.Get(url)
	if err != nil {
		t.Fatalf("%s: %v", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("%s: HTTP %d", url, resp.StatusCode)
	}
	h := sha256.New()
	if _, err := io.Copy(h, io.LimitReader(resp.Body, 512<<20)); err != nil {
		t.Fatalf("%s: %v", url, err)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func TestPinnedDownloadsAnswer(t *testing.T) {
	for _, url := range []string{
		Firecracker.URL,
		Ubuntu.SquashFSURL, Ubuntu.SumsURL, Ubuntu.SumsSigURL,
		ClaudeCode.TarballURL,
	} {
		answers(t, url)
	}
	owner, repo, _ := strings.Cut(strings.TrimPrefix(CodeCheck.RepoURL, "https://github.com/"), "/")
	answers(t, fmt.Sprintf("https://api.github.com/repos/%s/%s/commits/%s", owner, repo, CodeCheck.Commit))
}

// The kernel lives in Firecracker's CI bucket, not a release, so check its
// bytes too: a changed file would fail every setup's hash check.
func TestPinnedKernelStillMatches(t *testing.T) {
	if got := sha256Of(t, Kernel.URL); got != Kernel.SHA256 {
		t.Errorf("%s hashes to %s, not the pinned %s", Kernel.URL, got, Kernel.SHA256)
	}
}
