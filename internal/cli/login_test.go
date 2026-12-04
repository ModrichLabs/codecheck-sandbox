package cli

import (
	"context"
	"strings"
	"testing"

	"github.com/ModrichLabs/codecheck-sandbox/internal/system"
)

// Unattended setup (no terminal) must work when the privilege tool needs no
// password: passwordless sudo in CI, or a login cached with `sudo -v`.
func TestPlainLoginWithoutATerminal(t *testing.T) {
	sudo := system.Tool{Kind: system.ToolSudo, Path: "/usr/bin/sudo"}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	fresh := &system.FakeRunner{}
	fresh.On(sudo.Path, "-n", "-v").Return(system.Result{})
	if err := plainLogin(Env{TTY: false}, sudo, fresh)(ctx); err != nil {
		t.Errorf("a login needing no password failed: %v", err)
	}

	stale := &system.FakeRunner{}
	stale.On(sudo.Path, "-n", "-v").Return(system.Result{Code: 1})
	err := plainLogin(Env{TTY: false}, sudo, stale)(ctx)
	if err == nil || !strings.Contains(err.Error(), "terminal") {
		t.Errorf("a login needing a password without a terminal: err = %v", err)
	}
}
