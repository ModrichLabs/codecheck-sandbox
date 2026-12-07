//go:build integration

// Package integration runs the whole tool against this machine: a real setup,
// doctor, selftest, a paid canary review, then uninstall, which must leave
// nothing behind. It changes the host as root, so it stays behind a build tag
// and the CODECHECK_API_KEY variable.
//
// Run it in a terminal, right after caching a privilege login:
//
//	sudo -v
//	CODECHECK_API_KEY=... go test -tags integration ./integration/ -timeout 90m -v
//
// The canary costs about US$1-5.
package integration

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"testing"
	"time"
)

// footprint lists what setup installs; after uninstall none of it may stay.
var footprint = []string{
	"/etc/codecheck-sandbox",
	"/etc/sudoers.d/codecheck-sandbox",
	"/etc/systemd/system/codecheck-net.service",
	"/etc/systemd/system/codecheck-proxy.service",
	"/etc/NetworkManager/conf.d/codecheck-sandbox.conf",
	"/etc/tmpfiles.d/codecheck-sandbox.conf",
	"/usr/local/lib/codecheck-sandbox",
	"/var/lib/codecheck-sandbox",
	"/var/log/codecheck-sandbox",
	"/var/log/private/codecheck-sandbox",
	"/srv/jailer",
	"/sys/class/net/cc-tap0",
}

func TestSetupToUninstall(t *testing.T) {
	if os.Getenv("CODECHECK_API_KEY") == "" {
		t.Skip("set CODECHECK_API_KEY to run the integration test")
	}
	if _, err := os.Stat("/var/lib/codecheck-sandbox/manifest.json"); err == nil {
		t.Fatal("the sandbox already exists here; run codecheck-sandbox uninstall first, since this test removes it at the end")
	}
	if err := exec.Command("sudo", "-n", "-v").Run(); err != nil {
		t.Fatal("no cached privilege login: run `sudo -v` in this terminal, then the test again")
	}

	bin := build(t)
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	// Reports must sit inside the home; settings, logs and telemetry go to
	// throwaway folders so the run leaves the user's own untouched.
	reports, err := os.MkdirTemp(home, "codecheck-integration-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(reports) })
	env := append(os.Environ(),
		"XDG_CONFIG_HOME="+t.TempDir(),
		"XDG_STATE_HOME="+t.TempDir(),
		"DO_NOT_TRACK=1",
	)
	run := func(want int, timeout time.Duration, args ...string) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		cmd := exec.CommandContext(ctx, filepath.Join(bin, "codecheck-sandbox"), append(args, "--plain", "--no-telemetry")...)
		cmd.Env = env
		var out bytes.Buffer
		cmd.Stdout = io.MultiWriter(&out, testWriter{t})
		cmd.Stderr = cmd.Stdout
		err := cmd.Run()
		code := 0
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			code = exit.ExitCode()
		} else if err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		if code != want {
			t.Fatalf("%v exited %d, want %d", args, code, want)
		}
		return out.String()
	}

	installed := false
	t.Cleanup(func() {
		if installed { // a step failed between the start of setup and uninstall
			t.Log("uninstalling what setup left")
			run(0, 10*time.Minute, "uninstall", "--yes")
		}
	})

	installed = true // a setup that fails halfway still leaves a partial install
	run(0, 45*time.Minute, "setup", "--yes", "--reports-dir", reports)
	run(0, 5*time.Minute, "doctor")
	run(0, 15*time.Minute, "selftest")
	run(0, 30*time.Minute, "canary")
	run(0, 10*time.Minute, "uninstall", "--yes")
	installed = false
	run(1, 5*time.Minute, "doctor")

	// Some of these only root can see, so ask through sudo. A lapsed login
	// also exits 1, which would read as "gone", so check it first.
	if err := exec.Command("sudo", "-n", "-v").Run(); err != nil {
		t.Fatal("the privilege login lapsed before the footprint check; run `sudo -v` and the test again")
	}
	for _, p := range footprint {
		if asRoot(t, "test", "-e", p) {
			t.Errorf("%s survived uninstall", p)
		}
	}
	if _, err := user.Lookup("fcjail"); err == nil {
		t.Error("the fcjail user survived uninstall")
	}
	if asRoot(t, "nft", "list", "table", "inet", "codecheck") {
		t.Error("the codecheck nftables table survived uninstall")
	}
}

// asRoot runs a check as root and reports whether it succeeded; an exit
// other than 0 or 1, or a lapsed login, fails the test rather than passing it.
func asRoot(t *testing.T, args ...string) bool {
	t.Helper()
	err := exec.Command("sudo", append([]string{"-n"}, args...)...).Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return true
	case errors.As(err, &exit) && exit.ExitCode() == 1:
		return false
	}
	t.Fatalf("sudo %v: %v", args, err)
	return false
}

// build compiles the three binaries into one folder, since setup looks for
// cc-launch and cc-guestinit beside codecheck-sandbox.
func build(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	cmd := exec.Command("go", "build", "-o", dir+"/", "../cmd/...")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return dir
}

// testWriter streams a command's output into the test log as it runs.
type testWriter struct{ t *testing.T }

func (w testWriter) Write(p []byte) (int, error) {
	w.t.Log(string(bytes.TrimRight(p, "\n")))
	return len(p), nil
}
